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
