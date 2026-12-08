package model

import "time"

// SongScore is how a song sounds, as an analysis outside navidrome measured it.
type SongScore struct {
	MediaFileID string `structs:"media_file_id" json:"id"`
	// ExtremeMetal is the likelihood, 0 to 1, of the song's strongest extreme-metal style (death, black, grind,
	// thrash, metalcore and the like) among the Discogs styles.
	ExtremeMetal float64 `structs:"extreme_metal" json:"extremeMetal"`
	// Burst is the biggest sudden rise of loudness, in LU over the 10 s before it, that ends louder than the
	// song's average.
	Burst float64 `structs:"burst" json:"burst"`
	// Happy is the likelihood, 0 to 1, that the song sounds happy.
	Happy float64 `structs:"happy" json:"happy"`
	// Valence is how positive the song sounds, 1 to 9.
	Valence    float64   `structs:"valence" json:"valence"`
	AnalyzedAt time.Time `structs:"analyzed_at" json:"analyzedAt"`
}

type SongScoreRepository interface {
	// Put stores the scores, replacing any the songs had.
	Put(scores ...SongScore) error
	// GetAll lists the scores of the songs the logged user can see.
	GetAll() ([]SongScore, error)
}
