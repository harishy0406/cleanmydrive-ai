package rules

import (
	"crypto/ed25519"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/platform"
	rulespack "cleanmydrive-ai/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct {
	dirs  platform.UserDirectories
	procs []platform.ProcessInfo
}

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error)            { return nil, nil }
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return s.dirs, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return s.procs, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestEmbeddedRulesAllLoadAndValidate(t *testing.T) {
	loaded, err := LoadFromFS(rulespack.EmbeddedRules)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(loaded), 12)

	winRules := FilterForOS(loaded, "windows")
	assert.Equal(t, len(loaded), len(winRules))
}

func TestValidatorRejectsTraversalAndUnapprovedActions(t *testing.T) {
	base := Rule{
		ID:        "bad-rule",
		Name:      "Bad Rule",
		Category:  CategoryWindows,
		RiskTier:  RiskSafe,
		OSTargets: []string{"windows"},
		PathDiscovery: PathDiscovery{
			Method:       "environment",
			Variable:     "LOCALAPPDATA",
			RelativePath: "../../Windows/System32",
		},
		TargetPatterns: []string{"Cache"},
		Cleanup:        CleanupSpec{Method: MethodQuarantine},
		Description:    "desc",
		Reason:         "reason",
		Enabled:        true,
	}
	require.Error(t, ValidateRule(base))

	base.PathDiscovery.RelativePath = "Temp"
	base.Cleanup = CleanupSpec{
		Method:              MethodSpecialized,
		SpecializedActionID: "rm_rf_everything",
	}
	require.Error(t, ValidateRule(base))
}

func TestVerifyManifestSignature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)

	manifest := []byte(`{"version":"1.0.0","rules":["chrome-browser-cache"]}`)
	sig := hex.EncodeToString(ed25519.Sign(priv, manifest))

	require.NoError(t, VerifyManifestSignature(manifest, sig, pub))
	require.Error(t, VerifyManifestSignature([]byte("tampered"), sig, pub))
}

func TestMatcherExcludesBrowserCookiesAndFlagsRunningProcess(t *testing.T) {
	localAppData := t.TempDir()
	profileDir := filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default")
	cacheDir := filepath.Join(profileDir, "Cache")
	require.NoError(t, os.MkdirAll(cacheDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(cacheDir, "data_0"), make([]byte, 4096), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(profileDir, "Cookies"), make([]byte, 1024), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(profileDir, "Login Data"), make([]byte, 1024), 0o600))

	loaded, err := LoadFromFS(rulespack.EmbeddedRules)
	require.NoError(t, err)

	matcher := NewMatcher(&stubOS{
		dirs: platform.UserDirectories{
			LocalAppData: localAppData,
			WindowsDir:   t.TempDir(),
			UserProfile:  t.TempDir(),
		},
		procs: []platform.ProcessInfo{{PID: 100, Name: "chrome.exe"}},
	})

	matches, _, err := matcher.Evaluate(loaded)
	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, "chrome-browser-cache", matches[0].RuleID)
	assert.Equal(t, int64(4096), matches[0].SizeBytes)
	assert.True(t, matches[0].ActiveProcessDetected)
}
