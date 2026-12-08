package tests

import (
	"sort"

	"github.com/navidrome/navidrome/model"
)

// MockSongScoreRepo keeps scores by song.
type MockSongScoreRepo struct {
	Scores map[string]model.SongScore
}

func (m *MockSongScoreRepo) Put(scores ...model.SongScore) error {
	for _, s := range scores {
		m.Scores[s.MediaFileID] = s
	}
	return nil
}

func (m *MockSongScoreRepo) GetAll() ([]model.SongScore, error) {
	out := make([]model.SongScore, 0, len(m.Scores))
	for _, s := range m.Scores {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].MediaFileID < out[j].MediaFileID })
	return out, nil
}
