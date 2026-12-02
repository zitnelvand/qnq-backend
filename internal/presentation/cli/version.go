package cli

import (
	"github.com/spf13/cobra"
	"github.com/zitnelvand/qnq-backend/internal/buildinfo"
)

func buildVersionCommand() *cobra.Command {
	version := &cobra.Command{
		Use:   "version",
		Short: "Print the version number of qnq-server",

		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("qnq-server version %s\n", buildinfo.Version)
		},
	}

	return version
}
