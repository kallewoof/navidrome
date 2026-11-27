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

type ContextEventRepository interface {
	// Add records an event of the logged user; the same context, state and time again is kept once.
	Add(e *ContextEvent) error
	// Since lists the logged user's events at or after t, in time order.
	Since(t time.Time) (ContextEvents, error)
}
