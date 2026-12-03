-- CleanMyDrive AI Initial Schema (Phase 1 + Storage Intelligence Foundation)

CREATE TABLE IF NOT EXISTS drives (
    drive_id TEXT PRIMARY KEY,
    drive_path TEXT NOT NULL UNIQUE,
    volume_label TEXT NOT NULL DEFAULT '',
    total_capacity INTEGER NOT NULL DEFAULT 0,
    available_capacity INTEGER NOT NULL DEFAULT 0,
    filesystem_type TEXT NOT NULL DEFAULT '',
    drive_type TEXT NOT NULL DEFAULT 'fixed',
    is_system_drive INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS scan_sessions (
    scan_id TEXT PRIMARY KEY,
    drive_path TEXT NOT NULL,
    scan_mode TEXT NOT NULL DEFAULT 'quick',
    started_at TEXT NOT NULL,
    completed_at TEXT,
    status TEXT NOT NULL,
    scan_duration_ms INTEGER NOT NULL DEFAULT 0,
    files_scanned INTEGER NOT NULL DEFAULT 0,
    dirs_scanned INTEGER NOT NULL DEFAULT 0,
    inaccessible_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_scan_sessions_drive_started
    ON scan_sessions(drive_path, started_at DESC);

CREATE TABLE IF NOT EXISTS scan_results (
    result_id TEXT PRIMARY KEY,
    scan_id TEXT NOT NULL,
    parent_path TEXT NOT NULL DEFAULT '',
    path TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    file_count INTEGER NOT NULL DEFAULT 0,
    dir_count INTEGER NOT NULL DEFAULT 0,
    last_modified TEXT NOT NULL DEFAULT '',
    extensions_json TEXT NOT NULL DEFAULT '{}',
    scan_status TEXT NOT NULL DEFAULT 'measured',
    category TEXT NOT NULL DEFAULT '',
    rule_id TEXT NOT NULL DEFAULT '',
    risk_tier TEXT NOT NULL DEFAULT '',
    evidence_score INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (scan_id) REFERENCES scan_sessions(scan_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_scan_results_scan_size
    ON scan_results(scan_id, size_bytes DESC);

CREATE INDEX IF NOT EXISTS idx_scan_results_scan_parent
    ON scan_results(scan_id, parent_path);

CREATE TABLE IF NOT EXISTS snapshots (
    snapshot_id TEXT PRIMARY KEY,
    drive_id TEXT NOT NULL,
    scan_id TEXT NOT NULL,
    total_used_bytes INTEGER NOT NULL DEFAULT 0,
    total_free_bytes INTEGER NOT NULL DEFAULT 0,
    is_incomplete INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    FOREIGN KEY (drive_id) REFERENCES drives(drive_id) ON DELETE CASCADE,
    FOREIGN KEY (scan_id) REFERENCES scan_sessions(scan_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_snapshots_drive_created
    ON snapshots(drive_id, created_at DESC);

CREATE TABLE IF NOT EXISTS snapshot_nodes (
    node_id TEXT PRIMARY KEY,
    snapshot_id TEXT NOT NULL,
    path TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    category TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (snapshot_id) REFERENCES snapshots(snapshot_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_snapshot_nodes_snap_path
    ON snapshot_nodes(snapshot_id, path);

CREATE TABLE IF NOT EXISTS cleanup_history (
    cleanup_id TEXT PRIMARY KEY,
    batch_id TEXT NOT NULL,
    operation_type TEXT NOT NULL,
    original_path TEXT NOT NULL,
    quarantine_path TEXT NOT NULL DEFAULT '',
    target_size INTEGER NOT NULL DEFAULT 0,
    cleanup_status TEXT NOT NULL,
    rule_id TEXT NOT NULL DEFAULT '',
    risk_tier TEXT NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    restored_at TEXT,
    timestamp TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_cleanup_history_batch
    ON cleanup_history(batch_id, timestamp DESC);

-- App Footprint Detective (Core Innovation 2)
CREATE TABLE IF NOT EXISTS app_footprints (
    footprint_id TEXT PRIMARY KEY,
    scan_id TEXT NOT NULL,
    app_id TEXT NOT NULL,
    app_name TEXT NOT NULL,
    install_path TEXT NOT NULL DEFAULT '',
    total_bytes INTEGER NOT NULL DEFAULT 0,
    cleanable_bytes INTEGER NOT NULL DEFAULT 0,
    components_json TEXT NOT NULL DEFAULT '[]',
    FOREIGN KEY (scan_id) REFERENCES scan_sessions(scan_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_app_footprints_scan_total
    ON app_footprints(scan_id, total_bytes DESC);

-- AI Model Storage Manager (Idea 7)
CREATE TABLE IF NOT EXISTS ai_models_inventory (
    model_entry_id TEXT PRIMARY KEY,
    scan_id TEXT NOT NULL,
    runtime TEXT NOT NULL,
    model_name TEXT NOT NULL,
    path TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    partial_hash TEXT NOT NULL DEFAULT '',
    last_accessed TEXT NOT NULL DEFAULT '',
    dependent_apps_json TEXT NOT NULL DEFAULT '[]',
    FOREIGN KEY (scan_id) REFERENCES scan_sessions(scan_id) ON DELETE CASCADE
);

-- Storage Budget & Early-Warning System (Idea 6)
CREATE TABLE IF NOT EXISTS storage_budgets (
    budget_id TEXT PRIMARY KEY,
    category TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    limit_bytes INTEGER NOT NULL,
    alert_threshold_pct INTEGER NOT NULL DEFAULT 85,
    enabled INTEGER NOT NULL DEFAULT 1,
    updated_at TEXT NOT NULL
);

-- Space Leak Detective (Core Innovation 1)
CREATE TABLE IF NOT EXISTS space_leaks (
    leak_id TEXT PRIMARY KEY,
    path TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT '',
    app_name TEXT NOT NULL DEFAULT '',
    growth_bytes INTEGER NOT NULL DEFAULT 0,
    growth_rate_per_day INTEGER NOT NULL DEFAULT 0,
    window_days INTEGER NOT NULL DEFAULT 0,
    regrowth_count INTEGER NOT NULL DEFAULT 0,
    suspected_process TEXT NOT NULL DEFAULT '',
    explanation TEXT NOT NULL DEFAULT '',
    detected_at TEXT NOT NULL
);

-- Storage Digital Twin (Idea 4)
CREATE TABLE IF NOT EXISTS twin_nodes (
    node_id TEXT PRIMARY KEY,
    node_type TEXT NOT NULL,
    label TEXT NOT NULL,
    path TEXT NOT NULL DEFAULT '',
    size_bytes INTEGER NOT NULL DEFAULT 0,
    metadata_json TEXT NOT NULL DEFAULT '{}',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS twin_edges (
    edge_id TEXT PRIMARY KEY,
    source_node_id TEXT NOT NULL,
    target_node_id TEXT NOT NULL,
    relation_type TEXT NOT NULL,
    FOREIGN KEY (source_node_id) REFERENCES twin_nodes(node_id) ON DELETE CASCADE,
    FOREIGN KEY (target_node_id) REFERENCES twin_nodes(node_id) ON DELETE CASCADE
);

-- Intelligent Storage Relocation (Idea 9)
CREATE TABLE IF NOT EXISTS relocation_history (
    relocation_id TEXT PRIMARY KEY,
    app_or_target TEXT NOT NULL,
    source_path TEXT NOT NULL,
    dest_path TEXT NOT NULL,
    method TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    rollback_info_json TEXT NOT NULL DEFAULT '{}',
    timestamp TEXT NOT NULL
);

-- Personal Storage Memory (Idea 10)
CREATE TABLE IF NOT EXISTS storage_memory_events (
    event_id TEXT PRIMARY KEY,
    event_type TEXT NOT NULL,
    target_path TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL DEFAULT '',
    app_name TEXT NOT NULL DEFAULT '',
    outcome TEXT NOT NULL DEFAULT '',
    bytes_affected INTEGER NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_memory_events_created
    ON storage_memory_events(created_at DESC);

-- Ask My Storage Conversations (Flagship AI Assistant)
CREATE TABLE IF NOT EXISTS ai_conversations (
    conversation_id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS ai_messages (
    message_id TEXT PRIMARY KEY,
    conversation_id TEXT NOT NULL,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    referenced_paths_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL,
    FOREIGN KEY (conversation_id) REFERENCES ai_conversations(conversation_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_ai_messages_conv
    ON ai_messages(conversation_id, created_at ASC);
