package memory

import (
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryStoreAggregatesDeprioritizesAndResets(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "mem.db"))
	require.NoError(t, err)
	defer db.Close()

	store := NewStore(db)

	require.NoError(t, store.Record(Event{
		EventType:     "cleanup",
		TargetPath:    `C:\Users\Test\AppData\Local\Docker`,
		AppName:       "Docker Desktop",
		Outcome:       "success",
		BytesAffected: 5000,
	}))
	require.NoError(t, store.Record(Event{
		EventType:     "cleanup",
		TargetPath:    `C:\Temp\Locked`,
		AppName:       "Windows",
		Outcome:       "skipped_locked",
		BytesAffected: 100,
	}))
	require.NoError(t, store.Record(Event{
		EventType:  "user_rejected",
		TargetPath: `D:\KeepThis`,
		Outcome:    "rejected",
	}))
	require.NoError(t, store.Record(Event{
		EventType:  "user_rejected",
		TargetPath: `D:\KeepThis`,
		Outcome:    "rejected",
	}))

	sum, err := store.GetSummary(30)
	require.NoError(t, err)
	assert.Equal(t, 4, sum.TotalEvents)
	assert.Equal(t, int64(5000), sum.TotalReclaimedBytes)
	assert.Equal(t, 2, sum.TotalRejectedCount)
	require.Len(t, sum.TopRecurringApps, 1)
	assert.Equal(t, "Docker Desktop", sum.TopRecurringApps[0].AppName)
	require.Len(t, sum.FrequentLockFailures, 1)

	assert.True(t, store.ShouldDeprioritize(`d:\keepthis`))
	assert.False(t, store.ShouldDeprioritize(`C:\Other`))

	require.NoError(t, store.ResetMemory())
	after, err := store.GetSummary(30)
	require.NoError(t, err)
	assert.Equal(t, 0, after.TotalEvents)
}
