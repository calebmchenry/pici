//go:build !windows

package upgrade

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func replaceBinary(newBinary, currentBinary string) error {
	currentInfo, err := os.Stat(currentBinary)
	if err != nil {
		return fmt.Errorf("stat current binary %s: %w", currentBinary, err)
	}

	tempFile, err := os.CreateTemp(filepath.Dir(currentBinary), ".pici-upgrade-replace-*")
	if err != nil {
		return fmt.Errorf("create temporary binary in %s: %w", filepath.Dir(currentBinary), err)
	}
	tempPath := tempFile.Name()
	defer func() {
		_ = os.Remove(tempPath)
	}()

	source, err := os.Open(newBinary)
	if err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("open new binary %s: %w", newBinary, err)
	}

	if _, err := io.Copy(tempFile, source); err != nil {
		_ = source.Close()
		_ = tempFile.Close()
		return fmt.Errorf("copy %s to temporary binary %s: %w", newBinary, tempPath, err)
	}

	if err := source.Close(); err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("close new binary %s: %w", newBinary, err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("close temporary binary %s: %w", tempPath, err)
	}

	if err := os.Chmod(tempPath, currentInfo.Mode()); err != nil {
		return fmt.Errorf("set mode on temporary binary %s: %w", tempPath, err)
	}

	if err := os.Rename(tempPath, currentBinary); err != nil {
		return fmt.Errorf("replace binary %s: %w", currentBinary, err)
	}

	return nil
}
