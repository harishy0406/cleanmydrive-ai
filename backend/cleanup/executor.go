package cleanup

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/projects"
	"cleanmydrive-ai/backend/quarantine"
	"cleanmydrive-ai/backend/rules"
	"cleanmydrive-ai/backend/safety"
)

// PreviewItem describes one approved target in a dry-run preview.
type PreviewItem struct {
	MatchID   string                `json:"match_id"`
	RuleID    string                `json:"rule_id"`
	RuleName  string                `json:"rule_name"`
	AppName   string                `json:"app_name"`
	Path      string                `json:"path"`
	SizeBytes int64                 `json:"size_bytes"`
	Method    rules.CleanupMethod   `json:"method"`
	RiskTier  rules.RiskTier        `json:"risk_tier"`
	Evidence  safety.EvidenceReport `json:"evidence"`
	Locked    bool                  `json:"locked"`
	Warnings  []string              `json:"warnings"`
}

// CleanupPreview is the mandatory dry-run summary presented before execution (FR-009).
type CleanupPreview struct {
	Items          []PreviewItem        `json:"items"`
	BlockedItems   []safety.BlockedItem `json:"blocked_items"`
	TotalSizeBytes int64                `json:"total_size_bytes"`
	ApprovedCount  int                  `json:"approved_count"`
	BlockedCount   int                  `json:"blocked_count"`
	LockedCount    int                  `json:"locked_count"`
}

// HistoryRecord represents one row in cleanup_history.
type HistoryRecord struct {
	CleanupID      string `json:"cleanup_id"`
	BatchID        string `json:"batch_id"`
	OperationType  string `json:"operation_type"`
	OriginalPath   string `json:"original_path"`
	QuarantinePath string `json:"quarantine_path"`
	TargetSize     int64  `json:"target_size"`
	CleanupStatus  string `json:"cleanup_status"` // in_progress | success | skipped_locked | skipped_protected | failed
	RuleID         string `json:"rule_id"`
	RiskTier       string `json:"risk_tier"`
	ErrorMessage   string `json:"error_message"`
	RestoredAt     string `json:"restored_at"`
	Timestamp      string `json:"timestamp"`
	CanRestore     bool   `json:"can_restore"`
}

// ExecutionReport summarizes the outcome of a cleanup batch.
type ExecutionReport struct {
	BatchID        string          `json:"batch_id"`
	SucceededCount int             `json:"succeeded_count"`
	SkippedCount   int             `json:"skipped_count"`
	FailedCount    int             `json:"failed_count"`
	ReclaimedBytes int64           `json:"reclaimed_bytes"`
	Records        []HistoryRecord `json:"records"`
}

// Executor validates, previews, executes, and audits recoverable cleanup operations.
type Executor struct {
	os         platform.OSAdapter
	db         *database.DB
	cfg        *config.Manager
	safety     *safety.Engine
	quarantine *quarantine.Manager
	log        *slog.Logger
}

// NewExecutor constructs a Cleanup Executor.
func NewExecutor(
	osAdapter platform.OSAdapter,
	db *database.DB,
	cfg *config.Manager,
	safetyEngine *safety.Engine,
	quarantineMgr *quarantine.Manager,
	log *slog.Logger,
) *Executor {
	return &Executor{
		os:         osAdapter,
		db:         db,
		cfg:        cfg,
		safety:     safetyEngine,
		quarantine: quarantineMgr,
		log:        log,
	}
}

// RecoverInterrupted marks any orphaned 'in_progress' rows from a crash as failed (PRD §10.2).
func (e *Executor) RecoverInterrupted() (int64, error) {
	if e.db == nil {
		return 0, nil
	}
	res, err := e.db.SQL().Exec(`
		UPDATE cleanup_history
		SET cleanup_status = 'failed',
		    error_message = 'interrupted by unexpected application shutdown'
		WHERE cleanup_status = 'in_progress'
	`)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()
	if affected > 0 && e.log != nil {
		e.log.Warn("recovered interrupted cleanup records", "count", affected)
	}
	return affected, nil
}

