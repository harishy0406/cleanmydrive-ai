//go:build windows

package windows

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWindowsAdapterDiscoversDrivesAndDirectories(t *testing.T) {
	adapter := NewAdapter()

	drives, err := adapter.ListDrives()
	require.NoError(t, err)
	require.NotEmpty(t, drives, "expected at least one accessible Windows drive")

	foundSystem := false
	for _, d := range drives {
		assert.NotEmpty(t, d.DrivePath)
		assert.Greater(t, d.TotalCapacity, uint64(0))
		if d.IsSystemDrive {
			foundSystem = true
		}
	}
	assert.True(t, foundSystem, "expected one drive to be marked as system drive")

	dirs, err := adapter.GetUserDirectories()
	require.NoError(t, err)
	assert.NotEmpty(t, dirs.UserProfile)
	assert.NotEmpty(t, dirs.LocalAppData)
	assert.NotEmpty(t, dirs.Downloads)
	assert.NotEmpty(t, dirs.WindowsDir)
}
