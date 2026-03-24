package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/calebmchenry/pici/internal/server"
	"github.com/spf13/cobra"
)

var startServer = server.Start

func newAnnotateCommand() *cobra.Command {
	var port int
	var outDir string

	cmd := &cobra.Command{
		Use:   "annotate <image>",
		Short: "Open the local annotation web app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveTargetImage(args[0])
			if err != nil {
				return err
			}

			// Target path and outDir are accepted and parsed in this sprint,
			// while annotation file logic is implemented in later sprints.
			_ = outDir

			fmt.Fprintf(cmd.OutOrStdout(), "Serving annotate UI for %s at http://localhost:%d\n", target, port)

			if err := startServer(port, target); err != nil {
				return fmt.Errorf("failed to start annotate server on localhost:%d: %w", port, err)
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&port, "port", 8080, "Port for the local HTTP server")
	cmd.Flags().StringVar(&outDir, "out", "", "Directory where .pici.json files are saved")

	return cmd
}

func resolveTargetImage(target string) (string, error) {
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", fmt.Errorf("resolve target path: %w", err)
	}

	info, err := os.Stat(absTarget)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("target image does not exist: %s", absTarget)
	}
	if err != nil {
		return "", fmt.Errorf("inspect target image: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("target must be an image file, got directory: %s", absTarget)
	}
	if !isSupportedImageExtension(absTarget) {
		return "", fmt.Errorf("unsupported image type for %s (supported: .png, .jpg, .jpeg, .gif, .webp)", absTarget)
	}
	if _, _, err := annotations.ImageDimensions(absTarget); err != nil {
		return "", fmt.Errorf("failed to read image %s: %w", absTarget, err)
	}

	return absTarget, nil
}

func isSupportedImageExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return true
	default:
		return false
	}
}
