package leaks

import (
	"path/filepath"
	"testing"
	"time"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/snapshots"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct{ procs []platform.ProcessInfo }

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return platform.UserDirectories{}, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return s.procs, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestDetectorFlagsRegrowthAndSuspectedProcess(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "leaks.db"))
	require.NoError(t, err)
	defer db.Close()

	_, err = db.SQL().Exec(`INSERT INTO drives (drive_id, drive_path, total_capacity, available_capacity, updated_at) VALUES ('C-1', 'C:\', 500000000000, 100000000000, '2026-12-31T00:00:00Z')`)
	require.NoError(t, err)
	_, err = db.SQL().Exec(`INSERT INTO scan_sessions (scan_id, drive_path, scan_mode, started_at, status) VALUES ('s1', 'C:\', 'quick', '2026-12-26T00:00:00Z', 'completed'), ('s2', 'C:\', 'quick', '2026-12-31T00:00:00Z', 'completed')`)
	require.NoError(t, err)
	_, err = db.SQL().Exec(`INSERT INTO cleanup_history (cleanup_id, batch_id, operation_type, original_path, target_size, cleanup_status, timestamp) VALUES ('c1', 'b1', 'quarantine', 'C:\Users\Test\AppData\Local\Docker', 12000000000, 'success', '2026-12-20T00:00:00Z')`)
	require.NoError(t, err)

	snapStore := snapshots.NewStore(db)
	_, err = snapStore.CreateSnapshot("C-1", "s1", 12_000_000_000, 488_000_000_000, false, []snapshots.SnapshotNode{
		{Path: `C:\Users\Test\AppData\Local\Docker`, SizeBytes: 12_000_000_000, Category: "developer"},
	}, time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	_, err = snapStore.CreateSnapshot("C-1", "s2", 31_000_000_000, 469_000_000_000, false, []snapshots.SnapshotNode{
		{Path: `C:\Users\Test\AppData\Local\Docker`, SizeBytes: 31_000_000_000, Category: "developer"},
	}, time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	det := NewDetector(&stubOS{procs: []platform.ProcessInfo{{PID: 42, Name: "dockerd.exe"}}}, db, snapStore)
	leaks, err := det.Analyze("C-1", 7)
	require.NoError(t, err)
	require.Len(t, leaks, 1)

	assert.Equal(t, "Docker Desktop", leaks[0].AppName)
	assert.Equal(t, "dockerd.exe", leaks[0].SuspectedProcess)
	assert.Equal(t, 1, leaks[0].RegrowthCount)
	assert.Contains(t, leaks[0].Explanation, "grew back")
}
