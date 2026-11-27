package persistence

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/id"
	"github.com/pocketbase/dbx"
)

type apiKeyRepository struct {
	sqlRepository
}

func NewAPIKeyRepository(ctx context.Context, db dbx.Builder) model.APIKeyRepository {
	r := &apiKeyRepository{}
	r.ctx = ctx
	r.db = db
	r.tableName = "api_key"
	return r
}

// hashAPIKey is what is stored and looked up: a key is 256 random bits, so a plain SHA-256 is enough (no salt
// or stretching, which protect guessable passwords).
func hashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func (r *apiKeyRepository) Create(userID, name, scope string) (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	key := base64.RawURLEncoding.EncodeToString(b[:])
	ins := Insert(r.tableName).SetMap(map[string]any{
		"id":         id.NewRandom(),
		"user_id":    userID,
		"name":       name,
		"scope":      scope,
		"key_hash":   hashAPIKey(key),
		"created_at": time.Now(),
	})
	if _, err := r.executeSQL(ins); err != nil {
		return "", err
	}
	return key, nil
}

func (r *apiKeyRepository) FindByKey(key string) (*model.APIKey, error) {
	var res model.APIKey
	err := r.queryOne(Select("*").From(r.tableName).Where(Eq{"key_hash": hashAPIKey(key)}), &res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *apiKeyRepository) GetAll() (model.APIKeys, error) {
	var res model.APIKeys
	err := r.queryAll(Select("*").From(r.tableName).OrderBy("user_id", "name"), &res)
	return res, err
}

func (r *apiKeyRepository) Delete(userID, name string) error {
	n, err := r.executeSQL(Delete(r.tableName).Where(Eq{"user_id": userID, "name": name}))
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
