package model

import "time"

// ListenOutcome is how a listen ended, judged like the annotation counts.
type ListenOutcome string

const (
	ListenSkipped   ListenOutcome = "skipped"
	ListenPartial   ListenOutcome = "partial"
	ListenCompleted ListenOutcome = "completed"
)

// Listen is one listen a client reported the end of.
type Listen struct {
	ID          string    `structs:"id" json:"id"`
	UserID      string    `structs:"user_id" json:"-"`
	MediaFileID string    `structs:"media_file_id" json:"mediaFileId"`
	Player      string    `structs:"player" json:"player"`
	EndedAt     time.Time `structs:"ended_at" json:"endedAt"`
	HeardMs     int64     `structs:"heard_ms" json:"heardMs"`
	// Outcome is nil for a song whose duration is unknown, which cannot be judged.
	Outcome *ListenOutcome `structs:"outcome" json:"outcome"`
	// PlaylistID is the isolated playlist the song was played from, if any: such a listen counts there only.
	PlaylistID string `structs:"playlist_id" json:"playlistId,omitempty"`
}

type Listens []Listen

type ListenRepository interface {
	// Add records a listen of the logged user.
	Add(l *Listen) error
	// Since lists the logged user's listens that ended at or after t, oldest first, leaving out those played
	// from an isolated playlist.
	Since(t time.Time) (Listens, error)
}
