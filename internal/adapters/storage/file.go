// Package storage provides file-based storage adapters for the lesson and session ports.
package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

// atomicWrite writes data to a file atomically using a temporary file.
// This ensures the file is either fully written or not modified at all.
func atomicWrite(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	base := filepath.Base(path)

	tmpFile, err := os.CreateTemp(dir, base+".tmp")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}

	tmpPath := tmpFile.Name()

	if err := writeAndClose(tmpFile, data); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if err := os.Chmod(tmpPath, perm); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("setting file permissions: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("renaming temp file: %w", err)
	}

	return nil
}

// writeAndClose writes data to a file and closes it.
func writeAndClose(f *os.File, data []byte) error {
	_, err := f.Write(data)
	closeErr := f.Close()

	if err != nil {
		return fmt.Errorf("writing to temp file: %w", err)
	}

	if closeErr != nil {
		return fmt.Errorf("closing temp file: %w", closeErr)
	}

	return nil
}
