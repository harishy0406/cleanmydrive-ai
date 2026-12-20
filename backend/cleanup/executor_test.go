package cleanup

import (
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/projects"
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

	filtered, err := exec.GetHistoryFiltered(10, "success", "Browser")
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	assert.True(t, filtered[0].CanRestore)

	qID := filtered[0].CleanupID
	require.NoError(t, exec.RestoreQuarantined(qID))
	assert.DirExists(t, cacheDir)
}

func TestExecutorRecoverInterruptedRejectionMemoryAndProjectArtifacts(t *testing.T) {
	base := t.TempDir()
	db, err := database.Open(filepath.Join(base, "recover.db"))
	require.NoError(t, err)
	defer db.Close()

	// Seed an orphaned in_progress record simulating an app crash mid-cleanup.
	_, err = db.SQL().Exec(`
		INSERT INTO cleanup_history (
			cleanup_id, batch_id, operation_type, original_path, quarantine_path,
			target_size, cleanup_status, rule_id, risk_tier, error_message, timestamp
		) VALUES ('cln_crash', 'batch_0', 'quarantine', 'C:\Temp\X', '', 100, 'in_progress', 'r', 'safe', '', '2026-12-20T00:00:00Z')
	`)
	require.NoError(t, err)

	docsDir := filepath.Join(base, "Documents")
	nmDir := filepath.Join(docsDir, "old-app", "node_modules")
	require.NoError(t, os.MkdirAll(nmDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(nmDir, "index.js"), []byte("module.exports={}"), 0o600))

	osAdapter := &stubOS{dirs: platform.UserDirectories{UserProfile: base, Documents: docsDir}}
	safetyEng := safety.NewEngine(osAdapter, nil)
	qMgr, err := quarantine.NewManager(filepath.Join(base, "Quarantine"), 14)
	require.NoError(t, err)

	exec := NewExecutor(osAdapter, db, nil, safetyEng, qMgr, nil)

	recovered, err := exec.RecoverInterrupted()
	require.NoError(t, err)
	assert.Equal(t, int64(1), recovered)

	failedRows, err := exec.GetHistoryFiltered(10, "failed", "")
	require.NoError(t, err)
	require.Len(t, failedRows, 1)
	assert.Contains(t, failedRows[0].ErrorMessage, "interrupted")

	require.NoError(t, exec.RecordUserRejection([]rules.RuleMatch{
		{Path: `C:\Temp\KeepMe`, Category: rules.CategoryWindows, AppName: "Windows", SizeBytes: 512},
	}, "user cancelled preview"))

	var rejectedCount int
	require.NoError(t, db.SQL().QueryRow(`SELECT COUNT(1) FROM storage_memory_events WHERE event_type = 'user_rejected'`).Scan(&rejectedCount))
	assert.Equal(t, 1, rejectedCount)

	proj := []projects.ProjectFinding{
		{
			ProjectID:   "p1",
			Name:        "old-app",
			ProjectType: "node",
			Artifacts: []projects.ArtifactDir{
				{Name: "node_modules", Path: nmDir, SizeBytes: 17, Kind: "dependencies"},
			},
		},
	}
	pp := exec.BuildProjectPreview(proj)
	assert.Equal(t, 1, pp.ApprovedCount)

	rep, err := exec.ExecuteProjectArtifacts(proj)
	require.NoError(t, err)
	assert.Equal(t, 1, rep.SucceededCount)
	assert.NoDirExists(t, nmDir)
}
