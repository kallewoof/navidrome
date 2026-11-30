package tests

import "sort"

// MockContextLikeRepo keeps likes by song, then context, for one user.
type MockContextLikeRepo struct {
	Likes map[string]map[string]bool
}

func (m *MockContextLikeRepo) Set(mediaFileID, context string, liked bool) error {
	if m.Likes[mediaFileID] == nil {
		m.Likes[mediaFileID] = map[string]bool{}
	}
	if liked {
		m.Likes[mediaFileID][context] = true
	} else {
		delete(m.Likes[mediaFileID], context)
	}
	return nil
}

func (m *MockContextLikeRepo) For(mediaFileID string) ([]string, error) {
	out := []string{}
	for c := range m.Likes[mediaFileID] {
		out = append(out, c)
	}
	sort.Strings(out)
	return out, nil
}
