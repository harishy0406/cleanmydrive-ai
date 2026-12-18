package footprints

import (
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct {
	dirs platform.UserDirectories
	apps []platform.InstalledApp
}

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return s.dirs, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return s.apps, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestDetectiveAggregatesMultiLocationAppFootprint(t *testing.T) {
	base := t.TempDir()
	localApp := filepath.Join(base, "Local")
	roaming := filepath.Join(base, "Roaming")
	userProf := filepath.Join(base, "User")

	// Simulate VS Code scattered across LocalAppData, Roaming, and UserProfile.
	require.NoError(t, os.MkdirAll(filepath.Join(userProf, ".vscode", "extensions"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(userProf, ".vscode", "extensions", "ext.js"), make([]byte, 3000), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(roaming, "Code", "User"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(roaming, "Code", "User", "settings.json"), make([]byte, 500), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(roaming, "Code", "Cache"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(roaming, "Code", "Cache", "c.bin"), make([]byte, 2000), 0o600))

	db, err := database.Open(filepath.Join(base, "fp.db"))
	require.NoError(t, err)
	defer db.Close()

	// Seed scan_sessions row so FK constraint on app_footprints succeeds.
	_, err = db.SQL().Exec(`INSERT INTO scan_sessions (scan_id, drive_path, scan_mode, started_at, status) VALUES ('s1', 'C:\', 'quick', '2026-12-05T00:00:00Z', 'completed')`)
	require.NoError(t, err)

	det := NewDetective(&stubOS{
		dirs: platform.UserDirectories{
			LocalAppData: localApp,
			AppData:      roaming,
			UserProfile:  userProf,
		},
	}, db)

	fps, err := det.Analyze("s1", []rules.RuleMatch{
		{
			RuleID:    "chrome-browser-cache",
			RuleName:  "Google Chrome Cache",
			AppName:   "Google Chrome",
			Path:      filepath.Join(localApp, "Google", "Chrome", "User Data", "Default", "Cache"),
			SizeBytes: 8000,
			RiskTier:  rules.RiskReview,
		},
	})
	require.NoError(t, err)
	require.Len(t, fps, 2)

	// Sorted descending by TotalBytes -> Chrome (8000) then VS Code (5500).
	assert.Equal(t, "Google Chrome", fps[0].AppName)
	assert.Equal(t, int64(8000), fps[0].CleanableBytes)

	assert.Equal(t, "Visual Studio Code", fps[1].AppName)
	assert.Equal(t, int64(5500), fps[1].TotalBytes)
	assert.Equal(t, int64(2000), fps[1].CleanableBytes)
}
