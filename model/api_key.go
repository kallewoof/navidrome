package model

import "time"

// APIKeyScopeContext lets a key only report what the user is doing (unimouseReportContext).
const APIKeyScopeContext = "context"

// APIKey is a key another app authenticates with instead of the user's password. The key itself is shown
// once, when created; only its hash is kept.
type APIKey struct {
	ID        string    `structs:"id" json:"id"`
	UserID    string    `structs:"user_id" json:"userId"`
	Name      string    `structs:"name" json:"name"`
	Scope     string    `structs:"scope" json:"scope"`
	KeyHash   string    `structs:"key_hash" json:"-"`
	CreatedAt time.Time `structs:"created_at" json:"createdAt"`
}

type APIKeys []APIKey

type APIKeyRepository interface {
	// Create issues a key named name for the user, and returns it; it cannot be read back later.
	Create(userID, name, scope string) (string, error)
	// FindByKey returns the key's record, or ErrNotFound for an unknown or revoked key.
	FindByKey(key string) (*APIKey, error)
	GetAll() (APIKeys, error)
	// Delete revokes the user's key named name; ErrNotFound when there is none.
	Delete(userID, name string) error
}
