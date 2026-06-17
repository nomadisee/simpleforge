package command

import (
	"simpleforge/internal/server"

	"github.com/spf13/cobra"
)

func serveCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the Simpleforge server",
		RunE: func(cmd *cobra.Command, args []string) error {
			return server.Run()
		},
	}
}
