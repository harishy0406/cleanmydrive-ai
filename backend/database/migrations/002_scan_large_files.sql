-- Phase 2: Store largest individual files discovered per scan session

CREATE TABLE IF NOT EXISTS scan_large_files (
    file_id TEXT PRIMARY KEY,
    scan_id TEXT NOT NULL,
    path TEXT NOT NULL,
    name TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    extension TEXT NOT NULL DEFAULT '',
    last_modified TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (scan_id) REFERENCES scan_sessions(scan_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_scan_large_files_scan_size
    ON scan_large_files(scan_id, size_bytes DESC);
