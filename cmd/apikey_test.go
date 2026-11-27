package cmd

import (
	"context"
	"strings"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("API key commands", func() {
	var ds *tests.MockDataStore
	ctx := context.Background()

	BeforeEach(func() {
		ds = &tests.MockDataStore{}
		Expect(ds.User(ctx).Put(&model.User{ID: "u1", UserName: "listener", NewPassword: "pw"})).To(Succeed())
	})

	// RD: a mistyped scope is accepted, so the key is issued but every call with it is refused, or a future scope
	// is granted by accident.
	It("refuses a scope it does not know", func() {
		_, err := createAPIKey(ctx, ds, "listener", "gym app", "everything")
		Expect(err).To(MatchError(ContainSubstring("unsupported scope")))
		keys, _ := ds.APIKey(ctx).GetAll()
		Expect(keys).To(BeEmpty())
	})

	// RD: the key is issued to the wrong user (the admin running the command), so the app's reports land on
	// another timeline.
	It("issues the key to the named user, and revokes it by user and name", func() {
		key, err := createAPIKey(ctx, ds, "listener", "gym app", model.APIKeyScopeContext)
		Expect(err).ToNot(HaveOccurred())
		k, err := ds.APIKey(ctx).FindByKey(key)
		Expect(err).ToNot(HaveOccurred())
		Expect(k.UserID).To(Equal("u1"))

		Expect(revokeAPIKey(ctx, ds, "listener", "gym app")).To(Succeed())
		_, err = ds.APIKey(ctx).FindByKey(key)
		Expect(err).To(MatchError(model.ErrNotFound))
		Expect(revokeAPIKey(ctx, ds, "nobody", "gym app")).ToNot(Succeed())
	})

	// RD: the list shows user ids instead of usernames, so which key to revoke for which app cannot be told.
	It("lists keys by username and name", func() {
		_, err := createAPIKey(ctx, ds, "listener", "gym app", model.APIKeyScopeContext)
		Expect(err).ToNot(HaveOccurred())

		var out strings.Builder
		Expect(writeAPIKeyList(ctx, &out, ds)).To(Succeed())

		Expect(out.String()).To(ContainSubstring("listener"))
		Expect(out.String()).To(ContainSubstring("gym app"))
	})
})

var _ = Describe("API key command flags", func() {
	// RD: a flag's shorthand clashes with one of the root command's, which cobra reports only by panicking when
	// the command runs, so issuing a key crashes on the server.
	It("parse together with the root command's flags", func() {
		for _, sub := range []string{"create", "revoke", "list"} {
			c, _, err := rootCmd.Find([]string{"apikey", sub})
			Expect(err).ToNot(HaveOccurred())
			Expect(func() { _ = c.ParseFlags([]string{"--user", "listener", "--name", "gym app"}) }).ToNot(Panic())
		}
	})
})
