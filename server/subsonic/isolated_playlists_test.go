package subsonic

import (
	"context"
	"time"

	"github.com/navidrome/navidrome/core/playlists"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// listedPlaylists is a playlists service that lists all.
type listedPlaylists struct {
	playlists.Playlists
	all model.Playlists
}

func (l *listedPlaylists) GetAll(context.Context, ...model.QueryOptions) (model.Playlists, error) {
	return l.all, nil
}

func (l *listedPlaylists) GetWithTracks(_ context.Context, id string) (*model.Playlist, error) {
	for _, p := range l.all {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, model.ErrNotFound
}

var _ = Describe("Isolated playlists", func() {
	var router *Router
	var ds *tests.MockDataStore
	var isolated *tests.MockIsolatedPlaylistRepo
	var tracker *fakePlayTracker
	var ctx context.Context
	owner := model.User{ID: "u1", UserName: "u1"}
	other := model.User{ID: "u2", UserName: "u2"}

	BeforeEach(func() {
		ds = &tests.MockDataStore{}
		tracker = &fakePlayTracker{}
		all := model.Playlists{
			{ID: "pls-1", Name: "Season", OwnerID: owner.ID, Public: true},
			{ID: "pls-2", Name: "Other", OwnerID: owner.ID, Public: true},
		}
		ds.Playlist(ctx).(*tests.MockPlaylistRepo).SetData(all)
		ds.MediaFile(ctx).(*tests.MockMediaFileRepo).SetData(model.MediaFiles{{ID: "song-1"}})
		isolated = ds.IsolatedPlaylist(ctx).(*tests.MockIsolatedPlaylistRepo)
		router = New(ds, nil, nil, nil, nil, nil, nil, nil, &listedPlaylists{all: all}, tracker, nil, nil, nil, nil,
			nil, nil)
		ctx = request.WithUser(context.Background(), owner)
	})

	Describe("SetPlaylistIsolated", func() {
		set := func(as model.User, params ...string) error {
			_, err := router.SetPlaylistIsolated(newGetRequest(params...).
				WithContext(request.WithUser(context.Background(), as)))
			return err
		}

		// RD: anyone who can see a public playlist may isolate it, so another user's plays from the owner's
		// playlist stop counting for the owner's choice.
		It("lets only the owner isolate a playlist", func() {
			Expect(set(other, "id=pls-1", "isolated=true")).To(HaveOccurred())
			Expect(isolated.Isolated).To(BeEmpty())

			Expect(set(owner, "id=pls-1", "isolated=true")).To(Succeed())
			Expect(isolated.Isolated).To(HaveKey("pls-1"))

			Expect(set(owner, "id=pls-1", "isolated=false")).To(Succeed())
			Expect(isolated.Isolated).To(BeEmpty())
		})

		// RD: a value other than true is read as false, so a client sending 1 or yes ends the isolation it meant
		// to start.
		It("refuses an isolated value that is neither true nor false", func() {
			isolated.Isolated["pls-1"] = true

			Expect(set(owner, "id=pls-1", "isolated=1")).To(HaveOccurred())
			Expect(isolated.Isolated).To(HaveKey("pls-1"))
		})
	})

	Describe("reportPlayback from a playlist", func() {
		report := func(playlistID string) error {
			_, err := router.ReportPlayback(newGetRequest("mediaId=song-1", "mediaType=song", "positionMs=1000",
				"state=stopped", "unimousePlaylistId="+playlistID).WithContext(ctx))
			return err
		}

		// RD: the playlist is passed on unchecked, so a listen from a playlist no longer isolated (or a mistyped
		// id) is kept out of the user's counts and counted nowhere they can see.
		It("refuses a playlist that is not isolated, and passes an isolated one on", func() {
			Expect(report("pls-2")).To(HaveOccurred())
			Expect(report("no-such-playlist")).To(HaveOccurred())
			Expect(tracker.ReportedPlayback).To(BeEmpty())

			isolated.Isolated["pls-1"] = true
			Expect(report("pls-1")).To(Succeed())
			Expect(tracker.ReportedPlayback).To(HaveLen(1))
			Expect(tracker.ReportedPlayback[0].PlaylistID).To(Equal("pls-1"))
		})
	})

	Describe("LikeInPlaylist", func() {
		like := func(params ...string) error {
			_, err := router.LikeInPlaylist(newGetRequest(params...).WithContext(ctx))
			return err
		}

		// RD: a like is kept for a playlist that is not isolated, where nothing reads it, so the client shows the
		// song liked while the user's taste never hears of it.
		It("likes within an isolated playlist only, and takes the like back", func() {
			Expect(like("id=song-1", "playlistId=pls-2")).To(HaveOccurred())

			isolated.Isolated["pls-1"] = true
			Expect(like("id=song-1", "playlistId=pls-1")).To(Succeed())
			Expect(isolated.Likes["pls-1"]).To(HaveKey("song-1"))

			Expect(like("id=song-1", "playlistId=pls-1", "liked=false")).To(Succeed())
			Expect(isolated.Likes["pls-1"]).To(BeEmpty())
		})
	})

	// RD: the flag is set only on getPlaylist, so a client listing playlists cannot tell which ones to play in
	// isolation, and counts their plays as ordinary ones.
	It("marks the isolated playlists in getPlaylists and getPlaylist", func() {
		isolated.Isolated["pls-1"] = true

		resp, err := router.GetPlaylists(newGetRequest().WithContext(ctx))
		Expect(err).ToNot(HaveOccurred())
		marked := map[string]bool{}
		for _, p := range resp.Playlists.Playlist {
			marked[p.Id] = p.UnimouseIsolated
		}
		Expect(marked).To(Equal(map[string]bool{"pls-1": true, "pls-2": false}))

		one, err := router.GetPlaylist(newGetRequest("id=pls-1").WithContext(ctx))
		Expect(err).ToNot(HaveOccurred())
		Expect(one.Playlist.UnimouseIsolated).To(BeTrue())
	})

	// RD: a field of the record is dropped or swapped on its way to the response, so the playlist's Smart
	// Shuffle ranks by skips as if they were plays, or forgets its likes.
	It("lists the playlist's record song by song", func() {
		heard := time.Date(2026, 12, 18, 20, 0, 0, 0, time.UTC)
		isolated.Listens["pls-1"] = []model.PlaylistSongListening{
			{MediaFileID: "song-1", Plays: 3, Completes: 2, Skips: 1, LastHeard: &heard, Liked: true},
		}

		resp, err := router.GetPlaylistListening(newGetRequest("id=pls-1").WithContext(ctx))

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.PlaylistListening.Song).To(Equal([]responses.PlaylistSongListening{
			{ID: "song-1", Plays: 3, Completes: 2, Skips: 1, LastHeard: &heard, Liked: true},
		}))
	})
})
