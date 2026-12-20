package simulator

import (
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/projects"
	"cleanmydrive-ai/backend/rules"
	"cleanmydrive-ai/backend/safety"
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

func TestSimulatorComputesBeforeAfterDriveCapacity(t *testing.T) {
	base := t.TempDir()
	cacheDir := filepath.Join(base, "TempCache")
	require.NoError(t, os.MkdirAll(cacheDir, 0o755))

	vol := filepath.VolumeName(cacheDir)
	driveRoot := vol + `\`

	osAdapter := &stubOS{
		drives: []platform.DriveInfo{
			{
				DrivePath:      driveRoot,
				VolumeLabel:    "OS",
				TotalCapacity:  100_000_000,
				AvailableBytes: 20_000_000,
				UsedBytes:      80_000_000,
				UsedPercent:    80.0,
			},
		},
	}

	sim := NewSimulator(osAdapter, safety.NewEngine(osAdapter, nil))
	res, err := sim.Simulate([]rules.RuleMatch{
		{
			RuleID:              "temp-cache",
			RuleName:            "Temp Cache",
			AppName:             "Windows",
			Path:                cacheDir,
			SizeBytes:           10_000_000,
			RiskTier:            rules.RiskSafe,
			CleanupMethod:       rules.MethodQuarantine,
			QuarantineSupported: true,
			Regenerable:         true,
			Reason:              "Safe temp cache",
		},
		{
			RuleID:    "protected-root",
			Path:      driveRoot,
			SizeBytes: 50_000_000,
			RiskTier:  rules.RiskSafe,
		},
	})
	require.NoError(t, err)

	assert.Equal(t, uint64(10_000_000), res.EstimatedRecovered)
	assert.Equal(t, 1, res.ApprovedCount)
	assert.Equal(t, 1, res.BlockedCount)
	assert.Equal(t, 1, res.RiskBreakdown.SafeCount)
	assert.Equal(t, 1, res.RiskBreakdown.ProtectedCount)
	require.Len(t, res.Drives, 1)
	assert.Equal(t, uint64(70_000_000), res.Drives[0].AfterUsed)
	assert.Equal(t, uint64(30_000_000), res.Drives[0].AfterFree)
	assert.InDelta(t, 70.0, res.Drives[0].AfterUsedPct, 0.01)
}

func TestSimulateScenarioHandlesProjectPruningRelocationAndConfidenceFilter(t *testing.T) {
	base := t.TempDir()
	artDir := filepath.Join(base, "old-proj", "node_modules")
	require.NoError(t, os.MkdirAll(artDir, 0o755))

	osAdapter := &stubOS{
		drives: []platform.DriveInfo{
			{DrivePath: `C:\`, VolumeLabel: "OS", TotalCapacity: 100_000, AvailableBytes: 20_000, UsedBytes: 80_000, UsedPercent: 80},
			{DrivePath: `D:\`, VolumeLabel: "Data", TotalCapacity: 200_000, AvailableBytes: 150_000, UsedBytes: 50_000, UsedPercent: 25},
		},
	}

	sim := NewSimulator(osAdapter, safety.NewEngine(osAdapter, nil))
	res, err := sim.SimulateScenario(SimulationRequest{
		ScenarioLabel:    "High Confidence + Relocation",
		MinEvidenceScore: 80,
		RuleMatches: []rules.RuleMatch{
			{
				RuleID:                "low-conf",
				Path:                  filepath.Join(base, "active"),
				SizeBytes:             10_000,
				RiskTier:              rules.RiskReview,
				Regenerable:           false,
				ActiveProcessDetected: true,
			},
		},
		Projects: []projects.ProjectFinding{
			{
				ProjectID:   "p1",
				Name:        "old-proj",
				ProjectType: "node",
				Artifacts: []projects.ArtifactDir{
					{Name: "node_modules", Path: artDir, SizeBytes: 5_000, Kind: "dependencies"},
				},
			},
		},
		Relocations: []RelocationAction{
			{
				Label:      "Android SDK",
				SourcePath: `C:\Users\Test\AppData\Local\Android\Sdk`,
				DestDrive:  `D:\`,
				SizeBytes:  20_000,
			},
		},
	})
	require.NoError(t, err)

	assert.Equal(t, uint64(5_000), res.EstimatedRecovered)
	assert.Equal(t, uint64(20_000), res.ShiftedBytes)
	// C: loses 20_000 from relocation and 5_000 from node_modules on C:; D: gains 20_000.
	expectedC := uint64(60_000)
	if filepath.VolumeName(artDir) == "C:" {
		expectedC = 55_000
	}
	assert.Equal(t, expectedC, res.Drives[0].AfterUsed)
	assert.Equal(t, uint64(70_000), res.Drives[1].AfterUsed)
}
