package quarantine

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Manifest records metadata required to safely restore a quarantined item.
type Manifest struct {
	CleanupID    string `json:"cleanup_id"`
	OriginalPath string `json:"original_path"`
	StoredPath   string `json:"stored_path"`
	SizeBytes    int64  `json:"size_bytes"`
	QuarantinedAt string `json:"quarantined_at"`
	ExpiresAt    string `json:"expires_at"`
}

// Manager isolates cleaned files in a recoverable local quarantine vault.
type Manager struct {
	baseDir       string
	retentionDays int
}

// NewManager creates a Quarantine Manager rooted at baseDir.
func NewManager(baseDir string, retentionDays int) (*Manager, error) {
	if retentionDays <= 0 {
		retentionDays = 14
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create quarantine dir: %w", err)
	}
	return &Manager{baseDir: baseDir, retentionDays: retentionDays}, nil
}

// Quarantine moves targetPath into <baseDir>/<cleanupID>/payload and writes manifest.json.
func (m *Manager) Quarantine(cleanupID, targetPath string, sizeBytes int64) (Manifest, error) {
	itemDir := filepath.Join(m.baseDir, cleanupID)
	if err := os.MkdirAll(itemDir, 0o755); err != nil {
		return Manifest{}, fmt.Errorf("create quarantine slot: %w", err)
	}

	leaf := filepath.Base(filepath.Clean(targetPath))
	storedPath := filepath.Join(itemDir, leaf)

	if err := movePath(targetPath, storedPath); err != nil {
		_ = os.RemoveAll(itemDir)
		return Manifest{}, fmt.Errorf("move to quarantine: %w", err)
	}

	now := time.Now().UTC()
	manifest := Manifest{
		CleanupID:     cleanupID,
		OriginalPath:  filepath.Clean(targetPath),
		StoredPath:    storedPath,
		SizeBytes:     sizeBytes,
		QuarantinedAt: now.Format(time.RFC3339),
		ExpiresAt:     now.AddDate(0, 0, m.retentionDays).Format(time.RFC3339),
	}

	payload, _ := json.MarshalIndent(manifest, "", "  ")
	if err := os.WriteFile(filepath.Join(itemDir, "manifest.json"), payload, 0o600); err != nil {
		// Best-effort rollback if manifest write fails.
		_ = movePath(storedPath, targetPath)
		_ = os.RemoveAll(itemDir)
		return Manifest{}, fmt.Errorf("write quarantine manifest: %w", err)
	}

	return manifest, nil
}

// Restore validates the original destination and moves the quarantined item back.
func (m *Manager) Restore(cleanupID string) (Manifest, error) {
	itemDir := filepath.Join(m.baseDir, cleanupID)
	manifestBytes, err := os.ReadFile(filepath.Join(itemDir, "manifest.json"))
	if err != nil {
		return Manifest{}, fmt.Errorf("read quarantine manifest: %w", err)
	}

	var manifest Manifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("parse quarantine manifest: %w", err)
	}

	if _, err := os.Lstat(manifest.StoredPath); err != nil {
		return Manifest{}, fmt.Errorf("quarantined payload missing: %w", err)
	}

	if _, err := os.Lstat(manifest.OriginalPath); err == nil {
		return Manifest{}, fmt.Errorf("cannot restore: destination %s already exists", manifest.OriginalPath)
	}

	parentDir := filepath.Dir(manifest.OriginalPath)
	if err := os.MkdirAll(parentDir, 0o755); err != nil {
		return Manifest{}, fmt.Errorf("ensure parent directory: %w", err)
	}

	if err := movePath(manifest.StoredPath, manifest.OriginalPath); err != nil {
		return Manifest{}, fmt.Errorf("restore payload: %w", err)
	}

	_ = os.RemoveAll(itemDir)
	return manifest, nil
}

// PurgeExpired removes quarantine entries whose retention period has elapsed.
func (m *Manager) PurgeExpired() (int, error) {
	entries, err := os.ReadDir(m.baseDir)
	if err != nil {
		return 0, err
	}

	now := time.Now().UTC()
	purged := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		itemDir := filepath.Join(m.baseDir, e.Name())
		data, err := os.ReadFile(filepath.Join(itemDir, "manifest.json"))
		if err != nil {
			continue
		}
		var man Manifest
		if err := json.Unmarshal(data, &man); err != nil {
			continue
		}
		exp, err := time.Parse(time.RFC3339, man.ExpiresAt)
		if err != nil || now.After(exp) {
			if err := os.RemoveAll(itemDir); err == nil {
				purged++
			}
		}
	}
	return purged, nil
}

// movePath renames when on the same volume, or falls back to copy+delete across drives.
func movePath(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		if err := copyFile(src, dst, info.Mode()); err != nil {
			return err
		}
		return os.Remove(src)
	}
	if err := copyDir(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return copyFile(path, target, info.Mode())
	})
}

func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
