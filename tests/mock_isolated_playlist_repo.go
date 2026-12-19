package tests

import (
	"sort"

	"github.com/navidrome/navidrome/model"
)

// MockIsolatedPlaylistRepo keeps the isolated playlists and, for one user, the likes within them. Listening
// comes from Listens, as the listen log would give it.
type MockIsolatedPlaylistRepo struct {
	Isolated map[string]bool
	Likes    map[string]map[string]bool // playlist, then song
	Listens  map[string][]model.PlaylistSongListening
}

func (m *MockIsolatedPlaylistRepo) IsIsolated(playlistID string) (bool, error) {
	return m.Isolated[playlistID], nil
}

func (m *MockIsolatedPlaylistRepo) Set(playlistID string, isolated bool) error {
	if isolated {
		m.Isolated[playlistID] = true
	} else {
		delete(m.Isolated, playlistID)
	}
	return nil
}

func (m *MockIsolatedPlaylistRepo) IDs() ([]string, error) {
	ids := []string{}
	for id := range m.Isolated {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

func (m *MockIsolatedPlaylistRepo) Like(playlistID, mediaFileID string, liked bool) error {
	if m.Likes[playlistID] == nil {
		m.Likes[playlistID] = map[string]bool{}
	}
	if liked {
		m.Likes[playlistID][mediaFileID] = true
	} else {
		delete(m.Likes[playlistID], mediaFileID)
	}
	return nil
}

func (m *MockIsolatedPlaylistRepo) Listening(playlistID string) ([]model.PlaylistSongListening, error) {
	return append([]model.PlaylistSongListening{}, m.Listens[playlistID]...), nil
}
