package persistence

import (
	"context"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type contextLikeRepository struct {
	sqlRepository
}

func NewContextLikeRepository(ctx context.Context, db dbx.Builder) model.ContextLikeRepository {
	r := &contextLikeRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "context_like"
	return r
}

func (r *contextLikeRepository) Set(mediaFileID, context string, liked bool) error {
	user := loggedUser(r.ctx).ID
	if !liked {
		_, err := r.executeSQL(Delete(r.tableName).Where(Eq{"user_id": user, "media_file_id": mediaFileID, "context": context}))
		return err
	}
	_, err := r.executeSQL(Insert(r.tableName).SetMap(map[string]any{
		"user_id": user, "media_file_id": mediaFileID, "context": context, "created_at": time.Now(),
	}).Suffix("ON CONFLICT (user_id, media_file_id, context) DO NOTHING"))
	return err
}

func (r *contextLikeRepository) For(mediaFileID string) ([]string, error) {
	var contexts []string
	err := r.queryAllSlice(Select("context").From(r.tableName).
		Where(Eq{"user_id": loggedUser(r.ctx).ID, "media_file_id": mediaFileID}).OrderBy("context"), &contexts)
	if contexts == nil {
		contexts = []string{}
	}
	return contexts, err
}
