package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/calebmchenry/pici/internal/annotations"
)

const maxDiscoveryDepth = 10

type directoryDiscoveryOptions struct {
	skipDir       string
	warningWriter io.Writer
	include       func(path string, entry fs.DirEntry) bool
}

func discoverDirectoryImages(rootDir string, outDir string) ([]string, error) {
	return discoverDirectoryFiles(rootDir, directoryDiscoveryOptions{
		skipDir:       outDir,
		warningWriter: os.Stderr,
		include: func(_ string, entry fs.DirEntry) bool {
			return annotations.IsSupportedImageExtension(entry.Name())
		},
	})
}

func discoverDirectoryAnnotationFiles(rootDir string, warningWriter io.Writer) ([]string, error) {
	return discoverDirectoryFiles(rootDir, directoryDiscoveryOptions{
		warningWriter: warningWriter,
		include: func(_ string, entry fs.DirEntry) bool {
			return strings.HasSuffix(strings.ToLower(entry.Name()), ".pici.json")
		},
	})
}

func discoverDirectoryFiles(rootDir string, options directoryDiscoveryOptions) ([]string, error) {
	rootAbs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve target directory: %w", err)
	}

	skipDirAbs := ""
	if options.skipDir != "" {
		skipDirAbs, err = filepath.Abs(options.skipDir)
		if err != nil {
			return nil, fmt.Errorf("resolve skipped directory: %w", err)
		}
		if !isPathWithinRoot(skipDirAbs, rootAbs) {
			skipDirAbs = ""
		}
	}

	warningWriter := options.warningWriter
	if warningWriter == nil {
		warningWriter = os.Stderr
	}

	discovered := []string{}
	walkErr := filepath.WalkDir(rootAbs, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, fs.ErrPermission) || errors.Is(walkErr, os.ErrPermission) {
				fmt.Fprintf(warningWriter, "warning: skipping %s: %v\n", path, walkErr)
				return fs.SkipDir
			}
			return fmt.Errorf("walk directory %s: %w", path, walkErr)
		}

		if path == rootAbs {
			return nil
		}

		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		relPath, err := filepath.Rel(rootAbs, path)
		if err != nil {
			return fmt.Errorf("resolve relative path %s: %w", path, err)
		}
		if pathDepth(relPath) > maxDiscoveryDepth {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		if entry.IsDir() {
			if strings.HasPrefix(entry.Name(), ".") || entry.Name() == "node_modules" {
				return fs.SkipDir
			}
			if skipDirAbs != "" && path == skipDirAbs {
				return fs.SkipDir
			}
			return nil
		}

		if options.include != nil && !options.include(path, entry) {
			return nil
		}

		discovered = append(discovered, filepath.ToSlash(relPath))
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	sort.Strings(discovered)
	return discovered, nil
}

func pathDepth(path string) int {
	cleaned := filepath.Clean(path)
	if cleaned == "." {
		return 0
	}
	return strings.Count(cleaned, string(os.PathSeparator)) + 1
}

func isPathWithinRoot(path string, root string) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(os.PathSeparator))
}
