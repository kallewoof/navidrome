package subsonic

import (
	"net/http"
	"regexp"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils/req"
)

var contextName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

// maxContextDetail bounds the free-text detail (a gym's name) to the column's size.
const maxContextDetail = 255

// ReportContext records that one of the user's contexts (`context`, such as workout or home) turned on or off
// (`active`, true or false) at `time` (milliseconds since the epoch; now when absent), with an optional
// `detail` (extension unimouseContext). Other apps send it, usually with an API key of scope context. The
// client name is kept as the event's source.
func (api *Router) ReportContext(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	name, err := p.String("context")
	if err != nil {
		return nil, err
	}
	if !contextName.MatchString(name) {
		return nil, newError(responses.ErrorGeneric, "context must be a lowercase name of up to 32 letters, digits and underscores")
	}
	rawActive, err := p.String("active")
	if err != nil {
		return nil, err
	}
	var active bool
	switch rawActive {
	case "true":
		active = true
	case "false":
	default:
		return nil, newError(responses.ErrorGeneric, "active must be true or false")
	}
	at := time.Now()
	if p.StringPtr("time") != nil {
		ms, err := p.Int64("time")
		if err != nil {
			return nil, newError(responses.ErrorGeneric, "time must be milliseconds since the epoch")
		}
		at = time.UnixMilli(ms)
	}
	detail := p.StringOr("detail", "")
	if len(detail) > maxContextDetail {
		return nil, newError(responses.ErrorGeneric, "detail is longer than 255 bytes")
	}
	client, _ := request.ClientFrom(r.Context())
	err = api.ds.ContextEvent(r.Context()).Add(&model.ContextEvent{
		Context: name, Active: active, At: at, Detail: detail, Source: client,
	})
	if err != nil {
		return nil, err
	}
	return newResponse(), nil
}

// GetContextNow lists the user's contexts that are on now and, for the song `id` if given, the contexts it is
// liked in (extension unimouseContextLikes).
func (api *Router) GetContextNow(r *http.Request) (*responses.Subsonic, error) {
	return api.contextNow(r, req.Params(r).StringOr("id", ""))
}

// LikeHere likes the song `id` in every context that is on now, and stars it unless it is starred already, which
// would date an old favourite now; with `liked=false` it takes the likes in those contexts back and leaves the
// star (extension unimouseContextLikes).
func (api *Router) LikeHere(r *http.Request) (*responses.Subsonic, error) {
	p := req.Params(r)
	id, err := p.String("id")
	if err != nil {
		return nil, err
	}
	liked := p.StringOr("liked", "true")
	if liked != "true" && liked != "false" {
		return nil, newError(responses.ErrorGeneric, "liked must be true or false")
	}
	ctx := r.Context()
	mf, err := api.ds.MediaFile(ctx).Get(id)
	if err != nil {
		return nil, songError(err)
	}
	active, err := api.ds.ContextEvent(ctx).ActiveAt(time.Now())
	if err != nil {
		return nil, err
	}
	if len(active) == 0 {
		return nil, newError(responses.ErrorDataNotFound, "no context is on now")
	}
	err = api.ds.WithTx(func(tx model.DataStore) error {
		for _, c := range active {
			if err := tx.ContextLike(ctx).Set(id, c.Context, liked == "true"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if liked == "true" && !mf.Starred {
		if err := api.setStar(ctx, true, id); err != nil {
			return nil, err
		}
	}
	return api.contextNow(r, id)
}

func (api *Router) contextNow(r *http.Request, id string) (*responses.Subsonic, error) {
	ctx := r.Context()
	active, err := api.ds.ContextEvent(ctx).ActiveAt(time.Now())
	if err != nil {
		return nil, err
	}
	liked := []string{}
	if id != "" {
		if liked, err = api.ds.ContextLike(ctx).For(id); err != nil {
			return nil, err
		}
	}
	names := make([]string, len(active))
	for i, c := range active {
		names[i] = c.Context
	}
	response := newResponse()
	response.ContextNow = &responses.ContextNow{Active: names, Liked: liked}
	return response, nil
}
