package command

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"simpleforge/cmd/simpleforge/store"
	"simpleforge/config"

	"github.com/spf13/cobra"
)

type generatedApiKey struct {
	Raw    string
	Prefix string
	Hash   string
}

func apiKeyCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api-key [TENANT]",
		Short: "Inspect, create, and rotate tenant API keys",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tenant := ""
			if len(args) == 1 {
				tenant = args[0]
			}

			str, cleanup, err := newStore()
			if err != nil {
				return err
			}
			defer cleanup()

			return withinLockedTx(context.Background(), str, func(ctx context.Context, tx *sql.Tx) error {
				statuses, err := str.ApiKeyStatuses(ctx, tx, tenant)
				if err != nil {
					return err
				}
				if len(statuses) == 0 {
					if tenant == "" {
						return errors.New("no tenants found")
					}
					return fmt.Errorf("tenant not found: %s", tenant)
				}

				printApiKeyStatuses(statuses)
				return nil
			})
		},
	}

	cmd.AddCommand(apiKeyCreateCommand())
	cmd.AddCommand(apiKeyRotateCommand())
	cmd.AddCommand(apiKeyDisableCommand())

	return cmd
}

func apiKeyCreateCommand() *cobra.Command {
	var allTenants bool
	var confirm bool

	cmd := &cobra.Command{
		Use:   "create [TENANT]",
		Short: "Create tenant API keys",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateApiKeyBulkArgs(args, allTenants, confirm); err != nil {
				return err
			}

			str, cleanup, err := newStore()
			if err != nil {
				return err
			}
			defer cleanup()

			return withinLockedTx(context.Background(), str, func(ctx context.Context, tx *sql.Tx) error {
				if allTenants {
					return createApiKeysForAllTenants(ctx, tx, str)
				}

				return createApiKeyForTenant(ctx, tx, str, args[0])
			})
		},
	}

	cmd.Flags().BoolVar(&allTenants, "all-tenants", false, "create missing API keys for every tenant")
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm an all-tenant API key operation")

	return cmd
}

func apiKeyRotateCommand() *cobra.Command {
	var allTenants bool
	var confirm bool

	cmd := &cobra.Command{
		Use:   "rotate [TENANT]",
		Short: "Rotate tenant API keys",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateApiKeyBulkArgs(args, allTenants, confirm); err != nil {
				return err
			}

			str, cleanup, err := newStore()
			if err != nil {
				return err
			}
			defer cleanup()

			return withinLockedTx(context.Background(), str, func(ctx context.Context, tx *sql.Tx) error {
				if allTenants {
					return rotateApiKeysForAllTenants(ctx, tx, str)
				}

				return rotateApiKeyForTenant(ctx, tx, str, args[0])
			})
		},
	}

	cmd.Flags().BoolVar(&allTenants, "all-tenants", false, "rotate API keys for every tenant with an active key")
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm an all-tenant API key operation")

	return cmd
}

func apiKeyDisableCommand() *cobra.Command {
	var allTenants bool
	var confirm bool

	cmd := &cobra.Command{
		Use:   "disable [TENANT]",
		Short: "Disable tenant API keys",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateApiKeyBulkArgs(args, allTenants, confirm); err != nil {
				return err
			}

			str, cleanup, err := newStore()
			if err != nil {
				return err
			}
			defer cleanup()

			return withinLockedTx(context.Background(), str, func(ctx context.Context, tx *sql.Tx) error {
				if allTenants {
					return disableApiKeysForAllTenants(ctx, tx, str)
				}

				return disableApiKeyForTenant(ctx, tx, str, args[0])
			})
		},
	}

	cmd.Flags().BoolVar(&allTenants, "all-tenants", false, "disable API keys for every tenant with an active key")
	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm an all-tenant API key operation")

	return cmd
}

