package quarantine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuarantineAndRestoreRoundTrip(t *testing.T) {
	base := t.TempDir()
	vaultDir := filepath.Join(base, "Quarantine")
	srcDir := filepath.Join(base, "AppCache")
	require.NoError(t, os.MkdirAll(srcDir, 0o755))
	filePath := filepath.Join(srcDir, "cache.bin")
	require.NoError(t, os.WriteFile(filePath, []byte("cached-bytes"), 0o600))

	mgr, err := NewManager(vaultDir, 14)
	require.NoError(t, err)

	man, err := mgr.Quarantine("cln_1", srcDir, 12)
	require.NoError(t, err)
	assert.NoDirExists(t, srcDir)
	assert.DirExists(t, man.StoredPath)

	restored, err := mgr.Restore("cln_1")
	require.NoError(t, err)
	assert.Equal(t, srcDir, restored.OriginalPath)
	assert.FileExists(t, filePath)
}
