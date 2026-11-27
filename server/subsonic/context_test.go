package subsonic

import (
	"context"
	"fmt"
	"strings"
	"time"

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