func validateApiKeyBulkArgs(args []string, allTenants bool, confirm bool) error {
	if allTenants && len(args) == 1 {
		return errors.New("cannot specify tenant with --all-tenants")
	}
	if !allTenants && len(args) != 1 {
		return errors.New("tenant is required unless --all-tenants is set")
	}
	if allTenants && !confirm {
		return errors.New("--confirm is required with --all-tenants")
	}
	if !allTenants && confirm {
		return errors.New("--confirm is only valid with --all-tenants")
	}
	return nil
}

func createApiKeyForTenant(
	ctx context.Context,
	tx *sql.Tx,
	str *store.Store,
	tenant string,
) error {
	statuses, err := str.ApiKeyStatuses(ctx, tx, tenant)
	if err != nil {
		return err
	}
	if len(statuses) == 0 {
		return fmt.Errorf("tenant not found: %s", tenant)
	}
	if statuses[0].HasActive {
		return fmt.Errorf("api key already exists for tenant: %s", tenant)
	}

	key, err := generateApiKey()
	if err != nil {
		return err
	}

	if err := str.CreateApiKey(ctx, tx, statuses[0].TenantId, key.Prefix, key.Hash); err != nil {
		return err
	}

	fmt.Println("Created API key:")
	fmt.Printf("  %s: %s\n", tenant, key.Raw)
	fmt.Println()
	fmt.Println("WARNING: This key will not be shown again.")

	return nil
}

func rotateApiKeyForTenant(
	ctx context.Context,
	tx *sql.Tx,
	str *store.Store,
	tenant string,
) error {
	statuses, err := str.ApiKeyStatuses(ctx, tx, tenant)
	if err != nil {
		return err
	}
	if len(statuses) == 0 {
		return fmt.Errorf("tenant not found: %s", tenant)
	}
	if !statuses[0].HasActive {
		return fmt.Errorf("api key does not exist for tenant: %s", tenant)
	}

	key, err := generateApiKey()
	if err != nil {
		return err
	}

	if err := str.RotateApiKey(ctx, tx, statuses[0].TenantId, key.Prefix, key.Hash); err != nil {
		return err
	}

	fmt.Println("Rotated API key:")
	fmt.Printf("  %s: %s\n", tenant, key.Raw)
	fmt.Println()
	fmt.Println("WARNING: This key will not be shown again.")

	return nil
}

func disableApiKeyForTenant(
	ctx context.Context,
	tx *sql.Tx,
	str *store.Store,
	tenant string,
) error {
	statuses, err := str.ApiKeyStatuses(ctx, tx, tenant)
	if err != nil {
		return err
	}
	if len(statuses) == 0 {
		return fmt.Errorf("tenant not found: %s", tenant)
	}
	if !statuses[0].HasActive {
		return fmt.Errorf("api key does not exist for tenant: %s", tenant)
	}

	if err := str.DisableApiKey(ctx, tx, statuses[0].TenantId); err != nil {
		return err
	}

	fmt.Printf("Disabled API key for tenant: %s\n", tenant)
	return nil
}

func createApiKeysForAllTenants(
	ctx context.Context,
	tx *sql.Tx,
	str *store.Store,
) error {
	statuses, err := str.ApiKeyStatuses(ctx, tx, "")
	if err != nil {
		return err
	}
	if len(statuses) == 0 {
		return errors.New("no tenants found")
	}

	created := make([]string, 0)
	skipped := make([]string, 0)

	for _, status := range statuses {
		if status.HasActive {
			skipped = append(skipped, fmt.Sprintf("%s: already has active API key", status.Tenant))
			continue
		}

		key, err := generateApiKey()
		if err != nil {
			return err
		}

		if err := str.CreateApiKey(ctx, tx, status.TenantId, key.Prefix, key.Hash); err != nil {
			return err
		}

		created = append(created, fmt.Sprintf("%s: %s", status.Tenant, key.Raw))
	}

	printApiKeyBulkResult("Created", created, "Skipped", skipped)
	return nil
}

