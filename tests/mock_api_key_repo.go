package tests

import (
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/id"
)

// MockAPIKeyRepo holds keys by their plain value, as a test hands them out.
type MockAPIKeyRepo struct {
	Keys map[string]model.APIKey
}

func (m *MockAPIKeyRepo) Create(userID, name, scope string) (string, error) {
	key := "key-" + id.NewRandom()
	m.Keys[key] = model.APIKey{ID: name, UserID: userID, Name: name, Scope: scope}
	return key, nil
}

func (m *MockAPIKeyRepo) FindByKey(key string) (*model.APIKey, error) {
	k, ok := m.Keys[key]
	if !ok {
		return nil, model.ErrNotFound
	}
	return &k, nil
}

func (m *MockAPIKeyRepo) GetAll() (model.APIKeys, error) {
	var res model.APIKeys
	for _, k := range m.Keys {
		res = append(res, k)
	}
	return res, nil
}

func (m *MockAPIKeyRepo) Delete(userID, name string) error {
	for key, k := range m.Keys {
		if k.UserID == userID && k.Name == name {
			delete(m.Keys, key)
			return nil
		}
	}
	return model.ErrNotFound
}
