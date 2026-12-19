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

var _ = Describe("ListenRepository", func() {
	var adminCtx, regularCtx context.Context
	start := time.Date(2026, 11, 27, 8, 0, 0, 0, time.UTC)

	BeforeEach(func() {
		adminCtx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		regularCtx = request.WithUser(log.NewContext(GinkgoT().Context()), regularUser)
		DeferCleanup(func() {
			_, _ = GetDBXBuilder().Delete("listen", dbx.NewExp("1=1")).Execute()
		})
	})

	add := func(ctx context.Context, mediaFileID string, endedAt time.Time, outcome *model.ListenOutcome) {
		Expect(NewListenRepository(ctx, GetDBXBuilder()).Add(&model.Listen{
			MediaFileID: mediaFileID, Player: "Client A", EndedAt: endedAt, HeardMs: 61_000, Outcome: outcome,
		})).To(Succeed())
	}

	// RD: a listen is stored without its outcome, time or player, or under another user than the one
	// listening, so a later question about the user's taste reads someone else's or nothing.
	It("keeps each listen of the logged user, as it was added", func() {
		skipped := model.ListenSkipped
		add(adminCtx, "1001", start, &skipped)

		listens, err := NewListenRepository(adminCtx, GetDBXBuilder()).Since(start)

		Expect(err).ToNot(HaveOccurred())
		Expect(listens).To(HaveLen(1))
		l := listens[0]
		Expect(l.UserID).To(Equal(adminUser.ID))
		Expect(l.MediaFileID).To(Equal("1001"))
		Expect(l.Player).To(Equal("Client A"))
		Expect(l.EndedAt.Equal(start)).To(BeTrue())
		Expect(l.HeardMs).To(Equal(int64(61_000)))
		Expect(*l.Outcome).To(Equal(model.ListenSkipped))
	})

	// RD: a listen without an outcome (a song of unknown length) is stored as one of the outcomes, or fails
	// to store, so it is either misjudged or lost.
	It("keeps a listen whose outcome is unknown as unknown", func() {
		add(adminCtx, "1001", start, nil)

		listens, err := NewListenRepository(adminCtx, GetDBXBuilder()).Since(start)

		Expect(err).ToNot(HaveOccurred())
		Expect(listens).To(HaveLen(1))
		Expect(listens[0].Outcome).To(BeNil())
	})

	// RD: Since returns every user's listens, or ignores its time, so one user's history mixes in another's
	// or a question about this week reads the whole year.
	It("lists only the logged user's listens since a time, oldest first", func() {
		completed := model.ListenCompleted
		add(adminCtx, "1003", start.Add(2*time.Hour), &completed)
		add(adminCtx, "1001", start.Add(-time.Hour), &completed)
		add(adminCtx, "1002", start.Add(time.Hour), &completed)
		add(regularCtx, "1004", start.Add(time.Hour), &completed)

		listens, err := NewListenRepository(adminCtx, GetDBXBuilder()).Since(start)

		Expect(err).ToNot(HaveOccurred())
		var ids []string
		for _, l := range listens {
			ids = append(ids, l.MediaFileID)
		}
		Expect(ids).To(Equal([]string{"1002", "1003"}))
	})

	// RD: a listen played from an isolated playlist is read as an ordinary one, so a season's music played on
	// repeat at the gym is liked there, as if heard outside the playlist.
	It("leaves out listens played from an isolated playlist", func() {
		Expect(NewListenRepository(adminCtx, GetDBXBuilder()).Add(&model.Listen{
			MediaFileID: "1001", EndedAt: start, HeardMs: 61_000, PlaylistID: plsBest.ID,
		})).To(Succeed())
		add(adminCtx, "1002", start, nil)

		listens, err := NewListenRepository(adminCtx, GetDBXBuilder()).Since(start)

		Expect(err).ToNot(HaveOccurred())
		Expect(listens).To(HaveLen(1))
		Expect(listens[0].MediaFileID).To(Equal("1002"))
	})
})
