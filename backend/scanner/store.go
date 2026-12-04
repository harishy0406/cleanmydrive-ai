package scanner

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/database"
)

const insertBatchSize = 500

// Store persists and queries scan sessions, directory nodes, and largest files in SQLite.
type Store struct {
	db *database.DB
}

// NewStore creates a Store backed by the application SQLite database.
func NewStore(db *database.DB) *Store {
	return &Store{db: db}
}

// CreateSession inserts a new running scan session.
func (s *Store) CreateSession(session ScanSession) error {
	_, err := s.db.SQL().Exec(`
		INSERT INTO scan_sessions (
			scan_id, drive_path, scan_mode, started_at, status
		) VALUES (?, ?, ?, ?, ?)
	`,
		session.ScanID,
		session.DrivePath,
		string(session.ScanMode),
		session.StartedAt,
		string(session.Status),
	)
	if err != nil {
		return fmt.Errorf("create scan session: %w", err)
	}
	return nil
}

// CompleteSession updates a scan session's final status and summary metrics.
func (s *Store) CompleteSession(session ScanSession) error {
	completedAt := session.CompletedAt
	if completedAt == "" {
		completedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := s.db.SQL().Exec(`
		UPDATE scan_sessions
		SET completed_at = ?,
			status = ?,
			scan_duration_ms = ?,
			files_scanned = ?,
			dirs_scanned = ?,
			inaccessible_count = ?,
			total_bytes = ?,
			error_message = ?
		WHERE scan_id = ?
	`,
		completedAt,
		string(session.Status),
		session.ScanDurationMs,
		session.FilesScanned,
		session.DirsScanned,
		session.InaccessibleCount,
		session.TotalBytes,
		session.ErrorMessage,
		session.ScanID,
	)
	if err != nil {
		return fmt.Errorf("complete scan session: %w", err)
	}
	return nil
}

// SaveWalkResult persists directory nodes in batches and stores largest files.
func (s *Store) SaveWalkResult(scanID string, res WalkResult) error {
	for start := 0; start < len(res.Nodes); start += insertBatchSize {
		end := start + insertBatchSize
		if end > len(res.Nodes) {
			end = len(res.Nodes)
		}
		if err := s.insertNodeBatch(scanID, res.Nodes[start:end]); err != nil {
			return err
		}
	}

	if len(res.LargestFiles) > 0 {
		if err := s.insertLargeFiles(scanID, res.LargestFiles); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) insertNodeBatch(scanID string, nodes []DirNode) error {
	tx, err := s.db.SQL().Begin()
	if err != nil {
		return fmt.Errorf("begin node batch tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO scan_results (
			result_id, scan_id, parent_path, path, size_bytes,
			file_count, dir_count, last_modified, extensions_json,
			scan_status, category, rule_id, risk_tier, evidence_score,
			empty_dirs_count, has_git_marker, is_reparse_point
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare node insert: %w", err)
	}
	defer stmt.Close()

	for _, n := range nodes {
		extJSON, _ := json.Marshal(n.Extensions)
		gitInt := 0
		if n.HasGitMarker {
			gitInt = 1
		}
		rpInt := 0
		if n.IsReparsePoint {
			rpInt = 1
		}
		if _, err := stmt.Exec(
			n.ResultID,
			scanID,
			n.ParentPath,
			n.Path,
			n.SizeBytes,
			n.FileCount,
			n.DirCount,
			n.LastModified,
			string(extJSON),
			string(n.ScanStatus),
			n.Category,
			n.RuleID,
			n.RiskTier,
			n.EvidenceScore,
			n.EmptyDirsCount,
			gitInt,
			rpInt,
		); err != nil {
			return fmt.Errorf("insert node %s: %w", n.Path, err)
		}
	}
	return tx.Commit()
}

func (s *Store) insertLargeFiles(scanID string, files []LargeFileEntry) error {
	tx, err := s.db.SQL().Begin()
	if err != nil {
		return fmt.Errorf("begin large files tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO scan_large_files (
			file_id, scan_id, path, name, size_bytes, extension, last_modified
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, f := range files {
		if _, err := stmt.Exec(
			f.FileID,
			scanID,
			f.Path,
			f.Name,
			f.SizeBytes,
			f.Extension,
			f.LastModified,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListSessions returns the most recent scan sessions.
func (s *Store) ListSessions(limit int) ([]ScanSession, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.SQL().Query(`
		SELECT scan_id, drive_path, scan_mode, started_at, COALESCE(completed_at, ''),
		       status, scan_duration_ms, files_scanned, dirs_scanned, inaccessible_count,
		       total_bytes, error_message
		FROM scan_sessions
		ORDER BY started_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []ScanSession
	for rows.Next() {
		var sess ScanSession
		if err := rows.Scan(
			&sess.ScanID,
			&sess.DrivePath,
			&sess.ScanMode,
			&sess.StartedAt,
			&sess.CompletedAt,
			&sess.Status,
			&sess.ScanDurationMs,
			&sess.FilesScanned,
			&sess.DirsScanned,
			&sess.InaccessibleCount,
			&sess.TotalBytes,
			&sess.ErrorMessage,
		); err != nil {
			return nil, err
		}
		sessions = append(sessions, sess)
	}
	return sessions, rows.Err()
}

// GetLatestSummary returns the full ScanSummary for the most recent finished (or cancelled) session.
// If drivePath is non-empty, filters by that drive/target path.
func (s *Store) GetLatestSummary(drivePath string) (*ScanSummary, error) {
	var row *sql.Row
	if strings.TrimSpace(drivePath) != "" {
		row = s.db.SQL().QueryRow(`
			SELECT scan_id, drive_path, scan_mode, started_at, COALESCE(completed_at, ''),
			       status, scan_duration_ms, files_scanned, dirs_scanned, inaccessible_count,
			       total_bytes, error_message
			FROM scan_sessions
			WHERE drive_path = ? AND status != 'running'
			ORDER BY started_at DESC
			LIMIT 1
		`, drivePath)
	} else {
		row = s.db.SQL().QueryRow(`
			SELECT scan_id, drive_path, scan_mode, started_at, COALESCE(completed_at, ''),
			       status, scan_duration_ms, files_scanned, dirs_scanned, inaccessible_count,
			       total_bytes, error_message
			FROM scan_sessions
			WHERE status != 'running'
			ORDER BY started_at DESC
			LIMIT 1
		`)
	}

	var sess ScanSession
	if err := row.Scan(
		&sess.ScanID,
		&sess.DrivePath,
		&sess.ScanMode,
		&sess.StartedAt,
		&sess.CompletedAt,
		&sess.Status,
		&sess.ScanDurationMs,
		&sess.FilesScanned,
		&sess.DirsScanned,
		&sess.InaccessibleCount,
		&sess.TotalBytes,
		&sess.ErrorMessage,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return s.BuildSummary(sess)
}

// BuildSummary loads root nodes, top folders, largest files, and extension breakdown for a session.
func (s *Store) BuildSummary(sess ScanSession) (*ScanSummary, error) {
	roots, err := s.GetChildren(sess.ScanID, "", "", 0, "")
	if err != nil {
		return nil, err
	}
	topFolders, err := s.GetTopFolders(sess.ScanID, 25)
	if err != nil {
		return nil, err
	}
	largestFiles, err := s.GetLargestFiles(sess.ScanID, 30)
	if err != nil {
		return nil, err
	}

	extTotals := aggregateRootExtensions(roots)

	return &ScanSummary{
		Session:         sess,
		RootNodes:       roots,
		TopFolders:      topFolders,
		LargestFiles:    largestFiles,
		ExtensionTotals: extTotals,
	}, nil
}

// GetChildren returns direct child directories of parentPath (or roots when parentPath == "").
func (s *Store) GetChildren(scanID, parentPath, search string, minSizeBytes int64, statusFilter string) ([]DirNode, error) {
	query := `
		SELECT result_id, scan_id, parent_path, path, size_bytes, file_count, dir_count,
		       last_modified, extensions_json, scan_status, category, rule_id, risk_tier,
		       evidence_score, empty_dirs_count, has_git_marker, is_reparse_point
		FROM scan_results
		WHERE scan_id = ? AND LOWER(parent_path) = LOWER(?)
	`
	args := []any{scanID, parentPath}

	if minSizeBytes > 0 {
		query += ` AND size_bytes >= ?`
		args = append(args, minSizeBytes)
	}
	if strings.TrimSpace(statusFilter) != "" {
		query += ` AND scan_status = ?`
		args = append(args, statusFilter)
	}
	if strings.TrimSpace(search) != "" {
		query += ` AND LOWER(path) LIKE ?`
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(search))+"%")
	}

	query += ` ORDER BY size_bytes DESC LIMIT 500`
	return s.queryNodes(query, args...)
}

// GetTopFolders returns the largest directories across the entire scan.
func (s *Store) GetTopFolders(scanID string, limit int) ([]DirNode, error) {
	if limit <= 0 {
		limit = 25
	}
	return s.queryNodes(`
		SELECT result_id, scan_id, parent_path, path, size_bytes, file_count, dir_count,
		       last_modified, extensions_json, scan_status, category, rule_id, risk_tier,
		       evidence_score, empty_dirs_count, has_git_marker, is_reparse_point
		FROM scan_results
		WHERE scan_id = ?
		ORDER BY size_bytes DESC
		LIMIT ?
	`, scanID, limit)
}

// GetLargestFiles returns the largest individual files recorded for a scan.
func (s *Store) GetLargestFiles(scanID string, limit int) ([]LargeFileEntry, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.SQL().Query(`
		SELECT file_id, scan_id, path, name, size_bytes, extension, last_modified
		FROM scan_large_files
		WHERE scan_id = ?
		ORDER BY size_bytes DESC
		LIMIT ?
	`, scanID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LargeFileEntry
	for rows.Next() {
		var f LargeFileEntry
		if err := rows.Scan(&f.FileID, &f.ScanID, &f.Path, &f.Name, &f.SizeBytes, &f.Extension, &f.LastModified); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) queryNodes(query string, args ...any) ([]DirNode, error) {
	rows, err := s.db.SQL().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []DirNode
	for rows.Next() {
		var (
			n       DirNode
			extJSON string
			gitInt  int
			rpInt   int
		)
		if err := rows.Scan(
			&n.ResultID,
			&n.ScanID,
			&n.ParentPath,
			&n.Path,
			&n.SizeBytes,
			&n.FileCount,
			&n.DirCount,
			&n.LastModified,
			&extJSON,
			&n.ScanStatus,
			&n.Category,
			&n.RuleID,
			&n.RiskTier,
			&n.EvidenceScore,
			&n.EmptyDirsCount,
			&gitInt,
			&rpInt,
		); err != nil {
			return nil, err
		}
		n.Name = dirDisplayName(n.Path)
		n.HasGitMarker = gitInt == 1
		n.IsReparsePoint = rpInt == 1
		n.Extensions = make(map[string]int64)
		if extJSON != "" {
			_ = json.Unmarshal([]byte(extJSON), &n.Extensions)
		}
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}

func aggregateRootExtensions(roots []DirNode) []ExtensionStat {
	totals := make(map[string]int64)
	for _, r := range roots {
		for ext, sz := range r.Extensions {
			totals[ext] += sz
		}
	}
	out := make([]ExtensionStat, 0, len(totals))
	for ext, sz := range totals {
		out = append(out, ExtensionStat{Extension: ext, SizeBytes: sz})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].SizeBytes > out[j].SizeBytes
	})
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}
