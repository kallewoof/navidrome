package model

import "time"

// PlaylistSongListening is the logged user's record of one song played from an isolated playlist.
type PlaylistSongListening struct {
	MediaFileID string `structs:"media_file_id"`
	// Plays are the listens heard past the play threshold (partial or completed), and those of a song without
	// a duration, which cannot be judged.
	Plays     int        `structs:"plays"`
	Completes int        `structs:"completes"`
	Skips     int        `structs:"skips"`
	LastHeard *time.Time `structs:"last_heard"`
	Liked     bool       `structs:"liked"`
}

// IsolatedPlaylistRepository keeps which playlists are isolated, and the logged user's likes and listening
// within them. Listens themselves are in the listen log, with their playlist.
type IsolatedPlaylistRepository interface {
	// IsIsolated says whether the playlist is isolated.
	IsIsolated(playlistID string) (bool, error)
	// Set isolates the playlist, or ends its isolation; its listens and likes are kept either way.
	Set(playlistID string, isolated bool) error
	// IDs lists the isolated playlists.
	IDs() ([]string, error)
	// Like likes the song within the playlist, or takes the like back.
	Like(playlistID, mediaFileID string, liked bool) error
	// Listening lists the logged user's record within the playlist: every song heard from it or liked in it.
	Listening(playlistID string) ([]PlaylistSongListening, error)
}
