package cli

import (
	"fmt"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/spf13/cobra"
)

func newValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <file>",
		Short: "Validate a .pici.json file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result := annotations.Validate(args[0])

			for _, warning := range result.Warnings {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", formatValidationIssue(warning))
			}
			for _, validationErr := range result.Errors {
				fmt.Fprintln(cmd.ErrOrStderr(), formatValidationIssue(validationErr))
			}

			if !result.IsValid() {
				return errCommandFailed
			}

			fmt.Fprintln(cmd.OutOrStdout(), "valid")
			return nil
		},
	}
}

func formatValidationIssue(issue annotations.ValidationError) string {
	if issue.Field == "" || issue.Field == "$" {
		return issue.Message
	}

	return fmt.Sprintf("%s: %s", issue.Field, issue.Message)
}
