package relocator

import (
	"testing"

	"cleanmydrive-ai/backend/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct {
	drives []platform.DriveInfo
	dirs   platform.UserDirectories
}

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return s.drives, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return s.dirs, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestAdvisorReturnsEmptyOnSingleDriveSystem(t *testing.T) {
	adv := NewAdvisor(&stubOS{
		drives: []platform.DriveInfo{{DrivePath: `C:\`, DriveType: "fixed", AvailableBytes: 50_000_000_000}},
	}, nil)
	recs, err := adv.Recommend()
	require.NoError(t, err)
	assert.Empty(t, recs)
}
