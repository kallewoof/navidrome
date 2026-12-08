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

var _ = Describe("SongScoreRepository", func() {
	var ctx context.Context
	var repo model.SongScoreRepository
	at := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		repo = NewSongScoreRepository(ctx, GetDBXBuilder())
		DeferCleanup(func() {
			_, _ = GetDBXBuilder().Delete("song_score", dbx.NewExp("1=1")).Execute()
		})
	})

	// RD: a re-run of the analysis adds a second row or keeps the old scores, so a song fixed (or re-ripped) keeps
	// being judged by its earlier measurement.
	It("replaces a song's earlier scores", func() {
		Expect(repo.Put(model.SongScore{MediaFileID: songComeTogether.ID, ExtremeMetal: 0.5, Burst: 20, Happy: 0.1,
			Valence: 4, AnalyzedAt: at})).To(Succeed())
		Expect(repo.Put(model.SongScore{MediaFileID: songComeTogether.ID, ExtremeMetal: 0.01, Burst: 3, Happy: 0.7,
			Valence: 6.5, AnalyzedAt: at})).To(Succeed())

		scores, err := repo.GetAll()

		Expect(err).ToNot(HaveOccurred())
		Expect(scores).To(HaveLen(1))
		s := scores[0]
		Expect([]float64{s.ExtremeMetal, s.Burst, s.Happy, s.Valence}).To(Equal([]float64{0.01, 3, 0.7, 6.5}))
	})

	// RD: scores are kept for an id that is no song, so a typo'd or stale import fills the table with rows no
	// client can use, and nobody is told.
	It("refuses scores for a song that is not in the library", func() {
		err := repo.Put(model.SongScore{MediaFileID: "no-such-song", AnalyzedAt: at})

		Expect(err).To(HaveOccurred())
	})
})