// BuildPreview generates a deterministic Dry-Run Preview with Safety filtering and Evidence Scores.
func (e *Executor) BuildPreview(candidates []rules.RuleMatch) (CleanupPreview, error) {
	filtered, err := e.safety.FilterApproved(candidates)
	if err != nil {
		return CleanupPreview{}, err
	}

	preview := CleanupPreview{
		BlockedItems: filtered.Blocked,
		BlockedCount: len(filtered.Blocked),
	}

	for _, m := range filtered.Approved {
		locked := safety.HasActiveFileLock(m.Path)
		if locked {
			preview.LockedCount++
		} else {
			preview.TotalSizeBytes += m.SizeBytes
		}
		ev := safety.ComputeEvidenceScore(m, locked)
		method := m.CleanupMethod
		if method == "" {
			method = rules.MethodQuarantine
		}

		preview.Items = append(preview.Items, PreviewItem{
			MatchID:   m.MatchID,
			RuleID:    m.RuleID,
			RuleName:  m.RuleName,
			AppName:   m.AppName,
			Path:      m.Path,
			SizeBytes: m.SizeBytes,
			Method:    method,
			RiskTier:  m.RiskTier,
			Evidence:  ev,
			Locked:    locked,
			Warnings:  m.Warnings,
		})
	}
	preview.ApprovedCount = len(preview.Items)
	return preview, nil
}

// BuildProjectPreview validates regenerable project artifacts (node_modules, dist, target) for dry-run preview.
func (e *Executor) BuildProjectPreview(findings []projects.ProjectFinding) CleanupPreview {
	var preview CleanupPreview
	for _, p := range findings {
		for _, a := range p.Artifacts {
			safe, reason := e.safety.IsArtifactSafe(a.Path)
			if !safe {
				preview.BlockedItems = append(preview.BlockedItems, safety.BlockedItem{
					Path:   a.Path,
					RuleID: "project-artifact",
					Reason: reason,
				})
				preview.BlockedCount++
				continue
			}
			locked := safety.HasActiveFileLock(a.Path)
			if locked {
				preview.LockedCount++
			} else {
				preview.TotalSizeBytes += a.SizeBytes
			}
			synth := rules.RuleMatch{
				MatchID:             fmt.Sprintf("%s:%s", p.ProjectID, a.Name),
				RuleID:              "project-artifact",
				RuleName:            fmt.Sprintf("%s (%s)", p.Name, a.Name),
				AppName:             p.ProjectType,
				Path:                a.Path,
				SizeBytes:           a.SizeBytes,
				LastModified:        p.LastSourceEdit,
				CleanupMethod:       rules.MethodQuarantine,
				QuarantineSupported: true,
				RiskTier:            rules.RiskReview,
				Regenerable:         true,
			}
			ev := safety.ComputeEvidenceScore(synth, locked)
			preview.Items = append(preview.Items, PreviewItem{
				MatchID:   synth.MatchID,
				RuleID:    synth.RuleID,
				RuleName:  synth.RuleName,
				AppName:   synth.AppName,
				Path:      synth.Path,
				SizeBytes: synth.SizeBytes,
				Method:    rules.MethodQuarantine,
				RiskTier:  rules.RiskReview,
				Evidence:  ev,
				Locked:    locked,
				Warnings:  []string{"Source code and .git history remain strictly protected."},
			})
		}
	}
	preview.ApprovedCount = len(preview.Items)
	return preview
}

// Execute re-validates every target, runs Recycle Bin or Quarantine cleanup with crash-safe state transitions,
// and writes audit + memory records.
func (e *Executor) Execute(candidates []rules.RuleMatch) (ExecutionReport, error) {
	filtered, err := e.safety.FilterApproved(candidates)
	if err != nil {
		return ExecutionReport{}, err
	}
	return e.executeFiltered(filtered.Approved, filtered.Blocked), nil
}

// ExecuteProjectArtifacts safely quarantines validated regenerable artifacts from stale projects.
func (e *Executor) ExecuteProjectArtifacts(findings []projects.ProjectFinding) (ExecutionReport, error) {
	var approved []rules.RuleMatch
	var blocked []safety.BlockedItem

	for _, p := range findings {
		for _, a := range p.Artifacts {
			safe, reason := e.safety.IsArtifactSafe(a.Path)
			if !safe {
				blocked = append(blocked, safety.BlockedItem{
					Path:   a.Path,
					RuleID: "project-artifact",
					Reason: reason,
				})
				continue
			}
			approved = append(approved, rules.RuleMatch{
				MatchID:             fmt.Sprintf("%s:%s", p.ProjectID, a.Name),
				RuleID:              "project-artifact",
				RuleName:            fmt.Sprintf("%s (%s)", p.Name, a.Name),
				AppName:             p.ProjectType,
				Path:                a.Path,
				SizeBytes:           a.SizeBytes,
				CleanupMethod:       rules.MethodQuarantine,
				QuarantineSupported: true,
				RiskTier:            rules.RiskReview,
				Regenerable:         true,
			})
		}
	}

	return e.executeFiltered(approved, blocked), nil
}

