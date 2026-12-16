package model

import "time"

// ContextEvent is a context of the user's (working out, at home) turning on or off at a time, as another app
// reported it.
type ContextEvent struct {
	ID         string    `structs:"id" json:"id"`
	UserID     string    `structs:"user_id" json:"-"`
	Context    string    `structs:"context" json:"context"`
	Active     bool      `structs:"active" json:"active"`
	At         time.Time `structs:"at" json:"at"`
	Detail     string    `structs:"detail" json:"detail"`
	Source     string    `structs:"source" json:"source"`
	ReceivedAt time.Time `structs:"received_at" json:"receivedAt"`
}

type ContextEvents []ContextEvent

// ActiveContext is a context that is on, and since when.
type ActiveContext struct {
	Context string
	Since   time.Time
}

type ContextEventRepository interface {
	// Add records an event of the logged user; the same context, state and time again is kept once.
	Add(e *ContextEvent) error
	// Since lists the logged user's events at or after t, in time order.
	Since(t time.Time) (ContextEvents, error)
	// ActiveAt lists the logged user's contexts that were on at t, by name: those whose latest event at or before t
	// turned them on, each since that event.
	ActiveAt(t time.Time) ([]ActiveContext, error)
}

// ContextLikeRepository keeps the songs the logged user liked in a context.
type ContextLikeRepository interface {
	// Set likes the song in the context, or takes the like back.
	Set(mediaFileID, context string, liked bool) error
	// For lists the contexts the song is liked in.
	For(mediaFileID string) ([]string, error)
}
