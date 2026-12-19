package persistence

import (
	"context"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/pocketbase/dbx"
)

type isolatedPlaylistRepository struct {
	sqlRepository
}

func NewIsolatedPlaylistRepository(ctx context.Context, db dbx.Builder) model.IsolatedPlaylistRepository {
	r := &isolatedPlaylistRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "isolated_playlist"
	return r
}

func (r *isolatedPlaylistRepository) IsIsolated(playlistID string) (bool, error) {
	var ids []string
	err := r.queryAllSlice(Select("playlist_id").From(r.tableName).Where(Eq{"playlist_id": playlistID}), &ids)
	return len(ids) > 0, err
}

func (r *isolatedPlaylistRepository) Set(playlistID string, isolated bool) error {
	if !isolated {
		_, err := r.executeSQL(Delete(r.tableName).Where(Eq{"playlist_id": playlistID}))
		return err
	}
	_, err := r.executeSQL(Insert(r.tableName).Columns("playlist_id").Values(playlistID).
		Suffix("ON CONFLICT (playlist_id) DO NOTHING"))
	return err
}

func (r *isolatedPlaylistRepository) IDs() ([]string, error) {
	var ids []string
	err := r.queryAllSlice(Select("playlist_id").From(r.tableName).OrderBy("playlist_id"), &ids)
	if ids == nil {
		ids = []string{}
	}
	return ids, err
}

func (r *isolatedPlaylistRepository) Like(playlistID, mediaFileID string, liked bool) error {
	user := loggedUser(r.ctx).ID
	if !liked {
		_, err := r.executeSQL(Delete("playlist_like").
			Where(Eq{"user_id": user, "playlist_id": playlistID, "media_file_id": mediaFileID}))
		return err
	}
	_, err := r.executeSQL(Insert("playlist_like").SetMap(map[string]any{
		"user_id": user, "playlist_id": playlistID, "media_file_id": mediaFileID, "created_at": time.Now(),
	}).Suffix("ON CONFLICT (user_id, playlist_id, media_file_id) DO NOTHING"))
	return err
}

func (r *isolatedPlaylistRepository) Listening(playlistID string) ([]model.PlaylistSongListening, error) {
	user := loggedUser(r.ctx).ID
	var listens model.Listens
	err := r.queryAll(Select("*").From("listen").
		Where(Eq{"user_id": user, "playlist_id": playlistID}).OrderBy("ended_at", "rowid"), &listens)
	if err != nil {
		return nil, err
	}
	var liked []string
	err = r.queryAllSlice(Select("media_file_id").From("playlist_like").
		Where(Eq{"user_id": user, "playlist_id": playlistID}).OrderBy("media_file_id"), &liked)
	if err != nil {
		return nil, err
	}
	res := []model.PlaylistSongListening{}
	at := map[string]int{}
	song := func(id string) *model.PlaylistSongListening {
		i, ok := at[id]
		if !ok {
			i = len(res)
			at[id] = i
			res = append(res, model.PlaylistSongListening{MediaFileID: id})
		}
		return &res[i]
	}
	for _, l := range listens {
		s := song(l.MediaFileID)
		switch {
		case l.Outcome == nil || *l.Outcome == model.ListenPartial:
			s.Plays++
		case *l.Outcome == model.ListenCompleted:
			s.Plays++
			s.Completes++
		case *l.Outcome == model.ListenSkipped:
			s.Skips++
		}
		ended := l.EndedAt
		s.LastHeard = &ended
	}
	for _, id := range liked {
		song(id).Liked = true
	}
	return res, nil
}
