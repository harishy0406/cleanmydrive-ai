package safety

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct {
	dirs         platform.UserDirectories
	reparsePaths map[string]bool
}

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return s.dirs, nil }
func (s *stubOS) IsReparsePoint(p string) (bool, error) {
	if s.reparsePaths == nil {
		return false, nil
	}
	return s.reparsePaths[filepath.Clean(p)], nil
}
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestSafetyEngineBlocksProtectedReposDatabasesPersonalAndRoots(t *testing.T) {
	base := t.TempDir()
	docsDir := filepath.Join(base, "Documents")
	downloadsDir := filepath.Join(base, "Downloads")
	musicDir := filepath.Join(base, "Music")
	cacheDir := filepath.Join(base, "AppData", "Local", "Temp", "SafeCache")
	gitRepo := filepath.Join(base, "Projects", "my-app")
	dbDir := filepath.Join(base, "Data", "sqlite-folder")
	envDir := filepath.Join(base, "Data", "env-folder")
	modelDir := filepath.Join(base, "Data", "models")
	junctionDir := filepath.Join(base, "JunctionCache")
	userProtected := filepath.Join(base, "CustomProtected")

	for _, d := range []string{docsDir, downloadsDir, musicDir, cacheDir, filepath.Join(gitRepo, ".git"), dbDir, envDir, modelDir, junctionDir, userProtected} {
		require.NoError(t, os.MkdirAll(d, 0o755))
	}

	require.NoError(t, os.WriteFile(filepath.Join(cacheDir, "tmp.bin"), []byte("1234"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dbDir, "app.sqlite"), []byte("db"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(envDir, ".env"), []byte("SECRET=1"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(modelDir, "qwen.gguf"), []byte("weights"), 0o600))

	cfgMgr, err := config.NewManager(filepath.Join(base, "cfg"))
	require.NoError(t, err)
	cfg := cfgMgr.Get()
	cfg.ProtectedPaths = []string{userProtected}
	_, err = cfgMgr.Update(cfg)
	require.NoError(t, err)

	eng := NewEngine(&stubOS{
		dirs: platform.UserDirectories{
			UserProfile: base,
			Documents:   docsDir,
			Downloads:   downloadsDir,
			WindowsDir:  `C:\Windows`,
		},
		reparsePaths: map[string]bool{
			filepath.Clean(junctionDir): true,
		},
	}, cfgMgr)

	candidates := []rules.RuleMatch{
		{RuleID: "safe-cache", Path: cacheDir, RiskTier: rules.RiskSafe, SizeBytes: 4},
		{RuleID: "drive-root", Path: `C:\`, RiskTier: rules.RiskSafe},
		{RuleID: "personal-docs", Path: docsDir, RiskTier: rules.RiskReview},
		{RuleID: "personal-downloads", Path: downloadsDir, RiskTier: rules.RiskReview},
		{RuleID: "personal-music", Path: musicDir, RiskTier: rules.RiskReview},
		{RuleID: "git-repo", Path: gitRepo, RiskTier: rules.RiskReview},
		{RuleID: "db-dir", Path: dbDir, RiskTier: rules.RiskReview},
		{RuleID: "env-dir", Path: envDir, RiskTier: rules.RiskReview},
		{RuleID: "model-dir", Path: modelDir, RiskTier: rules.RiskReview},
		{RuleID: "junction-dir", Path: junctionDir, RiskTier: rules.RiskSafe},
		{RuleID: "user-prot", Path: userProtected, RiskTier: rules.RiskSafe},
	}

	res, err := eng.FilterApproved(candidates)
	require.NoError(t, err)
	require.Len(t, res.Approved, 1)
	assert.Equal(t, cacheDir, res.Approved[0].Path)
	assert.Len(t, res.Blocked, 10)

	// Explicit opt-in allows Downloads while still blocking Music/Docs/etc.
	optRes, err := eng.FilterApprovedWithOptions(candidates, FilterOptions{AllowDownloads: true})
	require.NoError(t, err)
	assert.Len(t, optRes.Approved, 2)
}

func TestIsArtifactSafeAllowsNodeModulesUnderDocumentsButBlocksEnv(t *testing.T) {
	base := t.TempDir()
	docsDir := filepath.Join(base, "Documents")
	nmDir := filepath.Join(docsDir, "my-app", "node_modules")
	badArt := filepath.Join(docsDir, "bad-app", "dist")
	require.NoError(t, os.MkdirAll(nmDir, 0o755))
	require.NoError(t, os.MkdirAll(badArt, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(badArt, ".env"), []byte("KEY=1"), 0o600))

	eng := NewEngine(&stubOS{
		dirs: platform.UserDirectories{UserProfile: base, Documents: docsDir},
	}, nil)

	ok, reason := eng.IsArtifactSafe(nmDir)
	assert.True(t, ok, reason)

	okBad, reasonBad := eng.IsArtifactSafe(badArt)
	assert.False(t, okBad)
	assert.Contains(t, reasonBad, ".env")
}

func TestComputeEvidenceScoreDeterministicWithAgeDeduction(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	m := rules.RuleMatch{
		RuleID:                "chrome-browser-cache",
		Path:                  `C:\Users\Test\AppData\Local\Google\Chrome\Cache`,
		SizeBytes:             1024,
		Regenerable:           true,
		ActiveProcessDetected: false,
		LastModified:          now.Add(-48 * time.Hour).Format(time.RFC3339),
	}

	high := ComputeEvidenceScoreAt(m, false, now)
	assert.Equal(t, 100, high.Score)
	assert.Equal(t, "High", high.Level)

	m.LastModified = now.Add(-2 * time.Hour).Format(time.RFC3339)
	recent := ComputeEvidenceScoreAt(m, false, now)
	assert.Equal(t, 90, recent.Score)
	assert.Contains(t, recent.ChecksFailed, "Modified within the last 24 hours")

	m.ActiveProcessDetected = true
	locked := ComputeEvidenceScoreAt(m, true, now)
	assert.Less(t, locked.Score, 50)
	assert.Equal(t, "Low", locked.Level)
}
