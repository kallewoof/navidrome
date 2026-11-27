package tests

import (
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
