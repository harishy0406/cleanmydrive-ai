-- Phase 2: Persist git marker, empty directory count, and reparse-point flag on scan_results

ALTER TABLE scan_results ADD COLUMN empty_dirs_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE scan_results ADD COLUMN has_git_marker INTEGER NOT NULL DEFAULT 0;
ALTER TABLE scan_results ADD COLUMN is_reparse_point INTEGER NOT NULL DEFAULT 0;
ALTER TABLE scan_sessions ADD COLUMN total_bytes INTEGER NOT NULL DEFAULT 0;
