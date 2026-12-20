package quarantine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuarantineAndRestoreRoundTrip(t *testing.T) {
	base := t.TempDir()
	vaultDir := filepath.Join(base, "Quarantine")
	srcDir := filepath.Join(base, "AppCache")
	require.NoError(t, os.MkdirAll(srcDir, 0o755))
	filePath := filepath.Join(srcDir, "cache.bin")
	require.NoError(t, os.WriteFile(filePath, []byte("cached-bytes"), 0o600))

	mgr, err := NewManager(vaultDir, 14)
	require.NoError(t, err)

	man, err := mgr.Quarantine("cln_1", srcDir, 12)
	require.NoError(t, err)
	assert.NoDirExists(t, srcDir)
	assert.DirExists(t, man.StoredPath)

	items, err := mgr.ListItems()
	require.NoError(t, err)
	require.Len(t, items, 1)

	restored, err := mgr.Restore("cln_1")
	require.NoError(t, err)
	assert.Equal(t, srcDir, restored.OriginalPath)
	assert.FileExists(t, filePath)
}

func TestQuarantineRejectsTraversalIDsAndEnforcesRetentionAndQuota(t *testing.T) {
	base := t.TempDir()
	vaultDir := filepath.Join(base, "Quarantine")
	mgr, err := NewManager(vaultDir, 7)
	require.NoError(t, err)

	// Reject traversal cleanup IDs.
	_, err = mgr.Restore("../outside")
	require.Error(t, err)
	require.Error(t, mgr.DeleteItem("..\\escape"))

	// Create 3 items: 1 expired, 2 active.
	makeSlot := func(id string, sz int64, ageDays int, expired bool) {
		slot := filepath.Join(vaultDir, id)
		require.NoError(t, os.MkdirAll(slot, 0o755))
		qAt := time.Now().UTC().AddDate(0, 0, -ageDays)
		exp := qAt.AddDate(0, 0, 7)
		if expired {
			exp = time.Now().UTC().Add(-time.Hour)
		}
		m := Manifest{
			CleanupID:     id,
			OriginalPath:  filepath.Join(base, id),
			StoredPath:    filepath.Join(slot, "data"),
			SizeBytes:     sz,
			QuarantinedAt: qAt.Format(time.RFC3339),
			ExpiresAt:     exp.Format(time.RFC3339),
		}
		raw, _ := json.Marshal(m)
		require.NoError(t, os.WriteFile(filepath.Join(slot, "manifest.json"), raw, 0o600))
	}

	makeSlot("cln_old_exp", 500, 10, true)
	makeSlot("cln_older", 600, 5, false)
	makeSlot("cln_newest", 700, 1, false)

	purged, err := mgr.PurgeExpired()
	require.NoError(t, err)
	assert.Equal(t, 1, purged)

	// Remaining total is 1300 bytes; cap at 800 bytes should evict cln_older.
	evicted, err := mgr.PurgeOverCapacity(800)
	require.NoError(t, err)
	assert.Equal(t, 1, evicted)

	summary, err := mgr.GetVaultSummary(1)
	require.NoError(t, err)
	assert.Equal(t, 1, summary.ItemCount)
	assert.Equal(t, "cln_newest", summary.Items[0].CleanupID)

	require.NoError(t, mgr.DeleteItem("cln_newest"))
	after, err := mgr.ListItems()
	require.NoError(t, err)
	assert.Empty(t, after)
}
