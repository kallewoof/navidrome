package persistence

import (
	"context"
	"time"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pocketbase/dbx"
)

var _ = Describe("IsolatedPlaylistRepository", func() {
	var adminCtx, regularCtx context.Context
	var repo model.IsolatedPlaylistRepository
	start := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

	BeforeEach(func() {
		adminCtx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		regularCtx = request.WithUser(log.NewContext(GinkgoT().Context()), regularUser)
		repo = NewIsolatedPlaylistRepository(adminCtx, GetDBXBuilder())
		DeferCleanup(func() {
			for _, table := range []string{"listen", "playlist_like", "isolated_playlist"} {
				_, _ = GetDBXBuilder().Delete(table, dbx.NewExp("1=1")).Execute()
			}
		})
	})

	listen := func(ctx context.Context, playlistID, mediaFileID string, endedAt time.Time, outcome *model.ListenOutcome) {
		Expect(NewListenRepository(ctx, GetDBXBuilder()).Add(&model.Listen{
			MediaFileID: mediaFileID, EndedAt: endedAt, HeardMs: 61_000, Outcome: outcome, PlaylistID: playlistID,
		})).To(Succeed())
	}

	Describe("Listening", func() {
		// RD: the record mixes in the user's listens outside the playlist, another playlist's or another user's,
		// so a season's Smart Shuffle ranks by the rest of the year's listening.
		It("counts only the logged user's listens from the playlist", func() {
			listen(adminCtx, plsBest.ID, "1001", start, new(model.ListenCompleted))
			listen(adminCtx, "", "1001", start, new(model.ListenCompleted))
			listen(adminCtx, plsCool.ID, "1001", start, new(model.ListenCompleted))
			listen(regularCtx, plsBest.ID, "1001", start, new(model.ListenCompleted))

			listening, err := repo.Listening(plsBest.ID)

			Expect(err).ToNot(HaveOccurred())
			Expect(listening).To(HaveLen(1))
			Expect(listening[0].Completes).To(Equal(1))
		})

		// RD: a partial listen, or one of unknown outcome, is not counted as a play (or a skip is), so the
		// playlist's play counts disagree with how the same listens count outside it.
		It("counts plays as everything heard past the play threshold, and the latest listen", func() {
			listen(adminCtx, plsBest.ID, "1001", start, new(model.ListenSkipped))
			listen(adminCtx, plsBest.ID, "1001", start.Add(time.Hour), new(model.ListenPartial))
			listen(adminCtx, plsBest.ID, "1001", start.Add(3*time.Hour), new(model.ListenCompleted))
			listen(adminCtx, plsBest.ID, "1001", start.Add(2*time.Hour), nil)

			listening, err := repo.Listening(plsBest.ID)

			Expect(err).ToNot(HaveOccurred())
			Expect(listening).To(HaveLen(1))
			s := listening[0]
			Expect([]int{s.Plays, s.Completes, s.Skips}).To(Equal([]int{3, 1, 1}))
			Expect(s.LastHeard.Equal(start.Add(3 * time.Hour))).To(BeTrue())
		})

		// RD: only heard songs are listed, so a song liked in the playlist before it was ever played from it loses
		// its like to the client.
		It("lists a song liked there and never heard, and marks a heard one liked", func() {
			listen(adminCtx, plsBest.ID, "1001", start, new(model.ListenCompleted))
			listen(adminCtx, plsBest.ID, "1003", start, new(model.ListenCompleted))
			Expect(repo.Like(plsBest.ID, "1001", true)).To(Succeed())
			Expect(repo.Like(plsBest.ID, "1002", true)).To(Succeed())
			Expect(repo.Like(plsCool.ID, "1003", true)).To(Succeed())

			listening, err := repo.Listening(plsBest.ID)

			Expect(err).ToNot(HaveOccurred())
			liked := map[string]bool{}
			for _, s := range listening {
				liked[s.MediaFileID] = s.Liked
			}
			Expect(liked).To(Equal(map[string]bool{"1001": true, "1003": false, "1002": true}))
		})

		// RD: a like taken back stays, or takes another user's with it, so a song unliked in the playlist keeps
		// ranking as liked there.
		It("takes back only the logged user's like", func() {
			Expect(repo.Like(plsBest.ID, "1001", true)).To(Succeed())
			Expect(NewIsolatedPlaylistRepository(regularCtx, GetDBXBuilder()).Like(plsBest.ID, "1001", true)).To(Succeed())

			Expect(repo.Like(plsBest.ID, "1001", false)).To(Succeed())

			Expect(repo.Listening(plsBest.ID)).To(BeEmpty())
			Expect(NewIsolatedPlaylistRepository(regularCtx, GetDBXBuilder()).Listening(plsBest.ID)).To(HaveLen(1))
		})
	})

	// RD: isolating twice fails on the key, or ending isolation leaves the row, so the switch in the client
	// errors, or a playlist turned back to normal keeps routing its plays away from the user's counts.
	It("isolates a playlist once however often it is set, and ends it", func() {
		Expect(repo.Set(plsBest.ID, true)).To(Succeed())
		Expect(repo.Set(plsBest.ID, true)).To(Succeed())
		Expect(repo.IDs()).To(Equal([]string{plsBest.ID}))
		Expect(repo.IsIsolated(plsCool.ID)).To(BeFalse())

		Expect(repo.Set(plsBest.ID, false)).To(Succeed())

		Expect(repo.IsIsolated(plsBest.ID)).To(BeFalse())
	})
})
