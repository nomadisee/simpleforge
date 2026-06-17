package command

import (
	"context"
	"errors"
	"fmt"
	"simpleforge/cmd/simpleforge/runner"
	"simpleforge/cmd/simpleforge/store"
	"simpleforge/config"
	"simpleforge/migrations"

	"github.com/spf13/cobra"
)

func tenantCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tenant",
		Short: "Run tenant schema migrations",
	}

	cmd.AddCommand(tenantStatusCommand())
	cmd.AddCommand(tenantUpCommand())
	cmd.AddCommand(tenantDownCommand())
	cmd.AddCommand(tenantCreateCommand())
	cmd.AddCommand(tenantDeleteCommand())

	return cmd
}

func tenantStatusCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [TENANT]",
		Short: "Show tenant migration status",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tenant := ""
			if len(args) == 1 {
				tenant = args[0]
			}

			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			return runr.RunStatus(
				context.Background(),
				runner.StatusRequest{
					Scope:  runner.ScopeTenant,
					Tenant: tenant,
				},
			)
		},
	}

	return cmd
}

func tenantUpCommand() *cobra.Command {
	var all bool
	var allTenants bool
	var version string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "up [TENANT]",
		Short: "Run tenant migrations forward",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && version != "" {
				return errors.New("--all and --version cannot be used together")
			}

			if allTenants && len(args) == 1 {
				return errors.New("cannot specify tenant with --all-tenants")
			}

			if !allTenants && len(args) != 1 {
				return errors.New("tenant is required unless --all-tenants is set")
			}

			tenant := ""
			if len(args) == 1 {
				tenant = args[0]
			}

			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			return runr.RunUp(
				context.Background(),
				runner.UpRequest{
					Scope:      runner.ScopeTenant,
					All:        all,
					AllTenants: allTenants,
					Version:    version,
					Tenant:     tenant,
					DryRun:     dryRun,
				},
			)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "run all pending migrations")
	cmd.Flags().BoolVar(&allTenants, "all-tenants", false, "run migrations for every tenant")
	cmd.Flags().StringVar(&version, "version", "", "run through version")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print plan without executing")

	return cmd
}

func tenantDownCommand() *cobra.Command {
	var allTenants bool
	var version string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "down TENANT",
		Short: "Run tenant migrations backward",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if allTenants {
				return errors.New("down --all-tenants is not supported")
			}

			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			return runr.RunDown(
				context.Background(),
				runner.DownRequest{
					Scope:   runner.ScopeTenant,
					Version: version,
					Tenant:  args[0],
					DryRun:  dryRun,
				},
			)
		},
	}

	cmd.Flags().BoolVar(&allTenants, "all-tenants", false, "not supported")
	cmd.Flags().StringVar(&version, "version", "", "rollback through version")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print plan without executing")

	return cmd
}

func tenantCreateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create TENANT",
		Short: "Create a tenant schema",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tenant := args[0]

			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			if err := runr.CreateTenant(context.Background(), tenant); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Created tenant: %s\n", tenant)
			return nil
		},
	}

	return cmd
}

func tenantDeleteCommand() *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete TENANT",
		Short: "Delete a tenant schema",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !confirm {
				return errors.New("--confirm is required to delete a tenant")
			}

			tenant := args[0]

			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			if err := runr.DeleteTenant(context.Background(), tenant); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Deleted tenant: %s\n", tenant)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "confirm deleting the tenant schema and tenant record")

	return cmd
}

func newRunner() (runner.Runner, func(), error) {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		return runner.Runner{}, func() {}, err
	}

	str, err := store.New(cfg)
	if err != nil {
		return runner.Runner{}, func() {}, err
	}

	cleanup := func() {
		_ = str.Close()
	}

	return runner.New(migrations.Files, str), cleanup, nil
}
