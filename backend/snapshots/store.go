package snapshots

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/database"
)

// SnapshotNode captures a folder's size inside a point-in-time snapshot.
type SnapshotNode struct {
	Path      string `json:"path"`
	SizeBytes int64  `json:"size_bytes"`
	Category  string `json:"category"`
}

// Snapshot represents a point-in-time drive & folder storage record.
type Snapshot struct {
	SnapshotID     string `json:"snapshot_id"`
	DriveID        string `json:"drive_id"`
	ScanID         string `json:"scan_id"`
	TotalUsedBytes int64  `json:"total_used_bytes"`
	TotalFreeBytes int64  `json:"total_free_bytes"`
	IsIncomplete   bool   `json:"is_incomplete"`
	CreatedAt      string `json:"created_at"`
}

// FolderDelta represents storage size change for a single folder between two snapshots.
type FolderDelta struct {
	Path           string `json:"path"`
	Category       string `json:"category"`
	BaselineBytes  int64  `json:"baseline_bytes"`
	CurrentBytes   int64  `json:"current_bytes"`
	DeltaBytes     int64  `json:"delta_bytes"`
	IsNew          bool   `json:"is_new"`
}

// Comparison summarizes historical growth across a requested window (previous | 24h | 7d | 30d).
type Comparison struct {
	DriveID            string        `json:"drive_id"`
	Window             string        `json:"window"`
	BaselineSnapshot   *Snapshot     `json:"baseline_snapshot"`
	CurrentSnapshot    *Snapshot     `json:"current_snapshot"`
	BaselineIncomplete bool          `json:"baseline_incomplete"`
	TotalUsedDelta     int64         `json:"total_used_delta"`
	WindowDays         float64       `json:"window_days"`
	TopGrowing         []FolderDelta `json:"top_growing"`
	TopShrinking       []FolderDelta `json:"top_shrinking"`
	Insight            string        `json:"insight"`
}

// Store persists and compares point-in-time storage snapshots in SQLite.
type Store struct {
	db *database.DB
}

// NewStore creates a snapshot Store.
func NewStore(db *database.DB) *Store {
	return &Store{db: db}
}

