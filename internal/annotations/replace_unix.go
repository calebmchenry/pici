//go:build !windows

package annotations

import "os"

func replaceAnnotationFile(tmpPath string, finalPath string) error {
	return os.Rename(tmpPath, finalPath)
}
