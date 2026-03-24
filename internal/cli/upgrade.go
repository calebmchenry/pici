package cli

import (
	"fmt"
	"net/http"

	"github.com/calebmchenry/pici/internal/upgrade"
	"github.com/calebmchenry/pici/internal/version"
	"github.com/spf13/cobra"
)

var runUpgrade = func(cmd *cobra.Command) error {
	message, err := upgrade.Run(cmd.Context(), http.DefaultClient, version.Version)
	if err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), err)
		return errCommandFailed
	}

	fmt.Fprintln(cmd.OutOrStdout(), message)
	return nil
}

func newUpgradeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "upgrade",
		Short: "Upgrade pici to the latest version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUpgrade(cmd)
		},
	}
}
