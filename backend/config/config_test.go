package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManagerCreatesDefaultConfigAndPersistsUpdates(t *testing.T) {
	tmpDir := t.TempDir()

	mgr, err := NewManager(tmpDir)
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(tmpDir, "config.json"))

	initial := mgr.Get()
	assert.Equal(t, ThemeDark, initial.Theme)
	assert.True(t, initial.ConfirmTier1Cleanup)
	assert.False(t, initial.AIEnabled)

	initial.Theme = ThemeLight
	initial.ScanExclusions = []string{`D:\Games\`, `D:\Games`, "", `  C:\Temp\Sub\..\Keep  `}
	initial.ProtectedPaths = []string{`D:\Projects\Repo`, `d:\projects\repo`}
	initial.AIEnabled = true
	initial.QuarantineRetentionDays = 30

	updated, err := mgr.Update(initial)
	require.NoError(t, err)
	assert.Equal(t, ThemeLight, updated.Theme)
	assert.Equal(t, []string{`D:\Games`, `C:\Temp\Keep`}, updated.ScanExclusions)
	assert.Equal(t, []string{`D:\Projects\Repo`}, updated.ProtectedPaths)
	assert.True(t, updated.AIEnabled)
	assert.Equal(t, 30, updated.QuarantineRetentionDays)

	// Reload from disk with a fresh Manager to verify persistence.
	reloaded, err := NewManager(tmpDir)
	require.NoError(t, err)
	assert.Equal(t, updated, reloaded.Get())
}

func TestValidateRejectsInvalidInputs(t *testing.T) {
	badTheme := DefaultConfig()
	badTheme.Theme = "neon"
	_, err := ValidateAndNormalize(badTheme)
	require.Error(t, err)

	badRetention := DefaultConfig()
	badRetention.QuarantineRetentionDays = 0
	_, err = ValidateAndNormalize(badRetention)
	require.Error(t, err)

	badConcurrency := DefaultConfig()
	badConcurrency.ScanConcurrency = 99
	_, err = ValidateAndNormalize(badConcurrency)
	require.Error(t, err)
}

func TestManagerErrorsOnCorruptJSON(t *testing.T) {
	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "config.json"), []byte("{not-json"), 0o600))

	_, err := NewManager(tmpDir)
	require.Error(t, err)
}
