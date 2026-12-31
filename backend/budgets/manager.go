package budgets

import (
	"fmt"
	"math"
	"time"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/snapshots"
)

// Budget represents a configurable soft storage cap for a category (Idea 6).
type Budget struct {
	BudgetID          string  `json:"budget_id"`
	Category          string  `json:"category"`
	DisplayName       string  `json:"display_name"`
	LimitBytes        int64   `json:"limit_bytes"`
	AlertThresholdPct int     `json:"alert_threshold_pct"`
	Enabled           bool    `json:"enabled"`
	UsedBytes         int64   `json:"used_bytes"`
	UsedPercent       float64 `json:"used_percent"`
	Status            string  `json:"status"` // ok | warning | exceeded | disabled
	UpdatedAt         string  `json:"updated_at"`
}

// ExhaustionForecast predicts when a drive will dip below 5% free space.
// Gated strictly on >= 4 snapshots spanning >= 3 days.
type ExhaustionForecast struct {
	DriveID            string  `json:"drive_id"`
	HasSufficientData  bool    `json:"has_sufficient_data"`
	SnapshotCount      int     `json:"snapshot_count"`
	SpanDays           float64 `json:"span_days"`
	GrowthBytesPerDay  float64 `json:"growth_bytes_per_day"`
	DaysUntilFull      int     `json:"days_until_full"`
	UncertaintyDays    int     `json:"uncertainty_days"`
	EstimatedFullDate  string  `json:"estimated_full_date"`
	Message            string  `json:"message"`
}

// Manager persists storage budgets, evaluates alerts, and forecasts drive exhaustion.
type Manager struct {
	db *database.DB
}

var defaultBudgets = []struct {
	id, cat, name string
	limitGB       int64
}{
	{"bud_ai_models", "ai_ml", "AI Models", 50},
	{"bud_games", "gaming", "Games", 150},
	{"bud_developer", "developer", "Developer Tools", 80},
	{"bud_temporary", "windows", "Temporary & System Caches", 20},
	{"bud_creator", "creator", "Creative Media Caches", 100},
}

// NewManager creates a Budget Manager and seeds defaults if storage_budgets is empty.
func NewManager(db *database.DB) *Manager {
	m := &Manager{db: db}
	_ = m.EnsureDefaults()
	return m
}

