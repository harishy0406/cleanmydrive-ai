package scanner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
)

// EventEmitter abstracts Wails runtime.EventsEmit for testability.
type EventEmitter func(eventName string, data ...any)

// Service manages scan lifecycle, concurrency, cancellation, and persistence.
type Service struct {
	os     platform.OSAdapter
	store  *Store
	walker *Walker
	cfg    *config.Manager
	log    *slog.Logger
	emit   EventEmitter

	mu         sync.Mutex
	activeID   string
	cancelFunc context.CancelFunc
}

// NewService constructs a scanner Service.
func NewService(
	osAdapter platform.OSAdapter,
	db *database.DB,
	cfg *config.Manager,
	log *slog.Logger,
	emit EventEmitter,
) *Service {
	return &Service{
		os:     osAdapter,
		store:  NewStore(db),
		walker: NewWalker(osAdapter),
		cfg:    cfg,
		log:    log,
		emit:   emit,
	}
}

// StartScan launches an asynchronous scan in the background and returns its scan_id.
func (s *Service) StartScan(mode ScanMode, targetPath string) (string, error) {
	s.mu.Lock()
	if s.activeID != "" {
		s.mu.Unlock()
		return "", fmt.Errorf("a scan (%s) is already in progress", s.activeID)
	}

	roots, displayTarget, err := s.resolveTargets(mode, targetPath)
	if err != nil {
		s.mu.Unlock()
		return "", err
	}

	scanID := newScanID()
	ctx, cancel := context.WithCancel(context.Background())
	s.activeID = scanID
	s.cancelFunc = cancel
	s.mu.Unlock()

	session := ScanSession{
		ScanID:    scanID,
		DrivePath: displayTarget,
		ScanMode:  mode,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
		Status:    SessionRunning,
	}
	if err := s.store.CreateSession(session); err != nil {
		s.clearActive(scanID)
		cancel()
		return "", err
	}

	cfg := s.cfg.Get()
	go s.runScan(ctx, session, roots, cfg)

	return scanID, nil
}

// CancelScan cancels the currently running scan if one is active.
func (s *Service) CancelScan() error {
	s.mu.Lock()
	cancel := s.cancelFunc
	active := s.activeID
	s.mu.Unlock()

	if active == "" || cancel == nil {
		return nil
	}
	if s.log != nil {
		s.log.Info("cancelling active scan", "scan_id", active)
	}
	cancel()
	return nil
}

// IsScanning returns true if a scan is currently running.
func (s *Service) IsScanning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeID != ""
}

// GetLatestSummary returns the most recent completed or cancelled scan summary.
func (s *Service) GetLatestSummary(drivePath string) (*ScanSummary, error) {
	return s.store.GetLatestSummary(drivePath)
}

// GetChildren returns direct child directories for drill-down browsing.
func (s *Service) GetChildren(scanID, parentPath, search string, minSizeBytes int64, statusFilter string) ([]DirNode, error) {
	return s.store.GetChildren(scanID, parentPath, search, minSizeBytes, statusFilter)
}

// GetSessions returns recent scan sessions.
func (s *Service) GetSessions(limit int) ([]ScanSession, error) {
	return s.store.ListSessions(limit)
}

func (s *Service) runScan(ctx context.Context, session ScanSession, roots []string, cfg config.Config) {
	defer s.clearActive(session.ScanID)

	if s.log != nil {
		s.log.Info("scan started", "scan_id", session.ScanID, "mode", session.ScanMode, "target", session.DrivePath)
	}

	res, err := s.walker.Walk(ctx, WalkOptions{
		ScanID:        session.ScanID,
		Roots:         roots,
		Exclusions:    cfg.ScanExclusions,
		Concurrency:   cfg.ScanConcurrency,
		MaxLargeFiles: 50,
		ProgressEvery: 120 * time.Millisecond,
		OnProgress: func(p ScanProgress) {
			if s.emit != nil {
				s.emit("scan:progress", p)
			}
		},
	})

	if err != nil {
		session.Status = SessionFailed
		session.ErrorMessage = err.Error()
		session.CompletedAt = time.Now().UTC().Format(time.RFC3339)
		_ = s.store.CompleteSession(session)
		if s.emit != nil {
			s.emit("scan:error", map[string]string{
				"scan_id": session.ScanID,
				"error":   err.Error(),
			})
		}
		return
	}

	if saveErr := s.store.SaveWalkResult(session.ScanID, res); saveErr != nil {
		session.Status = SessionFailed
		session.ErrorMessage = saveErr.Error()
		session.CompletedAt = time.Now().UTC().Format(time.RFC3339)
		_ = s.store.CompleteSession(session)
		if s.emit != nil {
			s.emit("scan:error", map[string]string{
				"scan_id": session.ScanID,
				"error":   saveErr.Error(),
			})
		}
		return
	}

	session.Status = SessionCompleted
	if res.Cancelled {
		session.Status = SessionCancelled
	}
	session.CompletedAt = time.Now().UTC().Format(time.RFC3339)
	session.ScanDurationMs = res.DurationMs
	session.FilesScanned = res.FilesScanned
	session.DirsScanned = res.DirsScanned
	session.InaccessibleCount = res.InaccessibleCount
	session.TotalBytes = res.TotalBytes

	_ = s.store.CompleteSession(session)

	summary, sumErr := s.store.BuildSummary(session)
	if sumErr != nil && s.log != nil {
		s.log.Warn("failed to build scan summary", "error", sumErr)
	}

	if s.log != nil {
		s.log.Info("scan finished", "scan_id", session.ScanID, "status", session.Status, "files", session.FilesScanned, "bytes", session.TotalBytes)
	}

	if s.emit != nil {
		s.emit("scan:complete", summary)
	}
}

func (s *Service) resolveTargets(mode ScanMode, targetPath string) ([]string, string, error) {
	switch mode {
	case ScanModeQuick:
		dirs, err := s.os.GetUserDirectories()
		if err != nil {
			return nil, "", fmt.Errorf("resolve user directories: %w", err)
		}
		candidates := []string{
			dirs.LocalAppData,
			dirs.AppData,
			dirs.Temp,
			dirs.Downloads,
			dirs.Documents,
			dirs.Desktop,
			dirs.Pictures,
			dirs.Videos,
		}
		roots := cleanRoots(candidates)
		if len(roots) == 0 {
			return nil, "", fmt.Errorf("no accessible user directories found for quick scan")
		}
		return roots, "Quick Scan (User Directories)", nil

	case ScanModeFull, ScanModeCustom:
		cleaned := filepath.Clean(targetPath)
		if cleaned == "" || cleaned == "." {
			return nil, "", fmt.Errorf("target path is required for %s scan", mode)
		}
		return []string{cleaned}, cleaned, nil

	default:
		return nil, "", fmt.Errorf("unsupported scan mode %q", mode)
	}
}

func (s *Service) clearActive(scanID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeID == scanID {
		s.activeID = ""
		s.cancelFunc = nil
	}
}

func newScanID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "scan_" + hex.EncodeToString(b)
}
