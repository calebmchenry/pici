package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/spf13/cobra"
)

func newCatCommand() *cobra.Command {
	var outputFormat string

	cmd := &cobra.Command{
		Use:   "cat <file|dir> [file|dir...]",
		Short: "Print annotations",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch outputFormat {
			case "text", "markdown":
			default:
				return fmt.Errorf("unsupported format %q (supported: text, markdown)", outputFormat)
			}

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
				if index > 0 {
					fmt.Fprintln(cmd.OutOrStdout())
				}

				if outputFormat == "text" && multipleTargets {
					fmt.Fprintf(cmd.OutOrStdout(), "# %s\n", target.DisplayPath)
				}

				file, err := annotations.LoadStrict(target.Path)
				if err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), withIssuePrefix(target.DisplayPath, multipleTargets, err.Error()))
					hadErrors = true
					continue
				}

				if outputFormat == "markdown" {
					writeCatMarkdownOutput(cmd.OutOrStdout(), target.DisplayPath, file)
					continue
				}

				writeCatTextOutput(cmd.OutOrStdout(), file)
			}

			if hadErrors {
				return errCommandFailed
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&outputFormat, "format", "text", "Output format: text or markdown")
	return cmd
}

func writeCatTextOutput(output io.Writer, file *annotations.File) {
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

func writeCatMarkdownOutput(output io.Writer, displayPath string, file *annotations.File) {
	fmt.Fprintf(output, "# Annotations: %s\n\n", displayPath)
	fmt.Fprintln(output, "| # | ID | X | Y | Comment |")
	fmt.Fprintln(output, "|---|---|---|---|---|")

	for index, annotation := range file.Annotations {
		comment := escapeMarkdownTableCell(annotation.Comment)
		fmt.Fprintf(
			output,
			"| %d | %s | %d | %d | %s |\n",
			index+1,
			annotation.ID,
			annotation.X,
			annotation.Y,
			comment,
		)
	}
}

func escapeMarkdownTableCell(value string) string {
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "|", "\\|")
	escaped = strings.ReplaceAll(escaped, "\n", "<br>")
	return escaped
}
