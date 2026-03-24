package cli

import (
	"fmt"

	"github.com/calebmchenry/pici/internal/server"
	"github.com/spf13/cobra"
)

var startServer = server.Start

func newAnnotateCommand() *cobra.Command {
	var port int
	var outDir string

	cmd := &cobra.Command{
		Use:   "annotate [file|dir]",
		Short: "Open the local annotation web app",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}

			// Target path and outDir are accepted and parsed in this sprint,
			// while annotation file logic is implemented in later sprints.
			_ = outDir

			fmt.Fprintf(cmd.OutOrStdout(), "Serving annotate UI for %s at http://localhost:%d\n", target, port)

			if err := startServer(port); err != nil {
				return fmt.Errorf("failed to start annotate server on localhost:%d: %w", port, err)
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&port, "port", 8080, "Port for the local HTTP server")
	cmd.Flags().StringVar(&outDir, "out", "", "Directory where .pici.json files are saved")

	return cmd
}
