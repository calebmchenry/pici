package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/calebmchenry/pici/internal/version"
	"github.com/spf13/cobra"
)

var errNotImplemented = errors.New("not yet implemented")
var errCommandFailed = errors.New("command failed")

func Execute() {
	if err := NewRootCommand().Execute(); err != nil {
		if errors.Is(err, errNotImplemented) || errors.Is(err, errCommandFailed) {
			os.Exit(1)
		}

		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func NewRootCommand() *cobra.Command {
	var showVersion bool

	cmd := &cobra.Command{
		Use:           "pici",
		Short:         "Annotate images for AI agent consumption",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if showVersion {
				fmt.Fprintln(cmd.OutOrStdout(), version.String())
				return nil
			}

			return cmd.Help()
		},
	}

	cmd.Flags().BoolVar(&showVersion, "version", false, "Print version information")
	cmd.CompletionOptions.DisableDefaultCmd = true

	cmd.AddCommand(
		newAnnotateCommand(),
		newValidateCommand(),
		newCatCommand(),
		newUpgradeCommand(),
	)

	return cmd
}

func printNotImplemented(cmd *cobra.Command) error {
	fmt.Fprintln(cmd.ErrOrStderr(), "not yet implemented")
	return errNotImplemented
}
