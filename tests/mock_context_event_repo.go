package tests

import (
	"sort"
	"time"

	"github.com/navidrome/navidrome/model"
)

// MockContextEventRepo keeps the events added, for every user.
type MockContextEventRepo struct {
	Added []model.ContextEvent
}

func (m *MockContextEventRepo) Add(e *model.ContextEvent) error {
	m.Added = append(m.Added, *e)
	return nil
}

func (m *MockContextEventRepo) Since(t time.Time) (model.ContextEvents, error) {
	var res model.ContextEvents
	for _, e := range m.Added {
		if !e.At.Before(t) {
			res = append(res, e)
		}
	}
	return res, nil
}

func (m *MockContextEventRepo) ActiveAt(t time.Time) ([]model.ActiveContext, error) {
	latest := map[string]model.ContextEvent{}
	for _, e := range m.Added {
		if e.At.After(t) {
			continue
		}
		if prev, ok := latest[e.Context]; !ok || !e.At.Before(prev.At) {
			latest[e.Context] = e
		}
	}
	out := []model.ActiveContext{}
	for c, e := range latest {
		if e.Active {
			out = append(out, model.ActiveContext{Context: c, Since: e.At})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Context < out[j].Context })
	return out, nil
}
