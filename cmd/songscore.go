package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(songScoreRoot)
	songScoreRoot.AddCommand(songScoreImportCommand)
}

var (
	songScoreRoot = &cobra.Command{
		Use:   "songscore",
		Short: "Administer song scores",
		Long:  "Import how songs sound (extreme metal, loud bursts, happy, valence), as measured outside navidrome",
	}

	songScoreImportCommand = &cobra.Command{
		Use:   "import FILE",
		Short: "Import song scores from a JSON Lines file, replacing the songs' earlier scores",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			runSongScoreImport(cmd.Context(), args[0])
		},
	}
)

func runSongScoreImport(ctx context.Context, path string) {
	ds, ctx := getAdminContext(ctx)
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(ctx, "Failed to open the scores file", "path", path, err)
	}
	defer f.Close()
	stored, unknown, err := importSongScores(ctx, ds, f, time.Now())
	if err != nil {
		log.Fatal(ctx, "Failed to import song scores", "path", path, err)
	}
	fmt.Printf("Stored scores for %d songs; skipped %d songs not in the library\n", stored, len(unknown))
	for _, id := range unknown {
		fmt.Println("  not in the library:", id)
	}
}

// importSongScores reads one score per line, as {"id", "extreme_metal", "burst", "happy", "valence"}, and stores
// them all or none. A song no longer in the library is skipped and returned; a line missing a score fails the
// import, naming the line.
func importSongScores(ctx context.Context, ds model.DataStore, in io.Reader, now time.Time) (int, []string, error) {
	var scores []model.SongScore
	var unknown []string
	lines := bufio.NewScanner(in)
	lines.Buffer(make([]byte, 64*1024), 1024*1024)
	for n := 1; lines.Scan(); n++ {
		var l struct {
			ID           string   `json:"id"`
			ExtremeMetal *float64 `json:"extreme_metal"`
			Burst        *float64 `json:"burst"`
			Happy        *float64 `json:"happy"`
			Valence      *float64 `json:"valence"`
		}
		if err := json.Unmarshal(lines.Bytes(), &l); err != nil {
			return 0, nil, fmt.Errorf("line %d: %w", n, err)
		}
		if l.ID == "" || l.ExtremeMetal == nil || l.Burst == nil || l.Happy == nil || l.Valence == nil {
			return 0, nil, fmt.Errorf("line %d: id, extreme_metal, burst, happy and valence are all required", n)
		}
		exists, err := ds.MediaFile(ctx).Exists(l.ID)
		if err != nil {
			return 0, nil, err
		}
		if !exists {
			unknown = append(unknown, l.ID)
			continue
		}
		scores = append(scores, model.SongScore{MediaFileID: l.ID, ExtremeMetal: *l.ExtremeMetal, Burst: *l.Burst,
			Happy: *l.Happy, Valence: *l.Valence, AnalyzedAt: now})
	}
	if err := lines.Err(); err != nil {
		return 0, nil, err
	}
	err := ds.WithTx(func(tx model.DataStore) error {
		return tx.SongScore(ctx).Put(scores...)
	})
	if err != nil {
		return 0, nil, err
	}
	return len(scores), unknown, nil
}
