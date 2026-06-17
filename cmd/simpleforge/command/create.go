package command

import (
	"errors"
	"os"
	"path/filepath"
	"simpleforge/cmd/simpleforge/create"

	"github.com/spf13/cobra"
)

func createCommand() *cobra.Command {
	var scope string
	var noDown bool

	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create migration files",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var dir string

			repoRoot, err := os.Getwd()
			if err != nil {
				return err
			}

			switch scope {
			case "public":
				dir = filepath.Join(repoRoot, "migrations", "public")
			case "tenant":
				dir = filepath.Join(repoRoot, "migrations", "tenant")
			default:
				return errors.New("scope must be public or tenant")
			}

			return create.Migration(dir, args[0], noDown)
		},
	}

	cmd.Flags().StringVar(&scope, "scope", "tenant", "migration scope")
	cmd.Flags().BoolVar(&noDown, "no-down", false, "do not create down migration")

	return cmd
}
