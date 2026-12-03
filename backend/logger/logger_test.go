package logger

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggerWritesToFileAndRotates(t *testing.T) {
	logDir := t.TempDir()
	logPath := filepath.Join(logDir, "app.log")

	// Pre-create an oversized log file to verify rotation on initialization.
	oversized := make([]byte, maxLogFileBytes+10)
	for i := range oversized {
		oversized[i] = 'a'
	}
	require.NoError(t, os.WriteFile(logPath, oversized, 0o600))

	l, err := New(logDir, slog.LevelInfo)
	require.NoError(t, err)

	l.Slog().Info("hello cleanmydrive", "phase", 1)
	require.NoError(t, l.Close())

	assert.FileExists(t, logPath+".1")
	content, err := os.ReadFile(logPath)
	require.NoError(t, err)
	assert.Contains(t, string(content), "hello cleanmydrive")
}
