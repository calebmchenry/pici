package cli

import (
	"fmt"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/spf13/cobra"
)

func newValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <file|dir> [file|dir...]",
		Short: "Validate a .pici.json file",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			targets, discoveredDirectory, err := resolveAnnotationTargets(args, cmd.ErrOrStderr())
			if err != nil {
				return err
			}

			if discoveredDirectory && len(targets) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "no .pici.json files found")
				return nil
			}

			multipleTargets := len(targets) > 1
			hadValidationErrors := false
			for index, target := range targets {
				if multipleTargets {
					if index > 0 {
						fmt.Fprintln(cmd.OutOrStdout())
					}
					fmt.Fprintf(cmd.OutOrStdout(), "# %s\n", target.DisplayPath)
				}

				result := annotations.Validate(target.Path)
				for _, warning := range result.Warnings {
					fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", withIssuePrefix(target.DisplayPath, multipleTargets, formatValidationIssue(warning)))
				}
				for _, validationErr := range result.Errors {
					fmt.Fprintln(cmd.ErrOrStderr(), withIssuePrefix(target.DisplayPath, multipleTargets, formatValidationIssue(validationErr)))
				}

				if !result.IsValid() {
					hadValidationErrors = true
					continue
				}

				fmt.Fprintln(cmd.OutOrStdout(), "valid")
			}

			if hadValidationErrors {
				return errCommandFailed
			}

			return nil
		},
	}
}

func withIssuePrefix(path string, enabled bool, issue string) string {
	if !enabled {
		return issue
	}
	return fmt.Sprintf("%s: %s", path, issue)
}

func formatValidationIssue(issue annotations.ValidationError) string {
	if issue.Field == "" || issue.Field == "$" {
		return issue.Message
	}

	return fmt.Sprintf("%s: %s", issue.Field, issue.Message)
}