// CreateSnapshot persists a snapshot and up to 200 tracked folder nodes inside one transaction.
func (s *Store) CreateSnapshot(
	driveID, scanID string,
	totalUsed, totalFree int64,
	isIncomplete bool,
	nodes []SnapshotNode,
	createdAt time.Time,
) (Snapshot, error) {
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	snap := Snapshot{
		SnapshotID:     newID("snap"),
		DriveID:        driveID,
		ScanID:         scanID,
		TotalUsedBytes: totalUsed,
		TotalFreeBytes: totalFree,
		IsIncomplete:   isIncomplete,
		CreatedAt:      createdAt.UTC().Format(time.RFC3339),
	}

	tx, err := s.db.SQL().Begin()
	if err != nil {
		return Snapshot{}, err
	}
	defer func() { _ = tx.Rollback() }()

	incInt := 0
	if isIncomplete {
		incInt = 1
	}
	if _, err := tx.Exec(`
		INSERT INTO snapshots (
			snapshot_id, drive_id, scan_id, total_used_bytes, total_free_bytes, is_incomplete, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, snap.SnapshotID, snap.DriveID, snap.ScanID, snap.TotalUsedBytes, snap.TotalFreeBytes, incInt, snap.CreatedAt); err != nil {
		return Snapshot{}, fmt.Errorf("insert snapshot: %w", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO snapshot_nodes (node_id, snapshot_id, path, size_bytes, category)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return Snapshot{}, err
	}
	defer stmt.Close()

	limit := len(nodes)
	if limit > 200 {
		limit = 200
	}
	for i := 0; i < limit; i++ {
		n := nodes[i]
		if _, err := stmt.Exec(newID("sn"), snap.SnapshotID, n.Path, n.SizeBytes, n.Category); err != nil {
			return Snapshot{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

// ListSnapshots returns recent snapshots for a drive (or all drives when driveID == "").
func (s *Store) ListSnapshots(driveID string, limit int) ([]Snapshot, error) {
	if limit <= 0 {
		limit = 30
	}
	query := `
		SELECT snapshot_id, drive_id, scan_id, total_used_bytes, total_free_bytes, is_incomplete, created_at
		FROM snapshots
	`
	var args []any
	if strings.TrimSpace(driveID) != "" {
		query += ` WHERE drive_id = ?`
		args = append(args, driveID)
	}
	query += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.SQL().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Snapshot
	for rows.Next() {
		var sp Snapshot
		var incInt int
		if err := rows.Scan(
			&sp.SnapshotID,
			&sp.DriveID,
			&sp.ScanID,
			&sp.TotalUsedBytes,
			&sp.TotalFreeBytes,
			&incInt,
			&sp.CreatedAt,
		); err != nil {
			return nil, err
		}
		sp.IsIncomplete = incInt == 1
		out = append(out, sp)
	}
	return out, rows.Err()
}

// Compare compares the latest snapshot for driveID against a historical window (previous | 24h | 7d | 30d).
func (s *Store) Compare(driveID, window string) (Comparison, error) {
	snaps, err := s.ListSnapshots(driveID, 100)
	if err != nil {
		return Comparison{}, err
	}
	comp := Comparison{DriveID: driveID, Window: window}
	if len(snaps) == 0 {
		comp.Insight = "No snapshots recorded yet. Run a scan to establish a baseline."
		return comp, nil
	}

	cur := snaps[0]
	comp.CurrentSnapshot = &cur
	if len(snaps) < 2 {
		comp.Insight = "Only one snapshot exists so far. Run another scan later to track changes."
		return comp, nil
	}

	base := pickBaseline(snaps, window)
	comp.BaselineSnapshot = &base
	comp.BaselineIncomplete = base.IsIncomplete || cur.IsIncomplete
	comp.TotalUsedDelta = cur.TotalUsedBytes - base.TotalUsedBytes

	curTime, _ := time.Parse(time.RFC3339, cur.CreatedAt)
	baseTime, _ := time.Parse(time.RFC3339, base.CreatedAt)
	if !curTime.IsZero() && !baseTime.IsZero() {
		comp.WindowDays = curTime.Sub(baseTime).Hours() / 24.0
	}
	if comp.WindowDays <= 0 {
		comp.WindowDays = 1
	}

	curNodes, err := s.loadNodes(cur.SnapshotID)
	if err != nil {
		return Comparison{}, err
	}
	baseNodes, err := s.loadNodes(base.SnapshotID)
	if err != nil {
		return Comparison{}, err
	}

	baseMap := make(map[string]SnapshotNode, len(baseNodes))
	for _, n := range baseNodes {
		baseMap[strings.ToLower(n.Path)] = n
	}

	var growing, shrinking []FolderDelta
	for _, cn := range curNodes {
		key := strings.ToLower(cn.Path)
		bn, existed := baseMap[key]
		delta := cn.SizeBytes - bn.SizeBytes
		if delta == 0 {
			continue
		}
		fd := FolderDelta{
			Path:          cn.Path,
			Category:      cn.Category,
			BaselineBytes: bn.SizeBytes,
			CurrentBytes:  cn.SizeBytes,
			DeltaBytes:    delta,
			IsNew:         !existed,
		}
		if delta > 0 {
			growing = append(growing, fd)
		} else {
			shrinking = append(shrinking, fd)
		}
	}

	sort.Slice(growing, func(i, j int) bool { return growing[i].DeltaBytes > growing[j].DeltaBytes })
	sort.Slice(shrinking, func(i, j int) bool { return shrinking[i].DeltaBytes < shrinking[j].DeltaBytes })

	if len(growing) > 15 {
		growing = growing[:15]
	}
	if len(shrinking) > 15 {
		shrinking = shrinking[:15]
	}
	comp.TopGrowing = growing
	comp.TopShrinking = shrinking

	if len(growing) > 0 {
		comp.Insight = fmt.Sprintf("%s grew by %s over the selected window.", growing[0].Path, fmtBytes(growing[0].DeltaBytes))
	} else if comp.TotalUsedDelta < 0 {
		comp.Insight = fmt.Sprintf("Drive usage decreased by %s since the baseline snapshot.", fmtBytes(-comp.TotalUsedDelta))
	} else {
		comp.Insight = "No significant folder growth detected between these snapshots."
	}
	if comp.BaselineIncomplete {
		comp.Insight += " (Note: one of the compared scans was incomplete.)"
	}

	return comp, nil
}

func (s *Store) loadNodes(snapshotID string) ([]SnapshotNode, error) {
	rows, err := s.db.SQL().Query(`
		SELECT path, size_bytes, category
		FROM snapshot_nodes
		WHERE snapshot_id = ?
	`, snapshotID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SnapshotNode
	for rows.Next() {
		var n SnapshotNode
		if err := rows.Scan(&n.Path, &n.SizeBytes, &n.Category); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func pickBaseline(snaps []Snapshot, window string) Snapshot {
	// snaps is sorted newest-first; snaps[0] is current.
	if window == "" || window == "previous" {
		return snaps[1]
	}

	curTime, err := time.Parse(time.RFC3339, snaps[0].CreatedAt)
	if err != nil {
		return snaps[1]
	}

	var targetDur time.Duration
	switch window {
	case "24h":
		targetDur = 24 * time.Hour
	case "7d":
		targetDur = 7 * 24 * time.Hour
	case "30d":
		targetDur = 30 * 24 * time.Hour
	default:
		return snaps[1]
	}

	targetTime := curTime.Add(-targetDur)
	best := snaps[1]
	bestDiff := absDuration(targetTime.Sub(mustParseTime(best.CreatedAt)))

	for i := 2; i < len(snaps); i++ {
		t := mustParseTime(snaps[i].CreatedAt)
		if t.IsZero() {
			continue
		}
		diff := absDuration(targetTime.Sub(t))
		if diff < bestDiff {
			best = snaps[i]
			bestDiff = diff
		}
	}
	return best
}

func mustParseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

func fmtBytes(b int64) string {
	if b <= 0 {
		return "0 B"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit && exp < 4; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGT"[exp])
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
