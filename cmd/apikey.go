package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/spf13/cobra"
)

var (
	apiKeyUser  string
	apiKeyName  string
	apiKeyScope string
)

func init() {
	rootCmd.AddCommand(apiKeyRoot)

	apiKeyCreateCommand.Flags().StringVarP(&apiKeyUser, "user", "u", "", "username or id the key acts as")
	apiKeyCreateCommand.Flags().StringVarP(&apiKeyName, "name", "n", "", "a name for the key, such as the app it is for")
	apiKeyCreateCommand.Flags().StringVarP(&apiKeyScope, "scope", "s", model.APIKeyScopeContext,
		"what the key may do (supported: "+model.APIKeyScopeContext+", which only reports context)")
	_ = apiKeyCreateCommand.MarkFlagRequired("user")
	_ = apiKeyCreateCommand.MarkFlagRequired("name")
	apiKeyRoot.AddCommand(apiKeyCreateCommand)

	apiKeyRevokeCommand.Flags().StringVarP(&apiKeyUser, "user", "u", "", "username or id")
	apiKeyRevokeCommand.Flags().StringVarP(&apiKeyName, "name", "n", "", "the key's name")
	_ = apiKeyRevokeCommand.MarkFlagRequired("user")
	_ = apiKeyRevokeCommand.MarkFlagRequired("name")
	apiKeyRoot.AddCommand(apiKeyRevokeCommand)

	apiKeyRoot.AddCommand(apiKeyListCommand)
}

var (
	apiKeyRoot = &cobra.Command{
		Use:   "apikey",
		Short: "Administer API keys",
		Long:  "Create, list or revoke the keys other apps use instead of a user's password (the apiKey parameter)",
	}

	apiKeyCreateCommand = &cobra.Command{
		Use:   "create",
		Short: "Create an API key and print it (it is shown only once)",
		Run: func(cmd *cobra.Command, args []string) {
			runAPIKeyCreate(cmd.Context())
		},
	}

	apiKeyRevokeCommand = &cobra.Command{
		Use:   "revoke",
		Short: "Revoke an API key",
		Run: func(cmd *cobra.Command, args []string) {
			runAPIKeyRevoke(cmd.Context())
		},
	}

	apiKeyListCommand = &cobra.Command{
		Use:   "list",
		Short: "List API keys (without the keys themselves)",
		Run: func(cmd *cobra.Command, args []string) {
			runAPIKeyList(cmd.Context())
		},
	}
)

func runAPIKeyCreate(ctx context.Context) {
	ds, ctx := getAdminContext(ctx)
	key, err := createAPIKey(ctx, ds, apiKeyUser, apiKeyName, apiKeyScope)
	if err != nil {
		log.Fatal(ctx, "Failed to create the API key", "user", apiKeyUser, "name", apiKeyName, err)
	}
	fmt.Println(key)
}

func runAPIKeyRevoke(ctx context.Context) {
	ds, ctx := getAdminContext(ctx)
	if err := revokeAPIKey(ctx, ds, apiKeyUser, apiKeyName); err != nil {
		log.Fatal(ctx, "Failed to revoke the API key", "user", apiKeyUser, "name", apiKeyName, err)
	}
	fmt.Printf("Revoked %s's key %q\n", apiKeyUser, apiKeyName)
}

func runAPIKeyList(ctx context.Context) {
	ds, ctx := getAdminContext(ctx)
	if err := writeAPIKeyList(ctx, os.Stdout, ds); err != nil {
		log.Fatal(ctx, "Failed to list API keys", err)
	}
}

// createAPIKey issues a key for user (a username or id) and returns it.
func createAPIKey(ctx context.Context, ds model.DataStore, user, name, scope string) (string, error) {
	if scope != model.APIKeyScopeContext {
		return "", fmt.Errorf("unsupported scope %q (supported: %s)", scope, model.APIKeyScopeContext)
	}
	u, err := getUser(ctx, user, ds)
	if err != nil {
		return "", err
	}
	return ds.APIKey(ctx).Create(u.ID, name, scope)
}

func revokeAPIKey(ctx context.Context, ds model.DataStore, user, name string) error {
	u, err := getUser(ctx, user, ds)
	if err != nil {
		return err
	}
	return ds.APIKey(ctx).Delete(u.ID, name)
}

// writeAPIKeyList lists the keys by user, name, scope and creation time; the keys themselves cannot be listed.
func writeAPIKeyList(ctx context.Context, out io.Writer, ds model.DataStore) error {
	keys, err := ds.APIKey(ctx).GetAll()
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "user\tname\tscope\tcreated")
	for _, k := range keys {
		name := k.UserID
		if u, err := ds.User(ctx).Get(k.UserID); err == nil {
			name = u.UserName
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, k.Name, k.Scope, k.CreatedAt.Format(time.DateTime))
	}
	return w.Flush()
}
