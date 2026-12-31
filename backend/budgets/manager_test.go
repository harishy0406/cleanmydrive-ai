package budgets

import (
	"path/filepath"
	"testing"
	"time"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/snapshots"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBudgetManagerDefaultsUpdateAndAlerts(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "bud.db"))
	require.NoError(t, err)
	defer db.Close()

	mgr := NewManager(db)
	require.NoError(t, mgr.Update("windows", 10, 80, true))

	list, err := mgr.List(map[string]int64{
		"windows": 9 * 1024 * 1024 * 1024,  // 90% -> warning
		"gaming":  200 * 1024 * 1024 * 1024, // 133% -> exceeded
	})
	require.NoError(t, err)
	require.NotEmpty(t, list)

	statuses := map[string]string{}
	for _, b := range list {
		statuses[b.Category] = b.Status
	}
	assert.Equal(t, "warning", statuses["windows"])
	assert.Equal(t, "exceeded", statuses["gaming"])
}

func TestForecastExhaustionGatesOnHistoryAndPredictsLinearTrend(t *testing.T) {
	totalCap := uint64(100 * 1024 * 1024 * 1024) // 100 GB

	// Insufficient snapshots (< 4)
	few := ForecastExhaustion("C-1", totalCap, []snapshots.Snapshot{
		{TotalUsedBytes: 50, CreatedAt: "2026-12-28T00:00:00Z"},
		{TotalUsedBytes: 55, CreatedAt: "2026-12-29T00:00:00Z"},
	})
	assert.False(t, few.HasSufficientData)
	assert.Contains(t, few.Message, "Insufficient history")

	// Valid linear trend: +2 GB/day over 4 days (50, 52, 54, 56 GB -> 95 GB threshold in ~20 days)
	base := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	gb := int64(1024 * 1024 * 1024)
	valid := []snapshots.Snapshot{
		{TotalUsedBytes: 50 * gb, CreatedAt: base.Format(time.RFC3339)},
		{TotalUsedBytes: 52 * gb, CreatedAt: base.AddDate(0, 0, 1).Format(time.RFC3339)},
		{TotalUsedBytes: 54 * gb, CreatedAt: base.AddDate(0, 0, 2).Format(time.RFC3339)},
		{TotalUsedBytes: 56 * gb, CreatedAt: base.AddDate(0, 0, 3).Format(time.RFC3339)},
	}
	fc := ForecastExhaustion("C-1", totalCap, valid)
	assert.True(t, fc.HasSufficientData)
	assert.InDelta(t, 20, fc.DaysUntilFull, 1)
	assert.Contains(t, fc.Message, "approximately")
}
