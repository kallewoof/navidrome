package persistence

import (
	"context"
	"time"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pocketbase/dbx"
)

var _ = Describe("APIKeyRepository", func() {
	var repo model.APIKeyRepository

	BeforeEach(func() {
		repo = NewAPIKeyRepository(log.NewContext(GinkgoT().Context()), GetDBXBuilder())
		DeferCleanup(func() { _, _ = GetDBXBuilder().Delete("api_key", dbx.NewExp("1=1")).Execute() })
	})

	// RD: the key is stored as given, so anyone who reads the database (or a backup) can use it.
	It("finds a key by its value but keeps only its hash", func() {
		key, err := repo.Create(adminUser.ID, "gym app", model.APIKeyScopeContext)
		Expect(err).ToNot(HaveOccurred())

		found, err := repo.FindByKey(key)
		Expect(err).ToNot(HaveOccurred())
		Expect(found.UserID).To(Equal(adminUser.ID))
		Expect(found.Scope).To(Equal(model.APIKeyScopeContext))

		var stored []string
		Expect(GetDBXBuilder().Select("key_hash").From("api_key").Column(&stored)).To(Succeed())
		Expect(stored).To(HaveLen(1))
		Expect(stored[0]).ToNot(Equal(key))
		Expect(stored[0]).To(Equal(hashAPIKey(key)))
	})

	// RD: two keys come out the same (a fixed seed), so revoking one app's key revokes another's, or one app can
	// pass for another.
	It("issues a different key each time", func() {
		a, err := repo.Create(adminUser.ID, "app a", model.APIKeyScopeContext)
		Expect(err).ToNot(HaveOccurred())
		b, err := repo.Create(adminUser.ID, "app b", model.APIKeyScopeContext)
		Expect(err).ToNot(HaveOccurred())
		Expect(a).ToNot(Equal(b))
		Expect(len(a)).To(BeNumerically(">=", 43))
	})

	// RD: a revoked key still authenticates, or revoking one app's key removes another user's key of the same name.
	It("revokes only the user's key of that name", func() {
		key, _ := repo.Create(adminUser.ID, "gym app", model.APIKeyScopeContext)
		other, _ := repo.Create(regularUser.ID, "gym app", model.APIKeyScopeContext)

		Expect(repo.Delete(adminUser.ID, "gym app")).To(Succeed())

		_, err := repo.FindByKey(key)
		Expect(err).To(MatchError(model.ErrNotFound))
		_, err = repo.FindByKey(other)
		Expect(err).ToNot(HaveOccurred())
		Expect(repo.Delete(adminUser.ID, "gym app")).To(MatchError(model.ErrNotFound))
	})
})

var _ = Describe("ContextEventRepository", func() {
	var adminCtx, regularCtx context.Context
	at := time.Date(2026, 11, 27, 7, 0, 0, 0, time.UTC)

	BeforeEach(func() {
		adminCtx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		regularCtx = request.WithUser(log.NewContext(GinkgoT().Context()), regularUser)
		DeferCleanup(func() { _, _ = GetDBXBuilder().Delete("context_event", dbx.NewExp("1=1")).Execute() })
	})

	add := func(ctx context.Context, active bool, t time.Time) error {
		return NewContextEventRepository(ctx, GetDBXBuilder()).Add(&model.ContextEvent{
			Context: "workout", Active: active, At: t, Detail: "Gym A", Source: "gym app",
		})
	}

	// RD: a retried report is stored twice, or refused with an error, so the sender's outbox retries it forever.
	It("keeps a report sent twice once, without an error", func() {
		Expect(add(adminCtx, true, at)).To(Succeed())
		Expect(add(adminCtx, true, at)).To(Succeed())

		events, err := NewContextEventRepository(adminCtx, GetDBXBuilder()).Since(at)
		Expect(err).ToNot(HaveOccurred())
		Expect(events).To(HaveLen(1))
		Expect(events[0].Detail).To(Equal("Gym A"))
		Expect(events[0].Source).To(Equal("gym app"))
	})

	// RD: Since returns every user's events, or ignores its time, or orders them as they arrived, so a backdated end
	// sorts after a later start and the workouts fold wrongly.
	It("lists only the user's events since a time, in the order they happened", func() {
		Expect(add(adminCtx, false, at.Add(time.Hour))).To(Succeed())
		Expect(add(adminCtx, true, at)).To(Succeed())
		Expect(add(adminCtx, true, at.Add(-time.Hour))).To(Succeed())
		Expect(add(regularCtx, true, at.Add(30*time.Minute))).To(Succeed())

		events, err := NewContextEventRepository(adminCtx, GetDBXBuilder()).Since(at)
		Expect(err).ToNot(HaveOccurred())
		Expect(events).To(HaveLen(2))
		Expect(events[0].Active).To(BeTrue())
		Expect(events[1].Active).To(BeFalse())
		Expect(events[0].At.Equal(at)).To(BeTrue())
	})
})
