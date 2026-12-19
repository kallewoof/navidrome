package subsonic

import (
	"context"
	"errors"
	"net/http"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils/req"
)

// SetPlaylistIsolated isolates the playlist `id` (`isolated=true`), so that songs played from it count only
// within it, or ends its isolation (`isolated=false`), keeping what was counted there. Only the playlist's
// owner, or an admin, may (extension unimouseIsolatedPlaylists).
func (api *Router) SetPlaylistIsolated(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}
	isolated, err := trueOrFalse(p, "isolated")
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	pls, err := api.visiblePlaylist(ctx, id)
	if err != nil {
		return nil, err
	}
	user, _ := request.UserFrom(ctx)
	if pls.OwnerID != user.ID && !user.IsAdmin {
		return nil, newError(responses.ErrorAuthorizationFail, "only the playlist's owner can isolate it")
	}
	if err := api.ds.IsolatedPlaylist(ctx).Set(id, isolated); err != nil {
		return nil, err
	}
	return newResponse(), nil
}

// GetPlaylistListening lists the user's record within the playlist `id`: for each song heard from it while it
// was isolated, or liked in it, its plays, completions, skips, when it was last heard, and whether it is liked
// there (extension unimouseIsolatedPlaylists).
func (api *Router) GetPlaylistListening(r *http.Request) (*responses.Subsonic, error) {
	id, err := req.Params(r).String("id")
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	if _, err := api.visiblePlaylist(ctx, id); err != nil {
		return nil, err
	}
	listening, err := api.ds.IsolatedPlaylist(ctx).Listening(id)
	if err != nil {
		return nil, err
	}
	songs := make([]responses.PlaylistSongListening, len(listening))
	for i, l := range listening {
		songs[i] = responses.PlaylistSongListening{
			ID: l.MediaFileID, Plays: int32(l.Plays), Completes: int32(l.Completes), Skips: int32(l.Skips),
			LastHeard: l.LastHeard, Liked: l.Liked,
		}
	}
	response := newResponse()
	response.PlaylistListening = &responses.PlaylistListening{Song: songs}
	return response, nil
}

// LikeInPlaylist likes the song `id` within the isolated playlist `playlistId`, without starring it, or takes
// the like back with `liked=false` (extension unimouseIsolatedPlaylists).
func (api *Router) LikeInPlaylist(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}
	playlistID, err := p.String("playlistId")
	if err != nil {
		return nil, err
	}
	liked := true
	if p.StringPtr("liked") != nil {
		if liked, err = trueOrFalse(p, "liked"); err != nil {
			return nil, err
		}
	}
	ctx := r.Context()
	if _, err := api.isolatedPlaylist(ctx, playlistID); err != nil {
		return nil, err
	}
	if _, err := api.ds.MediaFile(ctx).Get(id); err != nil {
		return nil, songError(err)
	}
	if err := api.ds.IsolatedPlaylist(ctx).Like(playlistID, id, liked); err != nil {
		return nil, err
	}
	return newResponse(), nil
}

// isolatedPlaylist is the playlist id, which the user can see and which is isolated; anything else is refused,
// so a listen or like meant for the playlist is never counted as one outside it.
func (api *Router) isolatedPlaylist(ctx context.Context, id string) (*model.Playlist, error) {
	pls, err := api.visiblePlaylist(ctx, id)
	if err != nil {
		return nil, err
	}
	isolated, err := api.ds.IsolatedPlaylist(ctx).IsIsolated(id)
	if err != nil {
		return nil, err
	}
	if !isolated {
		return nil, newError(responses.ErrorGeneric, "playlist %s is not isolated", id)
	}
	return pls, nil
}

func (api *Router) visiblePlaylist(ctx context.Context, id string) (*model.Playlist, error) {
	pls, err := api.ds.Playlist(ctx).Get(id)
	if errors.Is(err, model.ErrNotFound) {
		return nil, newError(responses.ErrorDataNotFound, "playlist not found")
	}
	return pls, err
}

func trueOrFalse(p *req.Values, name string) (bool, error) {
	v, err := p.String(name)
	if err != nil {
		return false, err
	}
	switch v {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, newError(responses.ErrorGeneric, "%s must be true or false", name)
}
