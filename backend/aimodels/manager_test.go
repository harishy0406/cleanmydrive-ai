package aimodels

import (
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct{ dirs platform.UserDirectories }

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return s.dirs, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestManagerDetectsModelsAndExactDuplicates(t *testing.T) {
	base := t.TempDir()
	userProf := filepath.Join(base, "user")
	hfDir := filepath.Join(userProf, ".cache", "huggingface", "hub", "models--Qwen--Qwen2.5-1.5B")
	extraDir := filepath.Join(base, "custom_models")

	require.NoError(t, os.MkdirAll(hfDir, 0o755))
	require.NoError(t, os.MkdirAll(extraDir, 0o755))

	payload := make([]byte, 2*1024*1024) // 2 MiB
	payload[0] = 0x47
	payload[len(payload)-1] = 0x46

	require.NoError(t, os.WriteFile(filepath.Join(hfDir, "model.gguf"), payload, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(extraDir, "qwen-copy.gguf"), payload, 0o600))

	mgr := NewManager(&stubOS{dirs: platform.UserDirectories{UserProfile: userProf}}, nil)
	report, err := mgr.Scan("", extraDir)
	require.NoError(t, err)

	require.Len(t, report.Assets, 2)
	assert.Equal(t, 1, report.DuplicateCount)
	assert.Equal(t, int64(2*1024*1024), report.DuplicateBytes)
	assert.Equal(t, "review", report.Assets[0].RiskTier)
}