func (e *Executor) executeFiltered(approved []rules.RuleMatch, blocked []safety.BlockedItem) ExecutionReport {
	batchID := newID("batch")
	report := ExecutionReport{BatchID: batchID}
	now := time.Now().UTC().Format(time.RFC3339)

	for _, b := range blocked {
		rec := HistoryRecord{
			CleanupID:     newID("cln"),
			BatchID:       batchID,
			OperationType: "blocked",
			OriginalPath:  b.Path,
			CleanupStatus: "skipped_protected",
			RuleID:        b.RuleID,
			RiskTier:      string(rules.RiskProtected),
			ErrorMessage:  b.Reason,
			Timestamp:     now,
		}
		report.SkippedCount++
		report.Records = append(report.Records, rec)
		e.insertRecord(rec)
		e.recordMemory(rec, "", "cleanup")
	}

	for _, m := range approved {
		cleanupID := newID("cln")
		rec := HistoryRecord{
			CleanupID:     cleanupID,
			BatchID:       batchID,
			OperationType: string(m.CleanupMethod),
			OriginalPath:  m.Path,
			TargetSize:    m.SizeBytes,
			CleanupStatus: "in_progress",
			RuleID:        m.RuleID,
			RiskTier:      string(m.RiskTier),
			Timestamp:     now,
		}
		// Persist in_progress first so an unexpected crash is detectable on next launch.
		e.insertRecord(rec)

		if safety.HasActiveFileLock(m.Path) {
			rec.CleanupStatus = "skipped_locked"
			rec.ErrorMessage = "file or folder is locked by an active process"
			report.SkippedCount++
			report.Records = append(report.Records, rec)
			e.updateRecordOutcome(rec)
			e.recordMemory(rec, m.AppName, "cleanup")
			continue
		}

		var execErr error
		switch m.CleanupMethod {
		case rules.MethodRecycleBin:
			execErr = e.os.MoveToRecycleBin(m.Path)
		case rules.MethodSpecialized:
			rec.CleanupStatus = "skipped_protected"
			rec.ErrorMessage = "specialized action requires guided workflow"
			report.SkippedCount++
			report.Records = append(report.Records, rec)
			e.updateRecordOutcome(rec)
			e.recordMemory(rec, m.AppName, "cleanup")
			continue
		default:
			if e.quarantine != nil && m.QuarantineSupported {
				man, qErr := e.quarantine.Quarantine(cleanupID, m.Path, m.SizeBytes)
				if qErr != nil {
					execErr = qErr
				} else {
					rec.QuarantinePath = man.StoredPath
					rec.OperationType = "quarantine"
					rec.CanRestore = true
				}
			} else {
				rec.OperationType = "recycle_bin"
				execErr = e.os.MoveToRecycleBin(m.Path)
			}
		}

		if execErr != nil {
			rec.CleanupStatus = "failed"
			rec.ErrorMessage = execErr.Error()
			report.FailedCount++
		} else {
			rec.CleanupStatus = "success"
			report.SucceededCount++
			report.ReclaimedBytes += m.SizeBytes
		}

		report.Records = append(report.Records, rec)
		e.updateRecordOutcome(rec)
		e.recordMemory(rec, m.AppName, "cleanup")
	}

	if e.log != nil {
		e.log.Info("cleanup batch completed",
			"batch_id", batchID,
			"succeeded", report.SucceededCount,
			"skipped", report.SkippedCount,
			"failed", report.FailedCount,
			"reclaimed_bytes", report.ReclaimedBytes,
		)
	}
	return report
}