func rotateApiKeysForAllTenants(
	ctx context.Context,
	tx *sql.Tx,
	str *store.Store,
) error {
	statuses, err := str.ApiKeyStatuses(ctx, tx, "")
	if err != nil {
		return err
	}
	if len(statuses) == 0 {
		return errors.New("no tenants found")
	}

	rotated := make([]string, 0)
	skipped := make([]string, 0)

	for _, status := range statuses {
		if !status.HasActive {
			skipped = append(skipped, fmt.Sprintf("%s: no active API key", status.Tenant))
			continue
		}

		key, err := generateApiKey()
		if err != nil {
			return err
		}

		if err := str.RotateApiKey(ctx, tx, status.TenantId, key.Prefix, key.Hash); err != nil {
			return err
		}

		rotated = append(rotated, fmt.Sprintf("%s: %s", status.Tenant, key.Raw))
	}

	printApiKeyBulkResult("Rotated", rotated, "Skipped", skipped)
	return nil
}

func disableApiKeysForAllTenants(
	ctx context.Context,
	tx *sql.Tx,
	str *store.Store,
) error {
	statuses, err := str.ApiKeyStatuses(ctx, tx, "")
	if err != nil {
		return err
	}
	if len(statuses) == 0 {
		return errors.New("no tenants found")
	}

	disabled := make([]string, 0)
	skipped := make([]string, 0)

	for _, status := range statuses {
		if !status.HasActive {
			skipped = append(skipped, fmt.Sprintf("%s: no active API key", status.Tenant))
			continue
		}

		if err := str.DisableApiKey(ctx, tx, status.TenantId); err != nil {
			return err
		}

		disabled = append(disabled, status.Tenant)
	}

	printApiKeyBulkResult("Disabled", disabled, "Skipped", skipped)
	return nil
}

func printApiKeyStatuses(statuses []store.ApiKeyStatus) {
	for _, status := range statuses {
		fmt.Println(status.Tenant)
		if !status.HasActive {
			fmt.Println("  status: missing")
			continue
		}

		fmt.Println("  status: active")
		fmt.Printf("  key prefix: %s\n", status.KeyPrefix)
		if status.CreatedAt != nil {
			fmt.Printf("  created at: %s\n", status.CreatedAt.Format("2006-01-02 15:04:05 MST"))
		}
	}
}

func printApiKeyBulkResult(
	createdTitle string,
	created []string,
	skippedTitle string,
	skipped []string,
) {
	fmt.Println(createdTitle + ":")
	if len(created) == 0 {
		fmt.Println("  <none>")
	} else {
		for _, line := range created {
			fmt.Printf("  %s\n", line)
		}
	}

	fmt.Println()
	fmt.Println(skippedTitle + ":")
	if len(skipped) == 0 {
		fmt.Println("  <none>")
	} else {
		for _, line := range skipped {
			fmt.Printf("  %s\n", line)
		}
	}

	fmt.Println()
	fmt.Println("WARNING: Created and rotated keys will not be shown again.")
}

func generateApiKey() (generatedApiKey, error) {
	publicIDBytes := make([]byte, 8)
	if _, err := rand.Read(publicIDBytes); err != nil {
		return generatedApiKey{}, err
	}

	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return generatedApiKey{}, err
	}

	publicID := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(publicIDBytes)
	secret := base64.RawURLEncoding.EncodeToString(secretBytes)
	prefix := fmt.Sprintf("sf_live_%s", publicID)
	raw := fmt.Sprintf("%s_%s", prefix, secret)
	sum := sha256.Sum256([]byte(raw))

	return generatedApiKey{
		Raw:    raw,
		Prefix: prefix,
		Hash:   hex.EncodeToString(sum[:]),
	}, nil
}

func newStore() (*store.Store, func(), error) {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		return nil, func() {}, err
	}

	str, err := store.New(cfg)
	if err != nil {
		return nil, func() {}, err
	}

	cleanup := func() {
		_ = str.Close()
	}

	return str, cleanup, nil
}

func withinLockedTx(
	ctx context.Context,
	str *store.Store,
	fn func(context.Context, *sql.Tx) error,
) error {
	tx, err := str.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := str.AdvisoryLock(ctx, tx); err != nil {
		return err
	}

	if err := fn(ctx, tx); err != nil {
		return err
	}

	return tx.Commit()
}
