package scanner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cleanmydrive-ai/backend/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockOSAdapter struct {
	reparsePaths map[string]bool
}

func (m *mockOSAdapter) ListDrives() ([]platform.DriveInfo, error) { return nil, nil }
func (m *mockOSAdapter) GetUserDirectories() (platform.UserDirectories, error) {
	return platform.UserDirectories{}, nil
}
func (m *mockOSAdapter) ListRunningProcesses() ([]platform.ProcessInfo, error) { return nil, nil }
func (m *mockOSAdapter) ListInstalledApps() ([]platform.InstalledApp, error) { return nil, nil }
func (m *mockOSAdapter) MoveToRecycleBin(string) error                    { return nil }
func (m *mockOSAdapter) IsReparsePoint(path string) (bool, error) {
	if m.reparsePaths == nil {
		return false, nil
	}
	return m.reparsePaths[strings.ToLower(filepath.Clean(path))], nil
}

func TestWalkerAggregatesSizesExtensionsEmptyDirsAndGitMarkers(t *testing.T) {
	root := t.TempDir()
	projDir := filepath.Join(root, "my-repo")
	subDir := filepath.Join(projDir, "src")
	emptyDir := filepath.Join(root, "empty-folder")
	excludedDir := filepath.Join(root, "skip-me")

	require.NoError(t, os.MkdirAll(filepath.Join(projDir, ".git"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(projDir, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o600))
	require.NoError(t, os.MkdirAll(subDir, 0o755))
	require.NoError(t, os.MkdirAll(emptyDir, 0o755))
	require.NoError(t, os.MkdirAll(excludedDir, 0o755))

	require.NoError(t, os.WriteFile(filepath.Join(subDir, "main.go"), make([]byte, 1200), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(projDir, "README.md"), make([]byte, 300), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(excludedDir, "big.bin"), make([]byte, 99999), 0o600))

	w := NewWalker(&mockOSAdapter{})
	res, err := w.Walk(context.Background(), WalkOptions{
		ScanID:        "scan-1",
		Roots:         []string{root},
		Exclusions:    []string{excludedDir},
		Concurrency:   2,
		MaxLargeFiles: 5,
	})
	require.NoError(t, err)
	assert.False(t, res.Cancelled)

	// Excluded dir must not be included in totals; .git/HEAD is inside projDir.
	assert.Equal(t, int64(1521), res.TotalBytes)
	assert.Equal(t, int64(3), res.FilesScanned)

	var foundRoot, foundProj bool
	for _, n := range res.Nodes {
		if strings.EqualFold(n.Path, root) {
			foundRoot = true
			assert.Equal(t, int64(1521), n.SizeBytes)
			assert.Equal(t, int64(1), n.EmptyDirsCount)
			assert.Equal(t, StatusMeasured, n.ScanStatus)
		}
		if strings.EqualFold(n.Path, projDir) {
			foundProj = true
			assert.True(t, n.HasGitMarker)
			assert.Equal(t, int64(1200), n.Extensions[".go"])
			assert.Equal(t, int64(300), n.Extensions[".md"])
		}
		assert.NotEqual(t, strings.ToLower(excludedDir), strings.ToLower(n.Path))
	}
	assert.True(t, foundRoot)
	assert.True(t, foundProj)
	require.Len(t, res.LargestFiles, 3)
	assert.Equal(t, "main.go", res.LargestFiles[0].Name)
}

func TestWalkerSkipsReparsePointsWithoutLooping(t *testing.T) {
	root := t.TempDir()
	junctionDir := filepath.Join(root, "Application Data")
	require.NoError(t, os.MkdirAll(filepath.Join(junctionDir, "nested"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(junctionDir, "nested", "secret.dat"), make([]byte, 5000), 0o600))

	w := NewWalker(&mockOSAdapter{
		reparsePaths: map[string]bool{
			strings.ToLower(filepath.Clean(junctionDir)): true,
		},
	})
	res, err := w.Walk(context.Background(), WalkOptions{
		ScanID:      "scan-rp",
		Roots:       []string{root},
		Concurrency: 2,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(0), res.TotalBytes)
	assert.Equal(t, int64(0), res.FilesScanned)
}

func TestWalkerSupportsCancellation(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 20; i++ {
		dir := filepath.Join(root, "dir_"+string(rune('a'+i)))
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "f.txt"), []byte("x"), 0o600))
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately to verify clean exit without deadlock.

	w := NewWalker(&mockOSAdapter{})
	done := make(chan WalkResult, 1)
	go func() {
		res, _ := w.Walk(ctx, WalkOptions{
			ScanID:      "scan-cancel",
			Roots:       []string{root},
			Concurrency: 4,
		})
		done <- res
	}()

	select {
	case res := <-done:
		assert.True(t, res.Cancelled)
	case <-time.After(3 * time.Second):
		t.Fatal("walker did not exit promptly after context cancellation")
	}
}
