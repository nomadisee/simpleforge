package command

import "github.com/spf13/cobra"

func Execute() error {
	root := &cobra.Command{
		Use:   "simpleforge",
		Short: "SimpleForge server and administration CLI",
	}

	root.AddCommand(tenantCommand())
	root.AddCommand(publicCommand())
	root.AddCommand(apiKeyCommand())
	root.AddCommand(createCommand())
	root.AddCommand(serveCommand())

	return root.Execute()
}
