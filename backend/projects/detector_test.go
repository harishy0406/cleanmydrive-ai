package projects

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cleanmydrive-ai/backend/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct{}

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return platform.UserDirectories{}, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestDetectorIdentifiesStaleProjectArtifacts(t *testing.T) {
	root := t.TempDir()
	proj := filepath.Join(root, "old-web-app")
	nodeMods := filepath.Join(proj, "node_modules")
	gitDir := filepath.Join(proj, ".git")

	require.NoError(t, os.MkdirAll(nodeMods, 0o755))
	require.NoError(t, os.MkdirAll(gitDir, 0o755))

	pkgPath := filepath.Join(proj, "package.json")
	require.NoError(t, os.WriteFile(pkgPath, []byte(`{"name":"old-web-app"}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(nodeMods, "bundle.js"), make([]byte, 8192), 0o600))

	// Backdate source file by 90 days so project is marked stale.
	oldTime := time.Now().AddDate(0, 0, -90)
	require.NoError(t, os.Chtimes(pkgPath, oldTime, oldTime))

	det := NewDetector(&stubOS{})
	findings, err := det.Scan(30, root)
	require.NoError(t, err)
	require.Len(t, findings, 1)

	f := findings[0]
	assert.Equal(t, "old-web-app", f.Name)
	assert.Equal(t, "node", f.ProjectType)
	assert.True(t, f.HasGit)
	assert.True(t, f.Stale)
	assert.GreaterOrEqual(t, f.InactiveDays, 89)
	assert.Equal(t, int64(8192), f.TotalArtifactSize)
	require.Len(t, f.Artifacts, 1)
	assert.Equal(t, "node_modules", f.Artifacts[0].Name)
}
