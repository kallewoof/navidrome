package persistence

import (
	"context"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/id"
	"github.com/pocketbase/dbx"
)

type listenRepository struct {
	sqlRepository
}

func NewListenRepository(ctx context.Context, db dbx.Builder) model.ListenRepository {
	r := &listenRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "listen"
	return r
}

func (r *listenRepository) Add(l *model.Listen) error {
	l.ID = id.NewRandom()
	l.UserID = loggedUser(r.ctx).ID
	ins := Insert(r.tableName).SetMap(map[string]any{
		"id":            l.ID,
		"user_id":       l.UserID,
		"media_file_id": l.MediaFileID,
		"player":        l.Player,
		"ended_at":      l.EndedAt,
		"heard_ms":      l.HeardMs,
		"outcome":       l.Outcome,
		"playlist_id":   l.PlaylistID,
	})
	_, err := r.executeSQL(ins)
	return err
}

func (r *listenRepository) Since(t time.Time) (model.Listens, error) {
	sel := Select("*").From(r.tableName).
		Where(And{Eq{"user_id": loggedUser(r.ctx).ID, "playlist_id": ""}, GtOrEq{"ended_at": t}}).
		OrderBy("ended_at", "rowid")
	var res model.Listens
	err := r.queryAll(sel, &res)
	return res, err
}
