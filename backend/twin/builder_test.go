package twin

import (
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/aimodels"
	"cleanmydrive-ai/backend/analyzer"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/footprints"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/projects"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOS struct{}

func (s *stubOS) ListDrives() ([]platform.DriveInfo, error) {
	return []platform.DriveInfo{
		{DrivePath: `C:\`, VolumeLabel: "OS", FilesystemType: "NTFS", UsedBytes: 200_000, AvailableBytes: 100_000},
	}, nil
}
func (s *stubOS) GetUserDirectories() (platform.UserDirectories, error) { return platform.UserDirectories{}, nil }
func (s *stubOS) IsReparsePoint(string) (bool, error)                  { return false, nil }
func (s *stubOS) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (s *stubOS) ListInstalledApps() ([]platform.InstalledApp, error)  { return nil, nil }
func (s *stubOS) MoveToRecycleBin(string) error                      { return nil }

func TestBuilderConstructsAndPersistsDigitalTwinGraph(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "twin.db"))
	require.NoError(t, err)
	defer db.Close()

	b := NewBuilder(&stubOS{}, db)
	graph, err := b.Build(&analyzer.DetectionReport{
		AppFootprints: []footprints.AppFootprint{
			{
				AppID: "chrome", AppName: "Google Chrome", TotalBytes: 8000, CleanableBytes: 4000,
				Components: []footprints.AppComponent{
					{Label: "Cache", Path: `C:\Users\Test\Chrome\Cache`, SizeBytes: 4000, Kind: footprints.KindCache, RiskTier: "review"},
				},
			},
		},
		Projects: []projects.ProjectFinding{
			{
				Name: "web", Path: `C:\Projects\web`, ProjectType: "node", TotalArtifactSize: 5000,
				Artifacts: []projects.ArtifactDir{{Name: "node_modules", Path: `C:\Projects\web\node_modules`, SizeBytes: 5000, Kind: "dependencies"}},
			},
		},
		AIModels: aimodels.InventoryReport{
			Assets: []aimodels.ModelAsset{
				{ModelName: "qwen.gguf", Path: `C:\Models\qwen.gguf`, SizeBytes: 10000, Runtime: "gguf", DependentApps: []string{"CleanMyDrive AI"}},
			},
		},
	})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(graph.Nodes), 7)
	assert.GreaterOrEqual(t, len(graph.Edges), 6)

	var persistedNodes int
	require.NoError(t, db.SQL().QueryRow(`SELECT COUNT(1) FROM twin_nodes`).Scan(&persistedNodes))
	assert.Equal(t, len(graph.Nodes), persistedNodes)
}
