package persistence

import (
	"context"
	"errors"
	"strings"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/slice"
	"github.com/pocketbase/dbx"
)

type playQueueRepository struct {
	sqlRepository
}

func NewPlayQueueRepository(ctx context.Context, db dbx.Builder) model.PlayQueueRepository {
	r := &playQueueRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "playqueue"
	return r
}

type playQueue struct {
	ID          string    `structs:"id"`
	UserID      string    `structs:"user_id"`
	Current     int       `structs:"current"`
	Position    int64     `structs:"position"`
	ChangedBy   string    `structs:"changed_by"`
	ClientState string    `structs:"client_state"`
	Items       string    `structs:"items"`
	CreatedAt   time.Time `structs:"created_at"`
	UpdatedAt   time.Time `structs:"updated_at"`
}

func (r *playQueueRepository) Store(q *model.PlayQueue, colNames ...string) error {
	u := loggedUser(r.ctx)

	// Always find existing playqueue for this user
	existingQueue, err := r.Retrieve(q.UserID)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		log.Error(r.ctx, "Error retrieving existing playqueue", "user", u.UserName, err)
		return err
	}

	// Use existing ID if found, otherwise keep the provided ID (which may be empty for new records)
	if !errors.Is(err, model.ErrNotFound) && existingQueue.ID != "" {
		q.ID = existingQueue.ID
	}

	// When no specific columns are provided, we replace the whole queue
	if len(colNames) == 0 {
		err := r.clearPlayQueue(q.UserID)
		if err != nil {
			log.Error(r.ctx, "Error deleting previous playqueue", "user", u.UserName, err)
			return err
		}
		if len(q.Items) == 0 {
			return nil
		}
	}

	pq := r.fromModel(q)
	if pq.ID == "" {
		pq.CreatedAt = time.Now()
	}
	pq.UpdatedAt = time.Now()
	_, err = r.put(pq.ID, pq, colNames...)
	if err != nil {
		log.Error(r.ctx, "Error saving playqueue", "user", u.UserName, err)
		return err
	}
	return nil
}

func (r *playQueueRepository) RetrieveWithMediaFiles(userId string) (*model.PlayQueue, error) {
	sel := r.newSelect().Columns("*").Where(Eq{"user_id": userId})
	var res playQueue
	err := r.queryOne(sel, &res)
	q := r.toModel(&res)
	saved := q.Items
	q.Items = r.loadTracks(saved)
	q.Current, q.Position = followCurrent(saved, q.Items, q.Current, q.Position)
	return &q, err
}

// followCurrent keeps the current entry pointing at the same song once the songs gone from the library are
// dropped from the queue. If the current song itself is gone, the queue goes on at the next song that is
// left (or the last one), from its start.
func followCurrent(saved, kept model.MediaFiles, current int, position int64) (int, int64) {
	if len(kept) == 0 {
		return 0, 0
	}
	present := make(map[string]bool, len(kept))
	for _, t := range kept {
		present[t.ID] = true
	}
	before := 0
	for i, t := range saved {
		if i == current {
			if !present[t.ID] {
				position = 0
			}
			break
		}
		if present[t.ID] {
			before++
		}
	}
	if before >= len(kept) {
		return len(kept) - 1, 0
	}
	return before, position
}

func (r *playQueueRepository) Retrieve(userId string) (*model.PlayQueue, error) {
	sel := r.newSelect().Columns("*").Where(Eq{"user_id": userId})
	var res playQueue
	err := r.queryOne(sel, &res)
	return new(r.toModel(&res)), err
}

func (r *playQueueRepository) fromModel(q *model.PlayQueue) playQueue {
	pq := playQueue{
		ID:          q.ID,
		UserID:      q.UserID,
		Current:     q.Current,
		Position:    q.Position,
		ChangedBy:   q.ChangedBy,
		ClientState: q.ClientState,
		CreatedAt:   q.CreatedAt,
		UpdatedAt:   q.UpdatedAt,
	}
	var itemIDs []string
	for _, t := range q.Items {
		itemIDs = append(itemIDs, t.ID)
	}
	pq.Items = strings.Join(itemIDs, ",")
	return pq
}

func (r *playQueueRepository) toModel(pq *playQueue) model.PlayQueue {
	q := model.PlayQueue{
		ID:          pq.ID,
		UserID:      pq.UserID,
		Current:     pq.Current,
		Position:    pq.Position,
		ChangedBy:   pq.ChangedBy,
		ClientState: pq.ClientState,
		CreatedAt:   pq.CreatedAt,
		UpdatedAt:   pq.UpdatedAt,
	}
	if strings.TrimSpace(pq.Items) != "" {
		tracks := strings.SplitSeq(pq.Items, ",")
		for t := range tracks {
			q.Items = append(q.Items, model.MediaFile{ID: t})
		}
	}
	return q
}

// loadTracks loads the tracks from the database. It receives a list of track IDs and returns a list of MediaFiles
// in the same order as the input list.
func (r *playQueueRepository) loadTracks(tracks model.MediaFiles) model.MediaFiles {
	if len(tracks) == 0 {
		return nil
	}

	mfRepo := NewMediaFileRepository(r.ctx, r.db)
	trackMap := map[string]model.MediaFile{}

	// Create an iterator to collect all track IDs
	ids := slice.SeqFunc(tracks, func(t model.MediaFile) string { return t.ID })

	// Break the list in chunks, up to 500 items, to avoid hitting SQLITE_MAX_VARIABLE_NUMBER limit
	for chunk := range slice.CollectChunks(ids, 500) {
		idsFilter := Eq{"media_file.id": chunk}
		tracks, err := mfRepo.GetAll(model.QueryOptions{Filters: idsFilter})
		if err != nil {
			u := loggedUser(r.ctx)
			log.Error(r.ctx, "Could not load playqueue/bookmark's tracks", "user", u.UserName, err)
		}
		for _, t := range tracks {
			trackMap[t.ID] = t
		}
	}

	// Create a new list of tracks with the same order as the original
	// Exclude tracks that are not in the DB anymore
	newTracks := make(model.MediaFiles, 0, len(tracks))
	for _, t := range tracks {
		if track, ok := trackMap[t.ID]; ok {
			newTracks = append(newTracks, track)
		}
	}
	return newTracks
}

func (r *playQueueRepository) clearPlayQueue(userId string) error {
	return r.delete(Eq{"user_id": userId})
}

func (r *playQueueRepository) Clear(userId string) error {
	return r.clearPlayQueue(userId)
}

var _ model.PlayQueueRepository = (*playQueueRepository)(nil)
