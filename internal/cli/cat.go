package cli

import (
	"fmt"
	"strings"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/spf13/cobra"
)

func newCatCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "cat <file>",
		Short: "Print annotations in plain text",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := annotations.LoadStrict(args[0])
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), err)
				return errCommandFailed
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Image: %s\n", file.Image)
			fmt.Fprintf(cmd.OutOrStdout(), "Dimensions: %dx%d\n", file.Width, file.Height)
			if len(file.Annotations) == 0 {
				return nil
			}

			fmt.Fprintln(cmd.OutOrStdout())
			for _, annotation := range file.Annotations {
				comment := strings.ReplaceAll(annotation.Comment, "\n", `\n`)
				if comment == "" {
					fmt.Fprintf(cmd.OutOrStdout(), "[%s] (%d, %d)\n", annotation.ID, annotation.X, annotation.Y)
					continue
				}

				fmt.Fprintf(cmd.OutOrStdout(), "[%s] (%d, %d) %s\n", annotation.ID, annotation.X, annotation.Y, comment)
			}

			return nil
		},
	}
}
