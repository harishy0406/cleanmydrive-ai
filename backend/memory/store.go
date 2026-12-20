package memory

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"cleanmydrive-ai/backend/database"
)

// Event represents a single persisted observation in Personal Storage Memory (Idea 10).
type Event struct {
	EventID       string `json:"event_id"`
	EventType     string `json:"event_type"` // cleanup | user_rejected | quarantine_restore | leak_detected
	TargetPath    string `json:"target_path"`
	Category      string `json:"category"`
	AppName       string `json:"app_name"`
	Outcome       string `json:"outcome"`
	BytesAffected int64  `json:"bytes_affected"`
	Notes         string `json:"notes"`
	CreatedAt     string `json:"created_at"`
}

// AppMemoryStat aggregates cleanup activity for a single application.
type AppMemoryStat struct {
	AppName        string `json:"app_name"`
	CleanupCount   int    `json:"cleanup_count"`
	ReclaimedBytes int64  `json:"reclaimed_bytes"`
}

// PathCount records recurring rejected or lock-failing paths.
type PathCount struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// Summary provides a compact, privacy-transparent view of Personal Storage Memory.
type Summary struct {
	WindowDays           int             `json:"window_days"`
	TotalEvents          int             `json:"total_events"`
	TotalReclaimedBytes  int64           `json:"total_reclaimed_bytes"`
	TotalRejectedCount   int             `json:"total_rejected_count"`
	TopRecurringApps     []AppMemoryStat `json:"top_recurring_apps"`
	RejectedTargets      []PathCount     `json:"rejected_targets"`
	FrequentLockFailures []PathCount     `json:"frequent_lock_failures"`
	RecentEvents         []Event         `json:"recent_events"`
}

// Store persists and summarizes long-term local storage memory in SQLite.
type Store struct {
	db *database.DB
}

// NewStore creates a Personal Storage Memory Store.
func NewStore(db *database.DB) *Store {
	return &Store{db: db}
}

// Record inserts a new memory event.
func (s *Store) Record(ev Event) error {
	if s.db == nil {
		return nil
	}
	if ev.EventID == "" {
		b := make([]byte, 6)
		_, _ = rand.Read(b)
		ev.EventID = "mem_" + hex.EncodeToString(b)
	}
	if ev.CreatedAt == "" {
		ev.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := s.db.SQL().Exec(`
		INSERT INTO storage_memory_events (
			event_id, event_type, target_path, category, app_name, outcome, bytes_affected, notes, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		ev.EventID,
		ev.EventType,
		ev.TargetPath,
		ev.Category,
		ev.AppName,
		ev.Outcome,
		ev.BytesAffected,
		ev.Notes,
		ev.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("record memory event: %w", err)
	}
	return nil
}

// GetSummary aggregates memory insights over the requested trailing window (default 30 days).
func (s *Store) GetSummary(windowDays int) (Summary, error) {
	if windowDays <= 0 {
		windowDays = 30
	}
	summary := Summary{WindowDays: windowDays}
	if s.db == nil {
		return summary, nil
	}

	cutoff := time.Now().UTC().AddDate(0, 0, -windowDays).Format(time.RFC3339)

	rows, err := s.db.SQL().Query(`
		SELECT event_id, event_type, target_path, category, app_name, outcome, bytes_affected, notes, created_at
		FROM storage_memory_events
		WHERE created_at >= ?
		ORDER BY created_at DESC
		LIMIT 500
	`, cutoff)
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	appStats := make(map[string]*AppMemoryStat)
	rejected := make(map[string]int)
	lockFails := make(map[string]int)

	for rows.Next() {
		var ev Event
		if err := rows.Scan(
			&ev.EventID,
			&ev.EventType,
			&ev.TargetPath,
			&ev.Category,
			&ev.AppName,
			&ev.Outcome,
			&ev.BytesAffected,
			&ev.Notes,
			&ev.CreatedAt,
		); err != nil {
			return summary, err
		}

		summary.TotalEvents++
		if len(summary.RecentEvents) < 20 {
			summary.RecentEvents = append(summary.RecentEvents, ev)
		}

		switch ev.EventType {
		case "cleanup":
			if ev.Outcome == "success" {
				summary.TotalReclaimedBytes += ev.BytesAffected
				if strings.TrimSpace(ev.AppName) != "" {
					st, ok := appStats[ev.AppName]
					if !ok {
						st = &AppMemoryStat{AppName: ev.AppName}
						appStats[ev.AppName] = st
					}
					st.CleanupCount++
					st.ReclaimedBytes += ev.BytesAffected
				}
			} else if ev.Outcome == "skipped_locked" && ev.TargetPath != "" {
				lockFails[ev.TargetPath]++
			}
		case "user_rejected":
			summary.TotalRejectedCount++
			if ev.TargetPath != "" {
				rejected[ev.TargetPath]++
			}
		}
	}

	for _, st := range appStats {
		summary.TopRecurringApps = append(summary.TopRecurringApps, *st)
	}
	for p, c := range rejected {
		summary.RejectedTargets = append(summary.RejectedTargets, PathCount{Path: p, Count: c})
	}
	for p, c := range lockFails {
		summary.FrequentLockFailures = append(summary.FrequentLockFailures, PathCount{Path: p, Count: c})
	}

	return summary, rows.Err()
}

// ShouldDeprioritize returns true when a user has rejected a path at least twice.
func (s *Store) ShouldDeprioritize(targetPath string) bool {
	if s.db == nil || strings.TrimSpace(targetPath) == "" {
		return false
	}
	var count int
	err := s.db.SQL().QueryRow(`
		SELECT COUNT(1) FROM storage_memory_events
		WHERE event_type = 'user_rejected' AND LOWER(target_path) = LOWER(?)
	`, targetPath).Scan(&count)
	return err == nil && count >= 2
}

// ResetMemory deletes all locally stored memory events (user privacy control).
func (s *Store) ResetMemory() error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.SQL().Exec(`DELETE FROM storage_memory_events`)
	return err
}
