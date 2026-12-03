package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

const maxLogFileBytes = 5 * 1024 * 1024 // 5 MiB

// Logger wraps a structured slog.Logger backed by a rotated local log file.
type Logger struct {
	mu      sync.Mutex
	file    *os.File
	logPath string
	slog    *slog.Logger
}

// ResolveAppDataDir returns the base application data directory under LocalAppData
// (or os.UserConfigDir as a cross-platform fallback).
func ResolveAppDataDir() (string, error) {
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		return filepath.Join(localAppData, "CleanMyDriveAI"), nil
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(cfgDir, "CleanMyDriveAI"), nil
}

// New initializes a structured logger writing to <logDir>/app.log.
// If app.log exceeds maxLogFileBytes, it rotates the previous file to app.log.1.
func New(logDir string, level slog.Level) (*Logger, error) {
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}

	logPath := filepath.Join(logDir, "app.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() >= maxLogFileBytes {
		backupPath := logPath + ".1"
		_ = os.Remove(backupPath)
		_ = os.Rename(logPath, backupPath)
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}

	writer := io.MultiWriter(os.Stdout, f)
	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: level,
	})

	return &Logger{
		file:    f,
		logPath: logPath,
		slog:    slog.New(handler),
	}, nil
}

// Slog returns the underlying slog.Logger instance.
func (l *Logger) Slog() *slog.Logger {
	return l.slog
}

// LogPath returns the active log file path.
func (l *Logger) LogPath() string {
	return l.logPath
}

// Close flushes and closes the underlying log file.
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}
