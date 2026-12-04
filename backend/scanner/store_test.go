package scanner

import (
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStorePersistsAndQueriesScanSessionAndHierarchy(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "scanner.db"))
	require.NoError(t, err)
	defer db.Close()

	store := NewStore(db)
	sess := ScanSession{
		ScanID:    "scan-100",
		DrivePath: `C:\`,
		ScanMode:  ScanModeQuick,
		StartedAt: "2026-12-04T10:00:00Z",
		Status:    SessionRunning,
	}
	require.NoError(t, store.CreateSession(sess))

	walkRes := WalkResult{
		Nodes: []DirNode{
			{
				ResultID:   "r1",
				ScanID:     "scan-100",
				ParentPath: "",
				Path:       `C:\Users\Test`,
				Name:       "Test",
				SizeBytes:  2048,
				FileCount:  3,
				DirCount:   1,
				Extensions: map[string]int64{".zip": 2048},
				ScanStatus: StatusMeasured,
			},
			{
				ResultID:     "r2",
				ScanID:       "scan-100",
				ParentPath:   `C:\Users\Test`,
				Path:         `C:\Users\Test\Downloads`,
				Name:         "Downloads",
				SizeBytes:    2048,
				FileCount:    3,
				HasGitMarker: true,
				Extensions:   map[string]int64{".zip": 2048},
				ScanStatus:   StatusIncomplete,
			},
		},
		LargestFiles: []LargeFileEntry{
			{
				FileID:    "lf1",
				ScanID:    "scan-100",
				Path:      `C:\Users\Test\Downloads\archive.zip`,
				Name:      "archive.zip",
				SizeBytes: 2048,
				Extension: ".zip",
			},
		},
		FilesScanned:      3,
		DirsScanned:       2,
		TotalBytes:        2048,
		InaccessibleCount: 1,
		DurationMs:        120,
	}

	require.NoError(t, store.SaveWalkResult("scan-100", walkRes))
	sess.Status = SessionCompleted
	sess.FilesScanned = 3
	sess.DirsScanned = 2
	sess.TotalBytes = 2048
	sess.InaccessibleCount = 1
	sess.ScanDurationMs = 120
	require.NoError(t, store.CompleteSession(sess))

	summary, err := store.GetLatestSummary(`C:\`)
	require.NoError(t, err)
	require.NotNil(t, summary)
	assert.Equal(t, SessionCompleted, summary.Session.Status)
	require.Len(t, summary.RootNodes, 1)
	require.Len(t, summary.LargestFiles, 1)
	assert.Equal(t, "archive.zip", summary.LargestFiles[0].Name)

	children, err := store.GetChildren("scan-100", `C:\Users\Test`, "down", 1024, "incomplete")
	require.NoError(t, err)
	require.Len(t, children, 1)
	assert.True(t, children[0].HasGitMarker)
	assert.Equal(t, StatusIncomplete, children[0].ScanStatus)
}
