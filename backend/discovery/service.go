package discovery

import (
	"fmt"
	"log/slog"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
)

// StorageOverview summarizes aggregate capacity across all discovered drives.
type StorageOverview struct {
	Drives           []platform.DriveInfo `json:"drives"`
	TotalCapacity    uint64               `json:"total_capacity"`
	TotalUsed        uint64               `json:"total_used"`
	TotalAvailable   uint64               `json:"total_available"`
	UsedPercent      float64              `json:"used_percent"`
	FixedDriveCount  int                  `json:"fixed_drive_count"`
	RemovableCount   int                  `json:"removable_count"`
}

// Service orchestrates drive and directory discovery and persists drive snapshots in SQLite.
type Service struct {
	os  platform.OSAdapter
	db  *database.DB
	log *slog.Logger
}

// NewService creates a discovery Service.
func NewService(osAdapter platform.OSAdapter, db *database.DB, log *slog.Logger) *Service {
	return &Service{
		os:  osAdapter,
		db:  db,
		log: log,
	}
}

// RefreshDrives queries the OS for connected drives, persists them in SQLite, and returns an overview.
func (s *Service) RefreshDrives() (StorageOverview, error) {
	drives, err := s.os.ListDrives()
	if err != nil {
		return StorageOverview{}, fmt.Errorf("list drives: %w", err)
	}

	if s.db != nil {
		if err := s.upsertDrives(drives); err != nil {
			if s.log != nil {
				s.log.Warn("failed to persist drives to sqlite", "error", err)
			}
		}
	}

	var overview StorageOverview
	overview.Drives = drives
	for _, d := range drives {
		overview.TotalCapacity += d.TotalCapacity
		overview.TotalUsed += d.UsedBytes
		overview.TotalAvailable += d.AvailableBytes
		if d.DriveType == "fixed" {
			overview.FixedDriveCount++
		} else {
			overview.RemovableCount++
		}
	}
	if overview.TotalCapacity > 0 {
		overview.UsedPercent = (float64(overview.TotalUsed) / float64(overview.TotalCapacity)) * 100.0
	}

	if s.log != nil {
		s.log.Info("drives refreshed", "count", len(drives), "total_bytes", overview.TotalCapacity)
	}
	return overview, nil
}

// GetUserDirectories returns dynamically discovered user and system paths.
func (s *Service) GetUserDirectories() (platform.UserDirectories, error) {
	return s.os.GetUserDirectories()
}

func (s *Service) upsertDrives(drives []platform.DriveInfo) error {
	tx, err := s.db.SQL().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT INTO drives (
			drive_id, drive_path, volume_label, total_capacity,
			available_capacity, filesystem_type, drive_type, is_system_drive, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(drive_path) DO UPDATE SET
			drive_id = excluded.drive_id,
			volume_label = excluded.volume_label,
			total_capacity = excluded.total_capacity,
			available_capacity = excluded.available_capacity,
			filesystem_type = excluded.filesystem_type,
			drive_type = excluded.drive_type,
			is_system_drive = excluded.is_system_drive,
			updated_at = excluded.updated_at
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, d := range drives {
		sysInt := 0
		if d.IsSystemDrive {
			sysInt = 1
		}
		if _, err := stmt.Exec(
			d.DriveID,
			d.DrivePath,
			d.VolumeLabel,
			int64(d.TotalCapacity),
			int64(d.AvailableBytes),
			d.FilesystemType,
			d.DriveType,
			sysInt,
			d.UpdatedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}
