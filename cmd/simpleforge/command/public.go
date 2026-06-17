package command

import (
	"context"
	"errors"
	"simpleforge/cmd/simpleforge/runner"

	"github.com/spf13/cobra"
)

func publicCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "public",
		Short: "Run public schema migrations",
	}

	cmd.AddCommand(publicStatusCommand())
	cmd.AddCommand(publicUpCommand())
	cmd.AddCommand(publicDownCommand())

	return cmd
}

func publicStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show public migration status",
		RunE: func(cmd *cobra.Command, args []string) error {
			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			return runr.RunStatus(
				context.Background(),
				runner.StatusRequest{
					Scope: runner.ScopePublic,
				},
			)
		},
	}
}

func publicUpCommand() *cobra.Command {
	var all bool
	var version string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "up",
		Short: "Run public migrations forward",
		RunE: func(cmd *cobra.Command, args []string) error {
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
					Scope:   runner.ScopePublic,
					All:     all,
					Version: version,
					DryRun:  dryRun,
				},
			)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "run all pending migrations")
	cmd.Flags().StringVar(&version, "version", "", "run through version")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print plan without executing")

	return cmd
}

func publicDownCommand() *cobra.Command {
	var all bool
	var version string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "down",
		Short: "Run public migrations backward",
		RunE: func(cmd *cobra.Command, args []string) error {
			if all {
				return errors.New("down --all is not supported")
			}

			runr, cleanup, err := newRunner()
			if err != nil {
				return err
			}
			defer cleanup()

			return runr.RunDown(
				context.Background(),
				runner.DownRequest{
					Scope:   runner.ScopePublic,
					Version: version,
					DryRun:  dryRun,
				},
			)
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "not supported")
	cmd.Flags().StringVar(&version, "version", "", "rollback through version")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print plan without executing")

	return cmd
}
