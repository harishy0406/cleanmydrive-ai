package platform

// DriveInfo describes a physical or logical storage volume discovered on the host OS.
type DriveInfo struct {
	DriveID        string  `json:"drive_id"`
	DrivePath      string  `json:"drive_path"`
	VolumeLabel    string  `json:"volume_label"`
	TotalCapacity  uint64  `json:"total_capacity"`
	AvailableBytes uint64  `json:"available_capacity"`
	UsedBytes      uint64  `json:"used_bytes"`
	UsedPercent    float64 `json:"used_percent"`
	FilesystemType string  `json:"filesystem_type"`
	DriveType      string  `json:"drive_type"` // "fixed" | "removable"
	IsSystemDrive  bool    `json:"is_system_drive"`
	UpdatedAt      string  `json:"updated_at"`
}

// UserDirectories holds dynamically discovered user and system directory paths.
type UserDirectories struct {
	UserProfile  string `json:"user_profile"`
	LocalAppData string `json:"local_app_data"`
	AppData      string `json:"app_data"`
	ProgramData  string `json:"program_data"`
	Temp         string `json:"temp"`
	Tmp          string `json:"tmp"`
	Downloads    string `json:"downloads"`
	Documents    string `json:"documents"`
	Desktop      string `json:"desktop"`
	Pictures     string `json:"pictures"`
	Videos       string `json:"videos"`
	SystemDrive  string `json:"system_drive"`
	WindowsDir   string `json:"windows_dir"`
}

// ProcessInfo represents a running OS process.
type ProcessInfo struct {
	PID  uint32 `json:"pid"`
	Name string `json:"name"`
}

// InstalledApp represents an application discovered from the OS registry/package database.
type InstalledApp struct {
	Name            string `json:"name"`
	Publisher       string `json:"publisher"`
	InstallLocation string `json:"install_location"`
}

// OSAdapter defines the OS-specific boundary so core storage logic stays portable.
type OSAdapter interface {
	ListDrives() ([]DriveInfo, error)
	GetUserDirectories() (UserDirectories, error)
	IsReparsePoint(path string) (bool, error)
	ListRunningProcesses() ([]ProcessInfo, error)
	ListInstalledApps() ([]InstalledApp, error)
	MoveToRecycleBin(path string) error
}
