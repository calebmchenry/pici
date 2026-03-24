package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/spf13/cobra"
)

func newCatCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "cat <file|dir> [file|dir...]",
		Short: "Print annotations in plain text",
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
			hadErrors := false

			for index, target := range targets {
				if multipleTargets {
					if index > 0 {
						fmt.Fprintln(cmd.OutOrStdout())
					}
					fmt.Fprintf(cmd.OutOrStdout(), "# %s\n", target.DisplayPath)
				}

				file, err := annotations.LoadStrict(target.Path)
				if err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), withIssuePrefix(target.DisplayPath, multipleTargets, err.Error()))
					hadErrors = true
					continue
				}

				writeCatOutput(cmd.OutOrStdout(), file)
			}

			if hadErrors {
				return errCommandFailed
			}

			return nil
		},
	}
}

func writeCatOutput(output io.Writer, file *annotations.File) {
	fmt.Fprintf(output, "Image: %s\n", file.Image)
	fmt.Fprintf(output, "Dimensions: %dx%d\n", file.Width, file.Height)
	if len(file.Annotations) == 0 {
		return
	}

	fmt.Fprintln(output)
	for _, annotation := range file.Annotations {
		comment := strings.ReplaceAll(annotation.Comment, "\n", `\n`)
		if comment == "" {
			fmt.Fprintf(output, "[%s] (%d, %d)\n", annotation.ID, annotation.X, annotation.Y)
			continue
		}

		fmt.Fprintf(output, "[%s] (%d, %d) %s\n", annotation.ID, annotation.X, annotation.Y, comment)
	}
}
