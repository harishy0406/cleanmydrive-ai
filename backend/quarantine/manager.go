package quarantine

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

var safeCleanupIDRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_\-]{0,63}$`)

// Manifest records metadata required to safely restore a quarantined item.
type Manifest struct {
	CleanupID     string `json:"cleanup_id"`
	OriginalPath  string `json:"original_path"`
	StoredPath    string `json:"stored_path"`
	SizeBytes     int64  `json:"size_bytes"`
	QuarantinedAt string `json:"quarantined_at"`
	ExpiresAt     string `json:"expires_at"`
	IsExpired     bool   `json:"is_expired"`
}

// VaultSummary exposes Quarantine storage usage and active manifests to the UI.
type VaultSummary struct {
	VaultDir     string     `json:"vault_dir"`
	Items        []Manifest `json:"items"`
	ItemCount    int        `json:"item_count"`
	TotalBytes   int64      `json:"total_bytes"`
	MaxBytes     int64      `json:"max_bytes"`
	ExpiredCount int        `json:"expired_count"`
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
	return &Manager{baseDir: filepath.Clean(baseDir), retentionDays: retentionDays}, nil
}

// Quarantine moves targetPath into <baseDir>/<cleanupID>/<leaf> and writes manifest.json.
func (m *Manager) Quarantine(cleanupID, targetPath string, sizeBytes int64) (Manifest, error) {
	itemDir, err := m.slotDir(cleanupID)
	if err != nil {
		return Manifest{}, err
	}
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
	itemDir, err := m.slotDir(cleanupID)
	if err != nil {
		return Manifest{}, err
	}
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

// DeleteItem permanently removes a single quarantined entry after ID validation.
func (m *Manager) DeleteItem(cleanupID string) error {
	itemDir, err := m.slotDir(cleanupID)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(itemDir); err != nil {
		return fmt.Errorf("quarantine item %s not found: %w", cleanupID, err)
	}
	return os.RemoveAll(itemDir)
}

// ListItems enumerates all valid manifests currently stored in the vault (newest first).
func (m *Manager) ListItems() ([]Manifest, error) {
	entries, err := os.ReadDir(m.baseDir)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	var items []Manifest
	for _, e := range entries {
		if !e.IsDir() || !safeCleanupIDRe.MatchString(e.Name()) {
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
		if exp, err := time.Parse(time.RFC3339, man.ExpiresAt); err == nil {
			man.IsExpired = now.After(exp)
		}
		items = append(items, man)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].QuarantinedAt > items[j].QuarantinedAt
	})
	return items, nil
}

// GetVaultSummary returns active items, total size, quota limit, and expired count.
func (m *Manager) GetVaultSummary(maxGB int) (VaultSummary, error) {
	if maxGB <= 0 {
		maxGB = 10
	}
	items, err := m.ListItems()
	if err != nil {
		return VaultSummary{}, err
	}
	var total int64
	expired := 0
	for _, item := range items {
		total += item.SizeBytes
		if item.IsExpired {
			expired++
		}
	}
	return VaultSummary{
		VaultDir:     m.baseDir,
		Items:        items,
		ItemCount:    len(items),
		TotalBytes:   total,
		MaxBytes:     int64(maxGB) * 1024 * 1024 * 1024,
		ExpiredCount: expired,
	}, nil
}

// PurgeExpired removes quarantine entries whose retention period has elapsed.
func (m *Manager) PurgeExpired() (int, error) {
	items, err := m.ListItems()
	if err != nil {
		return 0, err
	}
	purged := 0
	for _, item := range items {
		if !item.IsExpired {
			continue
		}
		if err := m.DeleteItem(item.CleanupID); err == nil {
			purged++
		}
	}
	return purged, nil
}

// PurgeOverCapacity removes oldest quarantined items until total size fits under maxBytes.
func (m *Manager) PurgeOverCapacity(maxBytes int64) (int, error) {
	if maxBytes <= 0 {
		return 0, nil
	}
	items, err := m.ListItems()
	if err != nil {
		return 0, err
	}
	var total int64
	for _, it := range items {
		total += it.SizeBytes
	}
	if total <= maxBytes {
		return 0, nil
	}

	// ListItems is sorted newest-first, so walk backwards to evict oldest first.
	purged := 0
	for i := len(items) - 1; i >= 0 && total > maxBytes; i-- {
		if err := m.DeleteItem(items[i].CleanupID); err == nil {
			total -= items[i].SizeBytes
			purged++
		}
	}
	return purged, nil
}

func (m *Manager) slotDir(cleanupID string) (string, error) {
	if !safeCleanupIDRe.MatchString(cleanupID) {
		return "", fmt.Errorf("invalid cleanup_id %q", cleanupID)
	}
	return filepath.Join(m.baseDir, cleanupID), nil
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
