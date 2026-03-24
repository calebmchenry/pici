package cli

import "github.com/spf13/cobra"

func newCatCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "cat <file>",
		Short: "Print annotations in plain text",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printNotImplemented(cmd)
		},
	}
}
