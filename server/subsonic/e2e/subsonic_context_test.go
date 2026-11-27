package e2e

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Context reports with an API key", Ordered, func() {
	var key string

	BeforeAll(func() {
		setupTestDB()
		var err error
		key, err = ds.APIKey(ctx).Create(adminUser.ID, "gym app", model.APIKeyScopeContext)
		Expect(err).ToNot(HaveOccurred())
	})

	withKey := func(endpoint string, params ...string) *responses.Subsonic {
		q := url.Values{"apiKey": {key}, "v": {"1.16.1"}, "c": {"gym-app"}, "f": {"json"}}
		for i := 0; i < len(params); i += 2 {
			q.Add(params[i], params[i+1])
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/"+endpoint+"?"+q.Encode(), nil))
		return parseJSONResponse(w)
	}

	// RD: the endpoint is routed behind the player middleware or the key is not accepted on it, so the gym app's
	// reports fail end to end although each part passes on its own.
	It("records a report sent with the key on the user's timeline", func() {
		at := time.Date(2026, 11, 27, 7, 0, 0, 0, time.UTC)
		resp := withKey("unimouseReportContext", "context", "workout", "active", "true",
			"time", fmt.Sprint(at.UnixMilli()), "detail", "Gym A")
		Expect(resp.Status).To(Equal(responses.StatusOK))

		events, err := ds.ContextEvent(ctx).Since(at)
		Expect(err).ToNot(HaveOccurred())
		Expect(events).To(HaveLen(1))
		Expect(events[0].Source).To(Equal("gym-app"))
		Expect(events[0].Detail).To(Equal("Gym A"))
	})

	// RD: the key works on every endpoint, so an app given it to report workouts can read and change the library.
	It("refuses the key elsewhere", func() {
		resp := withKey("getStarred2")
		Expect(resp.Status).To(Equal(responses.StatusFailed))
		Expect(resp.Error.Code).To(Equal(responses.ErrorAuthorizationFail))
	})
})
