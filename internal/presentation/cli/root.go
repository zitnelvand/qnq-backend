package cli

import (
	"github.com/spf13/cobra"
	"github.com/zitnelvand/qnq-backend/internal/buildinfo"
)

func BuildRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "qnq-server",
		SilenceErrors: true,
		SilenceUsage:  true,
		Version:       buildinfo.Version,
	}
	root.AddCommand(
		buildVersionCommand(),
		buildRunCommand(),
	)

	return root
}
