package cleanup

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"cleanmydrive-ai/backend/config"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/quarantine"
	"cleanmydrive-ai/backend/rules"
	"cleanmydrive-ai/backend/safety"
)

// PreviewItem describes one approved target in a dry-run preview.
type PreviewItem struct {
	MatchID       string                `json:"match_id"`
	RuleID        string                `json:"rule_id"`
	RuleName      string                `json:"rule_name"`
	AppName       string                `json:"app_name"`
	Path          string                `json:"path"`
	SizeBytes     int64                 `json:"size_bytes"`
	Method        rules.CleanupMethod   `json:"method"`
	RiskTier      rules.RiskTier        `json:"risk_tier"`
	Evidence      safety.EvidenceReport `json:"evidence"`
	Locked        bool                  `json:"locked"`
	Warnings      []string              `json:"warnings"`
}

// CleanupPreview is the mandatory dry-run summary presented before execution (FR-009).
type CleanupPreview struct {
	Items             []PreviewItem        `json:"items"`
	BlockedItems      []safety.BlockedItem `json:"blocked_items"`
	TotalSizeBytes    int64                `json:"total_size_bytes"`
	ApprovedCount     int                  `json:"approved_count"`
	BlockedCount      int                  `json:"blocked_count"`
	LockedCount       int                  `json:"locked_count"`
}

// HistoryRecord represents one row in cleanup_history.
type HistoryRecord struct {
	CleanupID      string `json:"cleanup_id"`
	BatchID        string `json:"batch_id"`
	OperationType  string `json:"operation_type"`
	OriginalPath   string `json:"original_path"`
	QuarantinePath string `json:"quarantine_path"`
	TargetSize     int64  `json:"target_size"`
	CleanupStatus  string `json:"cleanup_status"` // success | skipped_locked | skipped_protected | failed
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

// Execute re-validates every target, performs Recycle Bin or Quarantine cleanup, and writes audit records.
func (e *Executor) Execute(candidates []rules.RuleMatch) (ExecutionReport, error) {
	batchID := newID("batch")
	report := ExecutionReport{BatchID: batchID}

	filtered, err := e.safety.FilterApproved(candidates)
	if err != nil {
		return ExecutionReport{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)

	// Record any blocked protected items cleanly in the audit log.
	for _, b := range filtered.Blocked {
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
		e.persistRecord(rec, "")
	}

	for _, m := range filtered.Approved {
		cleanupID := newID("cln")
		rec := HistoryRecord{
			CleanupID:     cleanupID,
			BatchID:       batchID,
			OperationType: string(m.CleanupMethod),
			OriginalPath:  m.Path,
			TargetSize:    m.SizeBytes,
			RuleID:        m.RuleID,
			RiskTier:      string(m.RiskTier),
			Timestamp:     now,
		}

		// Re-check file locks immediately before execution (FR-010).
		if safety.HasActiveFileLock(m.Path) {
			rec.CleanupStatus = "skipped_locked"
			rec.ErrorMessage = "file or folder is locked by an active process"
			report.SkippedCount++
			report.Records = append(report.Records, rec)
			e.persistRecord(rec, m.AppName)
			continue
		}

		var execErr error
		switch m.CleanupMethod {
		case rules.MethodRecycleBin:
			execErr = e.os.MoveToRecycleBin(m.Path)
		case rules.MethodSpecialized:
			// Specialized elevated handlers are guided in Phase 6; never run shell commands here.
			rec.CleanupStatus = "skipped_protected"
			rec.ErrorMessage = "specialized action requires guided workflow"
			report.SkippedCount++
			report.Records = append(report.Records, rec)
			e.persistRecord(rec, m.AppName)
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
		e.persistRecord(rec, m.AppName)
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
	return report, nil
}

// GetHistory returns recent cleanup audit records ordered newest-first.
func (e *Executor) GetHistory(limit int) ([]HistoryRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := e.db.SQL().Query(`
		SELECT cleanup_id, batch_id, operation_type, original_path, quarantine_path,
		       target_size, cleanup_status, rule_id, risk_tier, error_message,
		       COALESCE(restored_at, ''), timestamp
		FROM cleanup_history
		ORDER BY timestamp DESC
		LIMIT ?
	`, limit)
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

func (e *Executor) persistRecord(rec HistoryRecord, appName string) {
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

	// Record outcome into Personal Storage Memory (Idea 10).
	_, _ = e.db.SQL().Exec(`
		INSERT INTO storage_memory_events (
			event_id, event_type, target_path, category, app_name, outcome, bytes_affected, notes, created_at
		) VALUES (?, 'cleanup', ?, '', ?, ?, ?, ?, ?)
	`,
		newID("mem"),
		rec.OriginalPath,
		appName,
		rec.CleanupStatus,
		rec.TargetSize,
		rec.ErrorMessage,
		rec.Timestamp,
	)
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
