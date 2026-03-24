package cli

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/calebmchenry/pici/internal/server"
	"github.com/spf13/cobra"
)

var startServer = server.Start
var createListener = net.Listen

const supportedImageExtensions = ".png, .jpg, .jpeg, .gif, .webp"

func newAnnotateCommand() *cobra.Command {
	var port int
	var outDir string
	var noOpen bool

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

			listener, err := createListener("tcp", fmt.Sprintf("localhost:%d", port))
			if err != nil {
				return fmt.Errorf("failed to bind annotate server on localhost:%d: %w", port, err)
			}
			defer listener.Close()

			resolvedPort, err := listenerPort(listener)
			if err != nil {
				return err
			}

			fmt.Fprintf(
				cmd.OutOrStdout(),
				"Serving annotate UI for %s at http://localhost:%d\n",
				options.Target,
				resolvedPort,
			)
			if !noOpen && shouldAutoOpen() {
				url := fmt.Sprintf("http://localhost:%d", resolvedPort)
				if err := openBrowser(url); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not open browser: %v\n", err)
				}
			}

			if err := startServer(listener, options); err != nil {
				return fmt.Errorf("failed to start annotate server on %s: %w", listener.Addr().String(), err)
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&port, "port", 8080, "Port for the local HTTP server")
	cmd.Flags().StringVar(&outDir, "out", "", "Directory where .pici.json files are saved")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "Do not open the browser automatically")

	return cmd
}

func listenerPort(listener net.Listener) (int, error) {
	if listener == nil {
		return 0, errors.New("listener is required")
	}

	if tcpAddr, ok := listener.Addr().(*net.TCPAddr); ok {
		return tcpAddr.Port, nil
	}

	_, rawPort, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		return 0, fmt.Errorf("resolve listener port: %w", err)
	}

	port, err := strconv.Atoi(rawPort)
	if err != nil {
		return 0, fmt.Errorf("resolve listener port: %w", err)
	}

	return port, nil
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
			"unsupported image type for %s (supported extensions: %s)",
			target,
			supportedImageExtensions,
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
	images, err := discoverDirectoryImages(rootDir, outDir)
	if err != nil {
		return server.SessionOptions{}, err
	}
	if len(images) == 0 {
		return server.SessionOptions{}, fmt.Errorf(
			"no supported images found in directory %s (supported extensions: %s)",
			rootDir,
			supportedImageExtensions,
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
