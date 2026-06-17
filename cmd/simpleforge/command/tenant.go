package command

import (
	"context"
	"errors"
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

	return cmd
}

func tenantStatusCommand() *cobra.Command {
	var tenant string
	var client string

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show tenant migration status",
		RunE: func(cmd *cobra.Command, args []string) error {
			if tenant != "" && client != "" {
				return errors.New("--tenant and --client cannot be used together")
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
					Client: client,
				},
			)
		},
	}

	cmd.Flags().StringVar(&tenant, "tenant", "", "target tenant schema")
	cmd.Flags().StringVar(&client, "client", "", "target client name")

	return cmd
}

func tenantUpCommand() *cobra.Command {
	var all bool
	var version string
	var tenant string
	var client string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "up",
		Short: "Run tenant migrations forward",
		RunE: func(cmd *cobra.Command, args []string) error {
			if tenant != "" && client != "" {
				return errors.New("--tenant and --client cannot be used together")
			}
			if all && version != "" {
				return errors.New("--all and --version cannot be used together")
			}

			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			return runr.RunUp(
				context.Background(),
				runner.UpRequest{
					Scope:   runner.ScopeTenant,
					All:     all,
					Version: version,
					Tenant:  tenant,
					Client:  client,
					DryRun:  dryRun,
				},
			)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "run all pending migrations")
	cmd.Flags().StringVar(&version, "version", "", "run through version")
	cmd.Flags().StringVar(&tenant, "tenant", "", "target tenant schema")
	cmd.Flags().StringVar(&client, "client", "", "target client name")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print plan without executing")

	return cmd
}

func tenantDownCommand() *cobra.Command {
	var all bool
	var version string
	var tenant string
	var client string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "down",
		Short: "Run tenant migrations backward",
		RunE: func(cmd *cobra.Command, args []string) error {
			if all {
				return errors.New("down --all is not supported")
			}
			if tenant != "" && client != "" {
				return errors.New("--tenant and --client cannot be used together")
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
					Tenant:  tenant,
					Client:  client,
					DryRun:  dryRun,
				},
			)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "not supported")
	cmd.Flags().StringVar(&version, "version", "", "rollback through version")
	cmd.Flags().StringVar(&tenant, "tenant", "", "target tenant schema")
	cmd.Flags().StringVar(&client, "client", "", "target client name")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print plan without executing")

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
