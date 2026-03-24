//go:build windows

package annotations

import (
	"fmt"
	"os"
)

func replaceAnnotationFile(tmpPath string, finalPath string) error {
	backupPath := finalPath + ".old"

	if err := os.Remove(backupPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove stale backup %s: %w", backupPath, err)
	}

	if err := os.Rename(finalPath, backupPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("rename existing annotation file to backup %s: %w", backupPath, err)
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		rollbackErr := os.Rename(backupPath, finalPath)
		if rollbackErr != nil && !os.IsNotExist(rollbackErr) {
			return fmt.Errorf("replace annotation file failed (%v) and rollback failed (%v)", err, rollbackErr)
		}
		return fmt.Errorf("rename temp annotation file into place: %w", err)
	}

	_ = os.Remove(backupPath)
	return nil
}
