package database

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAndMigrateCreatesAllTables(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	require.NoError(t, err)
	defer db.Close()

	require.NoError(t, db.Ping())

	expectedTables := []string{
		"schema_migrations",
		"drives",
		"scan_sessions",
		"scan_results",
		"scan_large_files",
		"snapshots",
		"snapshot_nodes",
		"cleanup_history",
		"app_footprints",
		"ai_models_inventory",
		"storage_budgets",
		"space_leaks",
		"twin_nodes",
		"twin_edges",
		"relocation_history",
		"storage_memory_events",
		"ai_conversations",
		"ai_messages",
	}

	for _, table := range expectedTables {
		var name string
		err := db.SQL().QueryRow(
			`SELECT name FROM sqlite_master WHERE type='table' AND name = ?`,
			table,
		).Scan(&name)
		require.NoError(t, err, "expected table %s to exist", table)
		assert.Equal(t, table, name)
	}

	// Reopening an already-migrated database should be idempotent.
	require.NoError(t, db.Close())
	reopened, err := Open(dbPath)
	require.NoError(t, err)
	defer reopened.Close()

	var migrationCount int
	require.NoError(t, reopened.SQL().QueryRow(`SELECT COUNT(1) FROM schema_migrations`).Scan(&migrationCount))
	assert.Equal(t, 2, migrationCount)
}
