package subsonic

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/navidrome/navidrome/server/subsonic/responses"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ReportContext", func() {
	var router *Router
	var events *tests.MockContextEventRepo
	var ctx context.Context
	at := time.Date(2026, 11, 27, 7, 30, 0, 0, time.UTC)

	BeforeEach(func() {
		ds := &tests.MockDataStore{}
		router = New(ds, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		ctx = request.WithClient(request.WithUser(context.Background(), model.User{ID: "u1", UserName: "u1"}), "gym app")
		events = ds.ContextEvent(ctx).(*tests.MockContextEventRepo)
	})

	report := func(params ...string) error {
		_, err := router.ReportContext(newGetRequest(params...).WithContext(ctx))
		return err
	}

	// RD: the reported time is ignored (stored as the arrival time) or read in seconds, so a backdated end, sent
	// late by design, closes the workout at the wrong time.
	It("records the context, its state and the time it happened, with the client as source", func() {
		Expect(report("context=workout", "active=false", fmt.Sprintf("time=%d", at.UnixMilli()), "detail=Gym+A")).
			To(Succeed())

		Expect(events.Added).To(HaveLen(1))
		e := events.Added[0]
		Expect(e.Context).To(Equal("workout"))
		Expect(e.Active).To(BeFalse())
		Expect(e.At.Equal(at)).To(BeTrue())
		Expect(e.Detail).To(Equal("Gym A"))
		Expect(e.Source).To(Equal("gym app"))
	})

	// RD: a report without a time is refused, or dated at the epoch, so a sender that cannot compute the time (a
	// phone automation) cannot report at all, or reports 1970.
	It("dates a report without a time now", func() {
		before := time.Now()
		Expect(report("context=home", "active=true")).To(Succeed())

		Expect(events.Added[0].At).To(BeTemporally(">=", before))
	})

	// RD: an unrecognised state is read as false (as the lenient boolean parser does), so a sender's typo silently
	// ends the context instead of being refused.
	It("refuses a state other than true or false", func() {
		Expect(report("context=workout", "active=yes")).ToNot(Succeed())
		Expect(report("context=workout")).ToNot(Succeed())
		Expect(events.Added).To(BeEmpty())
	})

	// RD: any text is accepted as a context name or time, so a malformed report is stored as a context no question
	// asks about, or at a time of zero.
	It("refuses a malformed context, time or detail", func() {
		Expect(report("context=Working+Out", "active=true")).ToNot(Succeed())
		Expect(report("active=true")).ToNot(Succeed())
		Expect(report("context=workout", "active=true", "time=yesterday")).ToNot(Succeed())
		Expect(report("context=workout", "active=true", "detail="+strings.Repeat("x", 256))).ToNot(Succeed())
		Expect(events.Added).To(BeEmpty())
	})
})

var _ = Describe("Like here", func() {
	var router *Router
	var ds *tests.MockDataStore
	var ctx context.Context
	now := time.Now()

	BeforeEach(func() {
		ds = &tests.MockDataStore{}
		router = New(ds, nil, nil, nil, nil, nil, nil, &fakeEventBroker{}, nil, nil, nil, nil, nil, nil, nil, nil)
		ctx = request.WithUser(context.Background(), model.User{ID: "u1", UserName: "u1"})
		ds.MediaFile(ctx).(*tests.MockMediaFileRepo).SetData(model.MediaFiles{{ID: "s1", Title: "Song 1"}})
	})

	on := func(name string, active bool, at time.Time) {
		Expect(ds.ContextEvent(ctx).Add(&model.ContextEvent{Context: name, Active: active, At: at})).To(Succeed())
	}
	call := func(f func(*http.Request) (*responses.Subsonic, error), params ...string) (*responses.Subsonic, error) {
		return f(newGetRequest(params...).WithContext(ctx))
	}

	// RD: a like here is taken while no context is on, so it is kept for no context (or for whichever ended last).
	It("refuses a like here while no context is on", func() {
		on("workout", true, now.Add(-2*time.Hour))
		on("workout", false, now.Add(-time.Hour))

		_, err := call(router.LikeHere, "id=s1")

		Expect(err).To(MatchError(ContainSubstring("no context")))
		liked, _ := ds.ContextLike(ctx).For("s1")
		Expect(liked).To(BeEmpty())
	})

	// RD: a like here is kept for the context but the song is not starred, so the plain like the user also meant
	// is missing everywhere else; or it is kept for every context ever seen, not those on now.
	It("likes the song in the contexts on now, and stars it", func() {
		on("home", true, now.Add(-3*time.Hour))
		on("home", false, now.Add(-2*time.Hour))
		on("workout", true, now.Add(-time.Minute))

		resp, err := call(router.LikeHere, "id=s1")

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.ContextNow.Active).To(Equal([]string{"workout"}))
		Expect(resp.ContextNow.Liked).To(Equal([]string{"workout"}))
		mf, _ := ds.MediaFile(ctx).Get("s1")
		Expect(mf.Starred).To(BeTrue())
	})

	// RD: liking here restars a song that is a favourite already, so its star is dated now and an old favourite
	// sorts as just added; the user likes here mostly while playing only favourites.
	It("leaves the star date of a song starred already", func() {
		on("workout", true, now.Add(-time.Minute))
		starredAt := now.Add(-365 * 24 * time.Hour)
		ds.MediaFile(ctx).(*tests.MockMediaFileRepo).SetData(model.MediaFiles{
			{ID: "s1", Title: "Song 1", Annotations: model.Annotations{Starred: true, StarredAt: &starredAt}}})

		_, err := call(router.LikeHere, "id=s1")

		Expect(err).ToNot(HaveOccurred())
		mf, _ := ds.MediaFile(ctx).Get("s1")
		Expect(mf.StarredAt).To(HaveValue(BeTemporally("==", starredAt)))
	})

	// RD: a like for an id that is no song is kept, so the likes name songs that do not exist.
	It("refuses a song that does not exist", func() {
		on("workout", true, now.Add(-time.Minute))

		_, err := call(router.LikeHere, "id=nope")

		Expect(err).To(HaveOccurred())
		liked, _ := ds.ContextLike(ctx).For("nope")
		Expect(liked).To(BeEmpty())
	})

	// RD: taking a like here back also unstars the song, so undoing "here" undoes the plain like too.
	It("takes the like here back and keeps the star", func() {
		on("workout", true, now.Add(-time.Minute))
		_, err := call(router.LikeHere, "id=s1")
		Expect(err).ToNot(HaveOccurred())

		resp, err := call(router.LikeHere, "id=s1", "liked=false")

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.ContextNow.Liked).To(BeEmpty())
		mf, _ := ds.MediaFile(ctx).Get("s1")
		Expect(mf.Starred).To(BeTrue())
	})

	// RD: the context check reads the song's likes from another song, or leaves out the active contexts, so the
	// app cannot tell whether to offer the button or show it as on.
	It("tells what is on now and where the song is liked", func() {
		on("workout", true, now.Add(-time.Minute))
		Expect(ds.ContextLike(ctx).Set("s1", "home", true)).To(Succeed())
		Expect(ds.ContextLike(ctx).Set("s2", "workout", true)).To(Succeed())

		resp, err := call(router.GetContextNow, "id=s1")

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.ContextNow.Active).To(Equal([]string{"workout"}))
		Expect(resp.ContextNow.Liked).To(Equal([]string{"home"}))
	})
})