// RecordUserRejection logs dismissed/cancelled suggestions into Personal Storage Memory (Idea 10).
func (e *Executor) RecordUserRejection(matches []rules.RuleMatch, reason string) error {
	if e.db == nil {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, m := range matches {
		_, err := e.db.SQL().Exec(`
			INSERT INTO storage_memory_events (
				event_id, event_type, target_path, category, app_name, outcome, bytes_affected, notes, created_at
			) VALUES (?, 'user_rejected', ?, ?, ?, 'rejected', ?, ?, ?)
		`, newID("mem"), m.Path, string(m.Category), m.AppName, m.SizeBytes, reason, now)
		if err != nil {
			return err
		}
	}
	return nil
}

// GetHistory returns recent cleanup audit records ordered newest-first.
func (e *Executor) GetHistory(limit int) ([]HistoryRecord, error) {
	return e.GetHistoryFiltered(limit, "", "")
}

// GetHistoryFiltered returns cleanup audit rows filtered by status and/or path substring.
func (e *Executor) GetHistoryFiltered(limit int, statusFilter, search string) ([]HistoryRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT cleanup_id, batch_id, operation_type, original_path, quarantine_path,
		       target_size, cleanup_status, rule_id, risk_tier, error_message,
		       COALESCE(restored_at, ''), timestamp
		FROM cleanup_history
		WHERE 1=1
	`
	var args []any
	if s := strings.TrimSpace(statusFilter); s != "" {
		query += ` AND cleanup_status = ?`
		args = append(args, s)
	}
	if q := strings.TrimSpace(search); q != "" {
		query += ` AND (LOWER(original_path) LIKE ? OR LOWER(rule_id) LIKE ?)`
		like := "%" + strings.ToLower(q) + "%"
		args = append(args, like, like)
	}
	query += ` ORDER BY timestamp DESC LIMIT ?`
	args = append(args, limit)

	rows, err := e.db.SQL().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HistoryRecord
	for rows.Next() {
		var r HistoryRecord
		if err := rows.Scan(
			&r.CleanupID,
			&r.BatchID,
			&r.OperationType,
			&r.OriginalPath,
			&r.QuarantinePath,
			&r.TargetSize,
			&r.CleanupStatus,
			&r.RuleID,
			&r.RiskTier,
			&r.ErrorMessage,
			&r.RestoredAt,
			&r.Timestamp,
		); err != nil {
			return nil, err
		}
		r.CanRestore = r.OperationType == "quarantine" && r.CleanupStatus == "success" && r.RestoredAt == "" && r.QuarantinePath != ""
		out = append(out, r)
	}
	return out, rows.Err()
}

// RestoreQuarantined restores a quarantined item and updates cleanup_history.restored_at.
func (e *Executor) RestoreQuarantined(cleanupID string) error {
	if e.quarantine == nil {
		return fmt.Errorf("quarantine manager not initialized")
	}
	man, err := e.quarantine.Restore(cleanupID)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if e.db != nil {
		_, _ = e.db.SQL().Exec(`
			UPDATE cleanup_history SET restored_at = ? WHERE cleanup_id = ?
		`, now, cleanupID)
		_, _ = e.db.SQL().Exec(`
			INSERT INTO storage_memory_events (
				event_id, event_type, target_path, app_name, outcome, bytes_affected, notes, created_at
			) VALUES (?, 'quarantine_restore', ?, '', 'restored', ?, 'User restored item from quarantine', ?)
		`, newID("mem"), man.OriginalPath, man.SizeBytes, now)
	}
	return nil
}

// DeleteQuarantined permanently deletes a quarantined slot and clears its quarantine_path.
func (e *Executor) DeleteQuarantined(cleanupID string) error {
	if e.quarantine == nil {
		return fmt.Errorf("quarantine manager not initialized")
	}
	if err := e.quarantine.DeleteItem(cleanupID); err != nil {
		return err
	}
	if e.db != nil {
		_, _ = e.db.SQL().Exec(`
			UPDATE cleanup_history SET quarantine_path = '' WHERE cleanup_id = ?
		`, cleanupID)
	}
	return nil
}

func (e *Executor) insertRecord(rec HistoryRecord) {
	if e.db == nil {
		return
	}
	_, _ = e.db.SQL().Exec(`
		INSERT INTO cleanup_history (
			cleanup_id, batch_id, operation_type, original_path, quarantine_path,
			target_size, cleanup_status, rule_id, risk_tier, error_message, timestamp
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		rec.CleanupID,
		rec.BatchID,
		rec.OperationType,
		rec.OriginalPath,
		rec.QuarantinePath,
		rec.TargetSize,
		rec.CleanupStatus,
		rec.RuleID,
		rec.RiskTier,
		rec.ErrorMessage,
		rec.Timestamp,
	)
}

func (e *Executor) updateRecordOutcome(rec HistoryRecord) {
	if e.db == nil {
		return
	}
	_, _ = e.db.SQL().Exec(`
		UPDATE cleanup_history
		SET operation_type = ?,
		    quarantine_path = ?,
		    cleanup_status = ?,
		    error_message = ?
		WHERE cleanup_id = ?
	`, rec.OperationType, rec.QuarantinePath, rec.CleanupStatus, rec.ErrorMessage, rec.CleanupID)
}

func (e *Executor) recordMemory(rec HistoryRecord, appName, eventType string) {
	if e.db == nil {
		return
	}
	_, _ = e.db.SQL().Exec(`
		INSERT INTO storage_memory_events (
			event_id, event_type, target_path, category, app_name, outcome, bytes_affected, notes, created_at
		) VALUES (?, ?, ?, '', ?, ?, ?, ?, ?)
	`, newID("mem"), eventType, rec.OriginalPath, appName, rec.CleanupStatus, rec.TargetSize, rec.ErrorMessage, rec.Timestamp)
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
