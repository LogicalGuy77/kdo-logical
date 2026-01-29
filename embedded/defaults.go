// Package embedded provides embedded default configuration files for KodeOps.
// These files are copied to the user's global config directory on install.
package embedded

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// DefaultsFS contains embedded default configuration files for KodeOps.
//
//go:embed defaults/*
var DefaultsFS embed.FS

// ExtractDefaults copies embedded default files to the target directory.
// It preserves the directory structure from defaults/.
func ExtractDefaults(targetDir string) error {
	return fs.WalkDir(DefaultsFS, "defaults", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walking embedded fs: %w", err)
		}

		// Skip the root "defaults" directory itself
		if path == "defaults" {
			return nil
		}

		// Calculate relative path (strip "defaults/" prefix)
		relPath, err := filepath.Rel("defaults", path)
		if err != nil {
			return fmt.Errorf("calculating relative path: %w", err)
		}

		targetPath := filepath.Join(targetDir, relPath)

		if d.IsDir() {
			return createDirectory(targetPath)
		}

		return extractFile(path, targetPath)
	})
}

func createDirectory(path string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %w", path, err)
	}
	return nil
}

func extractFile(srcPath, dstPath string) error {
	// Check for existing file/symlink using Lstat (doesn't follow symlinks)
	info, err := os.Lstat(dstPath)
	if err == nil {
		// File or symlink exists
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to write to symlink: %s", dstPath)
		}
		// Regular file exists - skip to preserve user customizations
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("checking destination %s: %w", dstPath, err)
	}

	// File doesn't exist - proceed with extraction
	data, err := DefaultsFS.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("reading embedded file %s: %w", srcPath, err)
	}

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return fmt.Errorf("creating parent directory: %w", err)
	}

	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		return fmt.Errorf("writing file %s: %w", dstPath, err)
	}

	return nil
}

// ListEmbeddedFiles returns a list of all embedded file paths.
func ListEmbeddedFiles() ([]string, error) {
	var files []string

	err := fs.WalkDir(DefaultsFS, "defaults", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}
