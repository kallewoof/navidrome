package persistence

import (
	"context"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type songScoreRepository struct {
	sqlRepository
}

func NewSongScoreRepository(ctx context.Context, db dbx.Builder) model.SongScoreRepository {
	r := &songScoreRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "song_score"
	return r
}

func (r *songScoreRepository) Put(scores ...model.SongScore) error {
	for _, s := range scores {
		ins := Insert(r.tableName).SetMap(map[string]any{
			"media_file_id": s.MediaFileID,
			"extreme_metal": s.ExtremeMetal,
			"burst":         s.Burst,
			"happy":         s.Happy,
			"valence":       s.Valence,
			"analyzed_at":   s.AnalyzedAt,
		}).Suffix("ON CONFLICT (media_file_id) DO UPDATE SET extreme_metal = excluded.extreme_metal, " +
			"burst = excluded.burst, happy = excluded.happy, valence = excluded.valence, analyzed_at = excluded.analyzed_at")
		if _, err := r.executeSQL(ins); err != nil {
			return err
		}
	}
	return nil
}

func (r *songScoreRepository) GetAll() ([]model.SongScore, error) {
	sel := Select("song_score.*").From(r.tableName).
		Join("media_file ON media_file.id = song_score.media_file_id").
		OrderBy("song_score.media_file_id")
	sel = r.applyLibraryFilter(sel, "media_file")
	var res []model.SongScore
	err := r.queryAll(sel, &res)
	return res, err
}