// EnsureDefaults populates default soft budgets when none exist yet.
func (m *Manager) EnsureDefaults() error {
	if m.db == nil {
		return nil
	}
	var count int
	if err := m.db.SQL().QueryRow(`SELECT COUNT(1) FROM storage_budgets`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, b := range defaultBudgets {
		_, err := m.db.SQL().Exec(`
			INSERT INTO storage_budgets (
				budget_id, category, display_name, limit_bytes, alert_threshold_pct, enabled, updated_at
			) VALUES (?, ?, ?, ?, 85, 1, ?)
		`, b.id, b.cat, b.name, b.limitGB*1024*1024*1024, now)
		if err != nil {
			return err
		}
	}
	return nil
}

// List evaluates all configured budgets against supplied category usage bytes.
func (m *Manager) List(usageByCategory map[string]int64) ([]Budget, error) {
	if m.db == nil {
		return nil, nil
	}
	rows, err := m.db.SQL().Query(`
		SELECT budget_id, category, display_name, limit_bytes, alert_threshold_pct, enabled, updated_at
		FROM storage_budgets
		ORDER BY display_name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Budget
	for rows.Next() {
		var b Budget
		var en int
		if err := rows.Scan(&b.BudgetID, &b.Category, &b.DisplayName, &b.LimitBytes, &b.AlertThresholdPct, &en, &b.UpdatedAt); err != nil {
			return nil, err
		}
		b.Enabled = en == 1
		b.UsedBytes = usageByCategory[b.Category]
		if b.LimitBytes > 0 {
			b.UsedPercent = (float64(b.UsedBytes) / float64(b.LimitBytes)) * 100.0
		}
		switch {
		case !b.Enabled:
			b.Status = "disabled"
		case b.UsedPercent >= 100.0:
			b.Status = "exceeded"
		case b.UsedPercent >= float64(b.AlertThresholdPct):
			b.Status = "warning"
		default:
			b.Status = "ok"
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// Update modifies a category budget's limit, threshold, and enabled state.
func (m *Manager) Update(category string, limitGB int, thresholdPct int, enabled bool) error {
	if limitGB < 1 {
		return fmt.Errorf("limit_gb must be at least 1")
	}
	if thresholdPct < 50 || thresholdPct > 100 {
		return fmt.Errorf("alert_threshold_pct must be between 50 and 100")
	}
	en := 0
	if enabled {
		en = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := m.db.SQL().Exec(`
		UPDATE storage_budgets
		SET limit_bytes = ?, alert_threshold_pct = ?, enabled = ?, updated_at = ?
		WHERE category = ?
	`, int64(limitGB)*1024*1024*1024, thresholdPct, en, now, category)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("budget category %q not found", category)
	}
	return nil
}

// ForecastExhaustion estimates days until a drive hits <5% free space using OLS linear regression.
// Strictly refuses to forecast when fewer than 4 snapshots or less than 3 days of history exist.
func ForecastExhaustion(driveID string, totalCapacity uint64, snaps []snapshots.Snapshot) ExhaustionForecast {
	fc := ExhaustionForecast{
		DriveID:       driveID,
		SnapshotCount: len(snaps),
	}

	if len(snaps) < 4 {
		fc.Message = "Insufficient history for forecast (need at least 4 snapshots spanning 3+ days)."
		return fc
	}

	type point struct {
		x float64 // days since earliest snapshot
		y float64 // used bytes
	}

	var pts []point
	var minT, maxT time.Time
	parsed := make([]struct {
		t time.Time
		u float64
	}, 0, len(snaps))

	for _, sp := range snaps {
		if sp.IsIncomplete {
			continue
		}
		t, err := time.Parse(time.RFC3339, sp.CreatedAt)
		if err != nil {
			continue
		}
		parsed = append(parsed, struct {
			t time.Time
			u float64
		}{t: t, u: float64(sp.TotalUsedBytes)})
		if minT.IsZero() || t.Before(minT) {
			minT = t
		}
		if maxT.IsZero() || t.After(maxT) {
			maxT = t
		}
	}

	if len(parsed) < 4 {
		fc.Message = "Insufficient complete snapshots for forecast (need at least 4 complete snapshots)."
		return fc
	}

	spanDays := maxT.Sub(minT).Hours() / 24.0
	fc.SpanDays = spanDays
	if spanDays < 3.0 {
		fc.Message = fmt.Sprintf("Insufficient history span (%.1f days; need at least 3 days).", spanDays)
		return fc
	}

	var sumX, sumY, sumXX, sumXY float64
	for _, p := range parsed {
		x := p.t.Sub(minT).Hours() / 24.0
		pts = append(pts, point{x: x, y: p.u})
		sumX += x
		sumY += p.u
		sumXX += x * x
		sumXY += x * p.u
	}

	n := float64(len(pts))
	denom := n*sumXX - sumX*sumX
	if denom <= 0 {
		fc.Message = "Insufficient time variance across snapshots for forecast."
		return fc
	}

	slope := (n*sumXY - sumX*sumY) / denom
	intercept := (sumY - slope*sumX) / n

	fc.HasSufficientData = true
	fc.GrowthBytesPerDay = slope

	if slope <= 1024*1024 { // <= 1 MB/day growth -> stable
		fc.Message = "Storage usage is stable or decreasing; no exhaustion predicted."
		return fc
	}

	// Compute residual std dev for simple uncertainty estimate.
	var sse float64
	for _, p := range pts {
		pred := intercept + slope*p.x
		diff := p.y - pred
		sse += diff * diff
	}
	rmse := math.Sqrt(sse / math.Max(1, n-2))

	threshold := float64(totalCapacity) * 0.95
	currentUsed := intercept + slope*spanDays
	remaining := threshold - currentUsed
	if remaining <= 0 {
		fc.DaysUntilFull = 0
		fc.EstimatedFullDate = maxT.Format("2006-01-02")
		fc.Message = fmt.Sprintf("Drive %s is already above 95%% capacity.", driveID)
		return fc
	}

	daysLeft := remaining / slope
	fc.DaysUntilFull = int(math.Round(daysLeft))
	fc.UncertaintyDays = int(math.Max(1, math.Round(rmse/slope)))
	fc.EstimatedFullDate = maxT.Add(time.Duration(daysLeft*24) * time.Hour).Format("2006-01-02")
	fc.Message = fmt.Sprintf(
		"At the current growth rate (+%.2f GB/day), drive may drop below 5%% free space in approximately %d days (±%d days).",
		slope/(1024*1024*1024),
		fc.DaysUntilFull,
		fc.UncertaintyDays,
	)
	return fc
}
