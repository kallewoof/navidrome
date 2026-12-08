package cmd

import (
	"context"
	"strings"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Song score import", func() {
	var ds *tests.MockDataStore
	ctx := context.Background()
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	BeforeEach(func() {
		ds = &tests.MockDataStore{}
		ds.MediaFile(ctx).(*tests.MockMediaFileRepo).SetData(model.MediaFiles{{ID: "s1"}, {ID: "s2"}})
	})

	// RD: a song removed from the library since the analysis fails the whole import, so one deleted file keeps
	// every new score out; or it is skipped without a word, so a wrong id format goes unnoticed.
	It("stores each song's scores and names the songs not in the library", func() {
		in := strings.NewReader(`{"id":"s1","extreme_metal":0.35,"burst":15.2,"happy":0.08,"valence":5.4}
{"id":"gone","extreme_metal":0.01,"burst":2,"happy":0.9,"valence":7}
{"id":"s2","extreme_metal":0.01,"burst":3,"happy":0.7,"valence":6.5}
`)

		stored, unknown, err := importSongScores(ctx, ds, in, now)

		Expect(err).ToNot(HaveOccurred())
		Expect(stored).To(Equal(2))
		Expect(unknown).To(Equal([]string{"gone"}))
		scores, _ := ds.SongScore(ctx).GetAll()
		Expect(scores).To(Equal([]model.SongScore{
			{MediaFileID: "s1", ExtremeMetal: 0.35, Burst: 15.2, Happy: 0.08, Valence: 5.4, AnalyzedAt: now},
			{MediaFileID: "s2", ExtremeMetal: 0.01, Burst: 3, Happy: 0.7, Valence: 6.5, AnalyzedAt: now},
		}))
	})

	// RD: a line without one of the scores is stored with a zero there, so a song never measured for bursts
	// reads as having none, and plays in the car.
	It("refuses a file with a score missing, naming the line, and stores nothing", func() {
		in := strings.NewReader(`{"id":"s1","extreme_metal":0.35,"burst":15.2,"happy":0.08,"valence":5.4}
{"id":"s2","extreme_metal":0.01,"happy":0.7,"valence":6.5}
`)

		_, _, err := importSongScores(ctx, ds, in, now)

		Expect(err).To(MatchError(ContainSubstring("line 2")))
		scores, _ := ds.SongScore(ctx).GetAll()
		Expect(scores).To(BeEmpty())
	})
})
