package subsonic

import (
	"net/http"

	"github.com/navidrome/navidrome/server/subsonic/responses"
)

// GetSongScores lists how the user's songs sound, for clients to filter by context or mix (extension
// unimouseSongScores). A song without scores is not listed.
func (api *Router) GetSongScores(r *http.Request) (*responses.Subsonic, error) {
	scores, err := api.ds.SongScore(r.Context()).GetAll()
	if err != nil {
		return nil, err
	}
	list := make([]responses.SongScore, len(scores))
	for i, s := range scores {
		list[i] = responses.SongScore{ID: s.MediaFileID, ExtremeMetal: s.ExtremeMetal, Burst: s.Burst,
			Happy: s.Happy, Valence: s.Valence}
	}
	response := newResponse()
	response.SongScores = &responses.SongScores{Score: list}
	return response, nil
}
