package cli

import "github.com/spf13/cobra"

func newValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <file>",
		Short: "Validate a .pici.json file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printNotImplemented(cmd)
		},
	}
}
