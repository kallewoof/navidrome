package subsonic

import (
	"context"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GetSongScores", func() {
	// RD: a score is copied into another field (the burst into extreme metal), so the car keeps out the wrong
	// songs and plays the ones it should not.
	It("lists each song's scores under their own names", func() {
		ds := &tests.MockDataStore{}
		ctx := request.WithUser(context.Background(), model.User{ID: "u1", UserName: "u1"})
		Expect(ds.SongScore(ctx).Put(model.SongScore{MediaFileID: "s1", ExtremeMetal: 0.35, Burst: 15.2, Happy: 0.08,
			Valence: 5.4})).To(Succeed())
		router := New(ds, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

		resp, err := router.GetSongScores(newGetRequest().WithContext(ctx))

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.SongScores.Score).To(Equal([]responses.SongScore{
			{ID: "s1", ExtremeMetal: 0.35, Burst: 15.2, Happy: 0.08, Valence: 5.4},
		}))
	})
})
