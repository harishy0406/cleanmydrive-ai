package cleanup

import (
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/quarantine"
	"cleanmydrive-ai/backend/rules"
	"cleanmydrive-ai/backend/safety"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct{ dirs platform.UserDirectories }

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return s.dirs, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(path string) error                 { return os.RemoveAll(path) }

func TestExecutorPreviewExecuteAuditAndRestore(t *testing.T) {
	base := t.TempDir()
	cacheDir := filepath.Join(base, "BrowserCache")
	require.NoError(t, os.MkdirAll(cacheDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(cacheDir, "data.bin"), make([]byte, 2048), 0o600))

	db, err := database.Open(filepath.Join(base, "cleanup.db"))
	require.NoError(t, err)
	defer db.Close()

	osAdapter := &stubOS{dirs: platform.UserDirectories{UserProfile: base}}
	safetyEng := safety.NewEngine(osAdapter, nil)
	qMgr, err := quarantine.NewManager(filepath.Join(base, "Quarantine"), 14)
	require.NoError(t, err)

	exec := NewExecutor(osAdapter, db, nil, safetyEng, qMgr, nil)

	candidates := []rules.RuleMatch{
		{
			MatchID:             "m1",
			RuleID:              "chrome-cache",
			RuleName:            "Chrome Cache",
			AppName:             "Google Chrome",
			Path:                cacheDir,
			SizeBytes:           2048,
			RiskTier:            rules.RiskReview,
			CleanupMethod:       rules.MethodQuarantine,
			QuarantineSupported: true,
			Regenerable:         true,
		},
		{
			MatchID:   "m2",
			RuleID:    "bad-root",
			Path:      `C:\`,
			SizeBytes: 99999,
			RiskTier:  rules.RiskSafe,
		},
	}

	preview, err := exec.BuildPreview(candidates)
	require.NoError(t, err)
	assert.Equal(t, 1, preview.ApprovedCount)
	assert.Equal(t, 1, preview.BlockedCount)
	assert.Equal(t, int64(2048), preview.TotalSizeBytes)

	report, err := exec.Execute(candidates)
	require.NoError(t, err)
	assert.Equal(t, 1, report.SucceededCount)
	assert.Equal(t, 1, report.SkippedCount)
	assert.Equal(t, int64(2048), report.ReclaimedBytes)
	assert.NoDirExists(t, cacheDir)

	history, err := exec.GetHistory(10)
	require.NoError(t, err)
	require.Len(t, history, 2)

	var qID string
	for _, h := range history {
		if h.CleanupStatus == "success" {
			qID = h.CleanupID
			assert.True(t, h.CanRestore)
		}
	}
	require.NotEmpty(t, qID)

	require.NoError(t, exec.RestoreQuarantined(qID))
	assert.DirExists(t, cacheDir)
}
