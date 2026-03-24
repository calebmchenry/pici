//go:build windows

package upgrade

import (
	"fmt"
	"os"
)

func replaceBinary(newBinary, currentBinary string) error {
	backupPath := currentBinary + ".old"

	if err := os.Remove(backupPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove stale backup %s: %w", backupPath, err)
	}

	if err := os.Rename(currentBinary, backupPath); err != nil {
		return fmt.Errorf("rename current binary to backup %s: %w", backupPath, err)
	}

	if err := os.Rename(newBinary, currentBinary); err != nil {
		rollbackErr := os.Rename(backupPath, currentBinary)
		if rollbackErr != nil {
			return fmt.Errorf("install new binary failed (%v) and rollback failed (%v)", err, rollbackErr)
		}
		return fmt.Errorf("rename new binary into place: %w", err)
	}

	_ = os.Remove(backupPath)
	return nil
}
