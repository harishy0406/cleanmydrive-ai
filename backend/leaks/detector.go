package leaks

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/snapshots"
)

// SpaceLeak represents a continuously growing or regrowing storage consumer (Core Innovation 1).
type SpaceLeak struct {
	LeakID           string `json:"leak_id"`
	Path             string `json:"path"`
	Category         string `json:"category"`
	AppName          string `json:"app_name"`
	GrowthBytes      int64  `json:"growth_bytes"`
	GrowthRatePerDay int64  `json:"growth_rate_per_day"`
	WindowDays       int    `json:"window_days"`
	RegrowthCount    int    `json:"regrowth_count"`
	SuspectedProcess string `json:"suspected_process"`
	Explanation      string `json:"explanation"`
	DetectedAt       string `json:"detected_at"`
}

// Detector identifies persistent storage leaks by combining snapshot growth rates,
// post-cleanup regrowth history, and running process correlation.
type Detector struct {
	os    platform.OSAdapter
	db    *database.DB
	snaps *snapshots.Store
}

// NewDetector constructs a Space Leak Detective.
func NewDetector(osAdapter platform.OSAdapter, db *database.DB, snapStore *snapshots.Store) *Detector {
	return &Detector{os: osAdapter, db: db, snaps: snapStore}
}

// Analyze evaluates snapshot growth over windowDays (default 7) and persists detected leaks.
func (d *Detector) Analyze(driveID string, windowDays int) ([]SpaceLeak, error) {
	if windowDays <= 0 {
		windowDays = 7
	}
	window := "7d"
	if windowDays <= 1 {
		window = "24h"
	} else if windowDays >= 30 {
		window = "30d"
	}

	comp, err := d.snaps.Compare(driveID, window)
	if err != nil {
		return nil, err
	}
	if len(comp.TopGrowing) == 0 {
		return nil, nil
	}

	running := d.runningProcessMap()
	cleanupCounts := d.cleanupHistoryCounts()
	now := time.Now().UTC().Format(time.RFC3339)

	days := comp.WindowDays
	if days < 0.25 {
		days = 1
	}

	var leaks []SpaceLeak
	for _, fd := range comp.TopGrowing {
		ratePerDay := int64(float64(fd.DeltaBytes) / days)
		regrowth := cleanupCounts[strings.ToLower(fd.Path)]

		// Flag meaningful growth (>= 50 MB) or any post-cleanup regrowth.
		if fd.DeltaBytes < 50*1024*1024 && regrowth == 0 {
			continue
		}

		appName, suspectedProc := inferOwnerAndProcess(fd.Path, running)
		explanation := fmt.Sprintf("%s grew by %s (~%s/day).", fd.Path, fmtBytes(fd.DeltaBytes), fmtBytes(ratePerDay))
		if regrowth > 0 {
			explanation += fmt.Sprintf(" It was previously cleaned %d time(s) and grew back—consider a retention cap or relocation.", regrowth)
		}
		if suspectedProc != "" {
			explanation += fmt.Sprintf(" Active process %s may be writing here.", suspectedProc)
		}

		leaks = append(leaks, SpaceLeak{
			LeakID:           newID("leak"),
			Path:             fd.Path,
			Category:         fd.Category,
			AppName:          appName,
			GrowthBytes:      fd.DeltaBytes,
			GrowthRatePerDay: ratePerDay,
			WindowDays:       windowDays,
			RegrowthCount:    regrowth,
			SuspectedProcess: suspectedProc,
			Explanation:      explanation,
			DetectedAt:       now,
		})
	}

	sort.Slice(leaks, func(i, j int) bool {
		if leaks[i].RegrowthCount != leaks[j].RegrowthCount {
			return leaks[i].RegrowthCount > leaks[j].RegrowthCount
		}
		return leaks[i].GrowthRatePerDay > leaks[j].GrowthRatePerDay
	})

	if d.db != nil && len(leaks) > 0 {
		_ = d.persist(leaks)
	}
	return leaks, nil
}

// ListSaved returns the most recent persisted space leak records.
func (d *Detector) ListSaved(limit int) ([]SpaceLeak, error) {
	if d.db == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := d.db.SQL().Query(`
		SELECT leak_id, path, category, app_name, growth_bytes, growth_rate_per_day,
		       window_days, regrowth_count, suspected_process, explanation, detected_at
		FROM space_leaks
		ORDER BY detected_at DESC, growth_rate_per_day DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SpaceLeak
	for rows.Next() {
		var l SpaceLeak
		if err := rows.Scan(
			&l.LeakID, &l.Path, &l.Category, &l.AppName,
			&l.GrowthBytes, &l.GrowthRatePerDay, &l.WindowDays,
			&l.RegrowthCount, &l.SuspectedProcess, &l.Explanation, &l.DetectedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (d *Detector) persist(leaks []SpaceLeak) error {
	tx, err := d.db.SQL().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, _ = tx.Exec(`DELETE FROM space_leaks`)
	stmt, err := tx.Prepare(`
		INSERT INTO space_leaks (
			leak_id, path, category, app_name, growth_bytes, growth_rate_per_day,
			window_days, regrowth_count, suspected_process, explanation, detected_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, l := range leaks {
		if _, err := stmt.Exec(
			l.LeakID, l.Path, l.Category, l.AppName, l.GrowthBytes, l.GrowthRatePerDay,
			l.WindowDays, l.RegrowthCount, l.SuspectedProcess, l.Explanation, l.DetectedAt,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *Detector) cleanupHistoryCounts() map[string]int {
	out := make(map[string]int)
	if d.db == nil {
		return out
	}
	rows, err := d.db.SQL().Query(`
		SELECT LOWER(original_path), COUNT(1)
		FROM cleanup_history
		WHERE cleanup_status = 'success'
		GROUP BY LOWER(original_path)
	`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		var cnt int
		if err := rows.Scan(&p, &cnt); err == nil {
			out[p] = cnt
		}
	}
	return out
}

func (d *Detector) runningProcessMap() map[string]bool {
	out := make(map[string]bool)
	if d.os == nil {
		return out
	}
	procs, err := d.os.ListRunningProcesses()
	if err != nil {
		return out
	}
	for _, p := range procs {
		out[strings.ToLower(p.Name)] = true
	}
	return out
}

func inferOwnerAndProcess(path string, running map[string]bool) (string, string) {
	low := strings.ToLower(path)
	hints := []struct {
		match string
		app   string
		proc  string
	}{
		{"docker", "Docker Desktop", "dockerd.exe"},
		{"wsl", "WSL2", "vmmemwsl"},
		{"chrome", "Google Chrome", "chrome.exe"},
		{"edge", "Microsoft Edge", "msedge.exe"},
		{"firefox", "Mozilla Firefox", "firefox.exe"},
		{"node_modules", "Node.js", "node.exe"},
		{"npm-cache", "Node.js / npm", "node.exe"},
		{"steam", "Steam", "steam.exe"},
		{"premiere", "Adobe Premiere Pro", "adobe premiere pro.exe"},
		{"obs-studio", "OBS Studio", "obs64.exe"},
	}
	for _, h := range hints {
		if strings.Contains(low, h.match) {
			proc := ""
			if running[h.proc] {
				proc = h.proc
			}
			return h.app, proc
		}
	}
	return "Unknown", ""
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
