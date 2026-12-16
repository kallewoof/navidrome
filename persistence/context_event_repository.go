package persistence

import (
	"context"
	"sort"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/id"
	"github.com/pocketbase/dbx"
)

type contextEventRepository struct {
	sqlRepository
}

func NewContextEventRepository(ctx context.Context, db dbx.Builder) model.ContextEventRepository {
	r := &contextEventRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "context_event"
	return r
}

func (r *contextEventRepository) Add(e *model.ContextEvent) error {
	e.ID = id.NewRandom()
	e.UserID = loggedUser(r.ctx).ID
	e.ReceivedAt = time.Now()
	// A sender retries what it could not confirm, so the same report arriving twice is kept once.
	ins := Insert(r.tableName).SetMap(map[string]any{
		"id":          e.ID,
		"user_id":     e.UserID,
		"context":     e.Context,
		"active":      e.Active,
		"at":          e.At,
		"detail":      e.Detail,
		"source":      e.Source,
		"received_at": e.ReceivedAt,
	}).Suffix("ON CONFLICT (user_id, context, active, at) DO NOTHING")
	_, err := r.executeSQL(ins)
	return err
}

func (r *contextEventRepository) Since(t time.Time) (model.ContextEvents, error) {
	sel := Select("*").From(r.tableName).
		Where(And{Eq{"user_id": loggedUser(r.ctx).ID}, GtOrEq{"at": t}}).
		OrderBy("at", "rowid")
	var res model.ContextEvents
	err := r.queryAll(sel, &res)
	return res, err
}

func (r *contextEventRepository) ActiveAt(t time.Time) ([]model.ActiveContext, error) {
	var events model.ContextEvents
	err := r.queryAll(Select("*").From(r.tableName).
		Where(And{Eq{"user_id": loggedUser(r.ctx).ID}, LtOrEq{"at": t}}).
		OrderBy("at", "rowid"), &events)
	if err != nil {
		return nil, err
	}
	latest := map[string]model.ContextEvent{}
	for _, e := range events {
		latest[e.Context] = e
	}
	active := []model.ActiveContext{}
	for c, e := range latest {
		if e.Active {
			active = append(active, model.ActiveContext{Context: c, Since: e.At})
		}
	}
	sort.Slice(active, func(i, j int) bool { return active[i].Context < active[j].Context })
	return active, nil
}
