package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type annotationTarget struct {
	Path        string
	DisplayPath string
}

func resolveAnnotationTargets(args []string, warningWriter io.Writer) ([]annotationTarget, bool, error) {
	targets := []annotationTarget{}
	discoveredDirectory := false

	for _, arg := range args {
		absArg, err := filepath.Abs(arg)
		if err != nil {
			return nil, false, fmt.Errorf("resolve path %s: %w", arg, err)
		}

		info, err := os.Stat(absArg)
		if err == nil && info.IsDir() {
			discoveredDirectory = true

			discovered, err := discoverDirectoryAnnotationFiles(absArg, warningWriter)
			if err != nil {
				return nil, false, err
			}

			for _, relativePath := range discovered {
				targets = append(targets, annotationTarget{
					Path:        filepath.Join(absArg, filepath.FromSlash(relativePath)),
					DisplayPath: filepath.ToSlash(filepath.Join(arg, filepath.FromSlash(relativePath))),
				})
			}
			continue
		}

		targets = append(targets, annotationTarget{
			Path:        arg,
			DisplayPath: filepath.ToSlash(arg),
		})
	}

	return targets, discoveredDirectory, nil
}
