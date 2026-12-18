package safety

import (
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct {
	dirs platform.UserDirectories
}

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return s.dirs, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestSafetyEngineBlocksProtectedReposDatabasesPersonalAndRoots(t *testing.T) {
	base := t.TempDir()
	docsDir := filepath.Join(base, "Documents")
	cacheDir := filepath.Join(base, "AppData", "Local", "Temp", "SafeCache")
	gitRepo := filepath.Join(base, "Projects", "my-app")
	dbDir := filepath.Join(base, "Data", "sqlite-folder")
	userProtected := filepath.Join(base, "CustomProtected")

	require.NoError(t, os.MkdirAll(docsDir, 0o755))
	require.NoError(t, os.MkdirAll(cacheDir, 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(gitRepo, ".git"), 0o755))
	require.NoError(t, os.MkdirAll(dbDir, 0o755))
	require.NoError(t, os.MkdirAll(userProtected, 0o755))

	require.NoError(t, os.WriteFile(filepath.Join(cacheDir, "tmp.bin"), []byte("1234"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dbDir, "app.sqlite"), []byte("db"), 0o600))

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
			WindowsDir:  `C:\Windows`,
		},
	}, cfgMgr)

	candidates := []rules.RuleMatch{
		{RuleID: "safe-cache", Path: cacheDir, RiskTier: rules.RiskSafe, SizeBytes: 4},
		{RuleID: "drive-root", Path: `C:\`, RiskTier: rules.RiskSafe},
		{RuleID: "personal-docs", Path: docsDir, RiskTier: rules.RiskReview},
		{RuleID: "git-repo", Path: gitRepo, RiskTier: rules.RiskReview},
		{RuleID: "db-dir", Path: dbDir, RiskTier: rules.RiskReview},
		{RuleID: "user-prot", Path: userProtected, RiskTier: rules.RiskSafe},
	}

	res, err := eng.FilterApproved(candidates)
	require.NoError(t, err)
	require.Len(t, res.Approved, 1)
	assert.Equal(t, cacheDir, res.Approved[0].Path)
	assert.Len(t, res.Blocked, 5)
}

func TestComputeEvidenceScoreDeterministic(t *testing.T) {
	m := rules.RuleMatch{
		RuleID:                "chrome-browser-cache",
		Path:                  `C:\Users\Test\AppData\Local\Google\Chrome\Cache`,
		SizeBytes:             1024,
		Regenerable:           true,
		ActiveProcessDetected: false,
	}

	high := ComputeEvidenceScore(m, false)
	assert.Equal(t, 100, high.Score)
	assert.Equal(t, "High", high.Level)

	m.ActiveProcessDetected = true
	locked := ComputeEvidenceScore(m, true)
	assert.Less(t, locked.Score, 50)
	assert.Equal(t, "Low", locked.Level)
}
