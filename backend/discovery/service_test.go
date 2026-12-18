package discovery

import (
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOSAdapter struct {
	drives []platform.DriveInfo
	dirs   platform.UserDirectories
}

func (s *stubOSAdapter) ListDrives() ([]platform.DriveInfo, error) {
	return s.drives, nil
}

func (s *stubOSAdapter) GetUserDirectories() (platform.UserDirectories, error) {
	return s.dirs, nil
}

func (s *stubOSAdapter) IsReparsePoint(string) (bool, error) {
	return false, nil
}

func (s *stubOSAdapter) ListRunningProcesses() ([]platform.ProcessInfo, error) {
	return nil, nil
}

func (s *stubOSAdapter) ListInstalledApps() ([]platform.InstalledApp, error) {
	return nil, nil
}

func (s *stubOSAdapter) MoveToRecycleBin(string) error {
	return nil
}

func TestRefreshDrivesAggregatesAndPersists(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "discovery.db"))
	require.NoError(t, err)
	defer db.Close()

	adapter := &stubOSAdapter{
		drives: []platform.DriveInfo{
			{
				DriveID:        "C-1111",
				DrivePath:      `C:\`,
				VolumeLabel:    "OS",
				TotalCapacity:  500_000_000_000,
				AvailableBytes: 100_000_000_000,
				UsedBytes:      400_000_000_000,
				UsedPercent:    80.0,
				FilesystemType: "NTFS",
				DriveType:      "fixed",
				IsSystemDrive:  true,
				UpdatedAt:      "2026-12-03T15:00:00Z",
			},
			{
				DriveID:        "D-2222",
				DrivePath:      `D:\`,
				VolumeLabel:    "Data",
				TotalCapacity:  1_000_000_000_000,
				AvailableBytes: 600_000_000_000,
				UsedBytes:      400_000_000_000,
				UsedPercent:    40.0,
				FilesystemType: "NTFS",
				DriveType:      "fixed",
				IsSystemDrive:  false,
				UpdatedAt:      "2026-12-03T15:00:00Z",
			},
		},
	}

	svc := NewService(adapter, db, nil)
	overview, err := svc.RefreshDrives()
	require.NoError(t, err)

	assert.Equal(t, 2, overview.FixedDriveCount)
	assert.Equal(t, uint64(1_500_000_000_000), overview.TotalCapacity)
	assert.Equal(t, uint64(800_000_000_000), overview.TotalUsed)
	assert.Equal(t, uint64(700_000_000_000), overview.TotalAvailable)

	var persistedCount int
	require.NoError(t, db.SQL().QueryRow(`SELECT COUNT(1) FROM drives`).Scan(&persistedCount))
	assert.Equal(t, 2, persistedCount)
}
