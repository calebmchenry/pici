package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/calebmchenry/pici/internal/server"
	"github.com/spf13/cobra"
)

var startServer = server.Start

func newAnnotateCommand() *cobra.Command {
	var port int
	var outDir string

	cmd := &cobra.Command{
		Use:   "annotate [file|dir]",
		Short: "Open the local annotation web app",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}

			resolvedOutDir, err := resolveOutputDirectory(outDir)
			if err != nil {
				return err
			}

			options, err := resolveSessionOptions(target, resolvedOutDir)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Serving annotate UI for %s at http://localhost:%d\n", options.Target, port)

			if err := startServer(port, options); err != nil {
				return fmt.Errorf("failed to start annotate server on localhost:%d: %w", port, err)
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&port, "port", 8080, "Port for the local HTTP server")
	cmd.Flags().StringVar(&outDir, "out", "", "Directory where .pici.json files are saved")

	return cmd
}

func resolveSessionOptions(target string, outDir string) (server.SessionOptions, error) {
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return server.SessionOptions{}, fmt.Errorf("resolve target path: %w", err)
	}

	info, err := os.Stat(absTarget)
	if errors.Is(err, os.ErrNotExist) {
		return server.SessionOptions{}, fmt.Errorf("target does not exist: %s", absTarget)
	}
	if err != nil {
		return server.SessionOptions{}, fmt.Errorf("inspect target: %w", err)
	}

	if info.IsDir() {
		return resolveDirectoryOptions(absTarget, outDir)
	}

	return resolveFileOptions(absTarget, outDir)
}

func resolveFileOptions(target string, outDir string) (server.SessionOptions, error) {
	if !annotations.IsSupportedImageExtension(target) {
		return server.SessionOptions{}, fmt.Errorf(
			"unsupported image type for %s (supported: .png, .jpg, .jpeg, .gif, .webp)",
			target,
		)
	}
	if _, _, err := annotations.ImageDimensions(target); err != nil {
		return server.SessionOptions{}, fmt.Errorf("failed to read image %s: %w", target, err)
	}

	return server.SessionOptions{
		Mode:    "file",
		RootDir: filepath.Dir(target),
		Target:  target,
		OutDir:  outDir,
	}, nil
}

func resolveDirectoryOptions(rootDir string, outDir string) (server.SessionOptions, error) {
	images, err := discoverDirectoryImages(rootDir)
	if err != nil {
		return server.SessionOptions{}, err
	}
	if len(images) == 0 {
		return server.SessionOptions{}, fmt.Errorf(
			"no supported images found in directory %s (supported: .png, .jpg, .jpeg, .gif, .webp)",
			rootDir,
		)
	}

	target := filepath.Join(rootDir, filepath.FromSlash(images[0]))
	return server.SessionOptions{
		Mode:    "directory",
		RootDir: rootDir,
		Target:  target,
		Images:  images,
		OutDir:  outDir,
	}, nil
}

func discoverDirectoryImages(rootDir string) ([]string, error) {
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, fmt.Errorf("read target directory: %w", err)
	}

	images := make([]string, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(rootDir, entry.Name())
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("inspect directory entry %s: %w", path, err)
		}
		if info.IsDir() {
			continue
		}
		if !annotations.IsSupportedImageExtension(entry.Name()) {
			continue
		}

		images = append(images, filepath.ToSlash(entry.Name()))
	}

	sort.Strings(images)
	return images, nil
}

func resolveOutputDirectory(outDir string) (string, error) {
	if outDir == "" {
		return "", nil
	}

	absOutDir, err := filepath.Abs(outDir)
	if err != nil {
		return "", fmt.Errorf("resolve out directory: %w", err)
	}

	info, err := os.Stat(absOutDir)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("out directory does not exist: %s", absOutDir)
	}
	if err != nil {
		return "", fmt.Errorf("inspect out directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("out path must be a directory: %s", absOutDir)
	}

	return absOutDir, nil
}
