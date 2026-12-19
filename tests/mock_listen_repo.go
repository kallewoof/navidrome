package tests

import (
	"errors"
	"time"

	"github.com/navidrome/navidrome/model"
)

// MockListenRepo keeps the listens added, for every user.
type MockListenRepo struct {
	Added []model.Listen
	Err   bool
}

func (m *MockListenRepo) Add(l *model.Listen) error {
	if m.Err {
		return errors.New("error")
	}
	m.Added = append(m.Added, *l)
	return nil
}

func (m *MockListenRepo) Since(t time.Time) (model.Listens, error) {
	var res model.Listens
	for _, l := range m.Added {
		if !l.EndedAt.Before(t) && l.PlaylistID == "" {
			res = append(res, l)
		}
	}
	return res, nil
}
