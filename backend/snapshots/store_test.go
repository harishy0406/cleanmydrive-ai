package snapshots

import (
	"path/filepath"
	"testing"
	"time"

	"cleanmydrive-ai/backend/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedDriveAndScan(t *testing.T, db *database.DB, driveID, scanID string) {
	t.Helper()
	_, err := db.SQL().Exec(`
		INSERT OR IGNORE INTO drives (drive_id, drive_path, volume_label, total_capacity, available_capacity, filesystem_type, drive_type, is_system_drive, updated_at)
		VALUES (?, 'C:\', 'OS', 500000000000, 100000000000, 'NTFS', 'fixed', 1, '2026-12-31T00:00:00Z')
	`, driveID)
	require.NoError(t, err)
	_, err = db.SQL().Exec(`
		INSERT INTO scan_sessions (scan_id, drive_path, scan_mode, started_at, status)
		VALUES (?, 'C:\', 'quick', '2026-12-31T00:00:00Z', 'completed')
	`, scanID)
	require.NoError(t, err)
}

func TestSnapshotsCompareComputesGrowthAndIncompleteWarning(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "snap.db"))
	require.NoError(t, err)
	defer db.Close()

	seedDriveAndScan(t, db, "C-1", "s1")
	seedDriveAndScan(t, db, "C-1", "s2")

	store := NewStore(db)
	t1 := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	_, err = store.CreateSnapshot("C-1", "s1", 100_000_000, 400_000_000, true, []SnapshotNode{
		{Path: `C:\Docker`, SizeBytes: 12_000_000, Category: "developer"},
	}, t1)
	require.NoError(t, err)

	_, err = store.CreateSnapshot("C-1", "s2", 120_000_000, 380_000_000, false, []SnapshotNode{
		{Path: `C:\Docker`, SizeBytes: 31_000_000, Category: "developer"},
		{Path: `C:\TempNew`, SizeBytes: 1_000_000, Category: "windows"},
	}, t2)
	require.NoError(t, err)

	comp, err := store.Compare("C-1", "7d")
	require.NoError(t, err)
	assert.True(t, comp.BaselineIncomplete)
	assert.Equal(t, int64(20_000_000), comp.TotalUsedDelta)
	require.Len(t, comp.TopGrowing, 2)
	assert.Equal(t, `C:\Docker`, comp.TopGrowing[0].Path)
	assert.Equal(t, int64(19_000_000), comp.TopGrowing[0].DeltaBytes)
	assert.True(t, comp.TopGrowing[1].IsNew)
}
