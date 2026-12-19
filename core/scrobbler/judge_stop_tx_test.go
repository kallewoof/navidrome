package scrobbler

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/conf/configtest"
	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/persistence"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// failingListens is the real store, with the listen log failing while fail is set, inside transactions too.
type failingListens struct {
	model.DataStore
	fail *bool
}

func (f failingListens) Listen(ctx context.Context) model.ListenRepository {
	if *f.fail {
		return brokenListens{}
	}
	return f.DataStore.Listen(ctx)
}

func (f failingListens) WithTx(block func(tx model.DataStore) error, label ...string) error {
	return f.DataStore.WithTx(func(tx model.DataStore) error {
		return block(failingListens{DataStore: tx, fail: f.fail})
	}, label...)
}

type brokenListens struct{}

func (brokenListens) Add(*model.Listen) error                { return errors.New("disk full") }
func (brokenListens) Since(time.Time) (model.Listens, error) { return nil, nil }

var _ = Describe("judgeStop on a real database", func() {
	// db.Db() is a process-wide singleton that this DeferCleanup closes for the whole binary; keep this the only
	// real-DB spec in this package.
	var ds model.DataStore
	var ctx context.Context
	var fail bool
	track := &model.MediaFile{ID: "song-1", Duration: 180}

	BeforeEach(func() {
		DeferCleanup(configtest.SetupConfig())
		conf.Server.DbPath = filepath.Join(GinkgoT().TempDir(), "judge-stop.db") + "?_journal_mode=WAL"
		DeferCleanup(db.Init(GinkgoT().Context()))
		real := persistence.New(db.Db())
		user := model.User{UserName: "listener", NewPassword: "pw"}
		Expect(real.User(GinkgoT().Context()).Put(&user)).To(Succeed())
		ctx = request.WithUser(GinkgoT().Context(), user)
		fail = false
		ds = failingListens{DataStore: real, fail: &fail}
	})

	skips := func() int64 {
		var n int64
		_ = db.Db().QueryRow(`select coalesce(sum(skip_count), 0) from annotation where item_id = ?`, track.ID).Scan(&n)
		return n
	}

	// RD: the outcome is counted before the listen is logged, outside one transaction, so a stop whose log write
	// fails keeps its count and the client's retry counts the skip twice, against one listen in the history.
	It("counts a stop once, logged or not at all, when the log write fails and the stop is retried", func() {
		tracker := newPlayTracker(ds, &fakeEventBroker{}, nil)
		fail = true
		Expect(tracker.judgeStop(ctx, track, "Client A", "", 10_000, time.Now())).ToNot(Succeed())
		Expect(skips()).To(BeZero())

		fail = false
		Expect(tracker.judgeStop(ctx, track, "Client A", "", 10_000, time.Now())).To(Succeed())

		Expect(skips()).To(Equal(int64(1)))
		listens, err := ds.Listen(ctx).Since(time.Time{})
		Expect(err).ToNot(HaveOccurred())
		Expect(listens).To(HaveLen(1))
	})
})
