//go:build windows

package windows

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"cleanmydrive-ai/backend/platform"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Adapter implements platform.OSAdapter using Win32 APIs.
type Adapter struct{}

// NewAdapter constructs a Windows OSAdapter.
func NewAdapter() *Adapter {
	return &Adapter{}
}

// ListDrives enumerates accessible fixed and removable storage drives using Win32 APIs.
func (a *Adapter) ListDrives() ([]platform.DriveInfo, error) {
	buf := make([]uint16, 512)
	n, err := windows.GetLogicalDriveStrings(uint32(len(buf)), &buf[0])
	if err != nil {
		return nil, fmt.Errorf("GetLogicalDriveStrings: %w", err)
	}
	if n == 0 {
		return nil, nil
	}

	sysVol := strings.ToUpper(filepath.VolumeName(systemWindowsDir()))
	now := time.Now().UTC().Format(time.RFC3339)

	var drives []platform.DriveInfo
	start := 0
	for i := 0; i < int(n); i++ {
		if buf[i] != 0 {
			continue
		}
		if i > start {
			root := windows.UTF16ToString(buf[start:i])
			if info, ok := inspectDrive(root, sysVol, now); ok {
				drives = append(drives, info)
			}
		}
		start = i + 1
	}

	return drives, nil
}

func inspectDrive(root, sysVol, timestamp string) (platform.DriveInfo, bool) {
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return platform.DriveInfo{}, false
	}

	dt := windows.GetDriveType(rootPtr)
	var driveType string
	switch dt {
	case windows.DRIVE_FIXED:
		driveType = "fixed"
	case windows.DRIVE_REMOVABLE:
		driveType = "removable"
	default:
		return platform.DriveInfo{}, false
	}

	var freeAvail, totalBytes, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(rootPtr, &freeAvail, &totalBytes, &totalFree); err != nil {
		// Unmounted / empty removable media returns an error; skip cleanly.
		return platform.DriveInfo{}, false
	}
	if totalBytes == 0 {
		return platform.DriveInfo{}, false
	}

	volBuf := make([]uint16, windows.MAX_PATH+1)
	fsBuf := make([]uint16, windows.MAX_PATH+1)
	var serial, maxCompLen, fsFlags uint32

	volLabel := ""
	fsType := ""
	if err := windows.GetVolumeInformation(
		rootPtr,
		&volBuf[0],
		uint32(len(volBuf)),
		&serial,
		&maxCompLen,
		&fsFlags,
		&fsBuf[0],
		uint32(len(fsBuf)),
	); err == nil {
		volLabel = windows.UTF16ToString(volBuf)
		fsType = windows.UTF16ToString(fsBuf)
	}

	used := uint64(0)
	if totalBytes >= freeAvail {
		used = totalBytes - freeAvail
	}
	usedPct := (float64(used) / float64(totalBytes)) * 100.0

	volName := strings.ToUpper(filepath.VolumeName(root))
	driveID := strings.TrimSuffix(volName, ":")
	if serial != 0 {
		driveID = fmt.Sprintf("%s-%08X", driveID, serial)
	}

	return platform.DriveInfo{
		DriveID:        driveID,
		DrivePath:      filepath.Clean(root),
		VolumeLabel:    volLabel,
		TotalCapacity:  totalBytes,
		AvailableBytes: freeAvail,
		UsedBytes:      used,
		UsedPercent:    usedPct,
		FilesystemType: fsType,
		DriveType:      driveType,
		IsSystemDrive:  volName != "" && volName == sysVol,
		UpdatedAt:      timestamp,
	}, true
}

// GetUserDirectories dynamically resolves environment variables and Windows Known Folders
// without hardcoding any username or drive letter.
func (a *Adapter) GetUserDirectories() (platform.UserDirectories, error) {
	winDir := systemWindowsDir()
	sysDrive := filepath.VolumeName(winDir)
	if sysDrive != "" {
		sysDrive += `\`
	}

	userProfile := os.Getenv("USERPROFILE")
	dirs := platform.UserDirectories{
		UserProfile:  userProfile,
		LocalAppData: os.Getenv("LOCALAPPDATA"),
		AppData:      os.Getenv("APPDATA"),
		ProgramData:  os.Getenv("PROGRAMDATA"),
		Temp:         os.Getenv("TEMP"),
		Tmp:          os.Getenv("TMP"),
		SystemDrive:  sysDrive,
		WindowsDir:   winDir,
		Downloads:    resolveKnownFolder(windows.FOLDERID_Downloads, userProfile, "Downloads"),
		Documents:    resolveKnownFolder(windows.FOLDERID_Documents, userProfile, "Documents"),
		Desktop:      resolveKnownFolder(windows.FOLDERID_Desktop, userProfile, "Desktop"),
		Pictures:     resolveKnownFolder(windows.FOLDERID_Pictures, userProfile, "Pictures"),
		Videos:       resolveKnownFolder(windows.FOLDERID_Videos, userProfile, "Videos"),
	}
	return dirs, nil
}

func resolveKnownFolder(folderID *windows.KNOWNFOLDERID, fallbackBase, fallbackLeaf string) string {
	if p, err := windows.KnownFolderPath(folderID, 0); err == nil && p != "" {
		return filepath.Clean(p)
	}
	if fallbackBase != "" {
		return filepath.Join(fallbackBase, fallbackLeaf)
	}
	return ""
}

func systemWindowsDir() string {
	dir, err := windows.GetWindowsDirectory()
	if err == nil && dir != "" {
		return filepath.Clean(dir)
	}
	if env := os.Getenv("SystemRoot"); env != "" {
		return filepath.Clean(env)
	}
	return ""
}

// IsReparsePoint returns true when the target is a Windows symlink, junction, or mount point.
func (a *Adapter) IsReparsePoint(path string) (bool, error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false, err
	}
	attrs, err := windows.GetFileAttributes(ptr)
	if err != nil {
		return false, err
	}
	return attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0, nil
}

// ListRunningProcesses enumerates active Windows processes via Toolhelp32Snapshot.
func (a *Adapter) ListRunningProcesses() ([]platform.ProcessInfo, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("CreateToolhelp32Snapshot: %w", err)
	}
	defer windows.CloseHandle(snap)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	if err := windows.Process32First(snap, &entry); err != nil {
		return nil, fmt.Errorf("Process32First: %w", err)
	}

	var procs []platform.ProcessInfo
	for {
		procs = append(procs, platform.ProcessInfo{
			PID:  entry.ProcessID,
			Name: windows.UTF16ToString(entry.ExeFile[:]),
		})
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return procs, nil
}

// ListInstalledApps queries Windows Uninstall registry keys for installed applications.
func (a *Adapter) ListInstalledApps() ([]platform.InstalledApp, error) {
	type regRoot struct {
		key  registry.Key
		path string
	}
	roots := []regRoot{
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
	}

	seen := make(map[string]bool)
	var apps []platform.InstalledApp

	for _, r := range roots {
		k, err := registry.OpenKey(r.key, r.path, registry.READ)
		if err != nil {
			continue
		}
		subkeys, err := k.ReadSubKeyNames(-1)
		_ = k.Close()
		if err != nil {
			continue
		}

		for _, sub := range subkeys {
			sk, err := registry.OpenKey(r.key, r.path+`\`+sub, registry.READ)
			if err != nil {
				continue
			}
			name, _, _ := sk.GetStringValue("DisplayName")
			publisher, _, _ := sk.GetStringValue("Publisher")
			loc, _, _ := sk.GetStringValue("InstallLocation")
			_ = sk.Close()

			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			key := strings.ToLower(name)
			if seen[key] {
				continue
			}
			seen[key] = true
			apps = append(apps, platform.InstalledApp{
				Name:            name,
				Publisher:       strings.TrimSpace(publisher),
				InstallLocation: strings.TrimSpace(loc),
			})
		}
	}
	return apps, nil
}

var (
	modShell32          = windows.NewLazySystemDLL("shell32.dll")
	procSHFileOperation = modShell32.NewProc("SHFileOperationW")
)

type shFileOpStructW struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

// MoveToRecycleBin sends a file or directory to the Windows Recycle Bin via SHFileOperationW.
func (a *Adapter) MoveToRecycleBin(targetPath string) error {
	const (
		foDelete         = 0x0003
		fofSilent        = 0x0004
		fofNoConfirmation = 0x0010
		fofAllowUndo     = 0x0040
		fofNoErrorUI     = 0x0400
	)

	cleaned := filepath.Clean(targetPath)
	utf16Path, err := windows.UTF16FromString(cleaned)
	if err != nil {
		return fmt.Errorf("encode path: %w", err)
	}
	// SHFileOperation requires double-null termination.
	doubleNull := append(utf16Path, 0)

	op := shFileOpStructW{
		wFunc:  foDelete,
		pFrom:  &doubleNull[0],
		fFlags: fofAllowUndo | fofNoConfirmation | fofSilent | fofNoErrorUI,
	}

	ret, _, callErr := procSHFileOperation.Call(uintptr(unsafe.Pointer(&op)))
	if ret != 0 {
		return fmt.Errorf("SHFileOperationW failed (code %d): %v", ret, callErr)
	}
	if op.fAnyOperationsAborted != 0 {
		return fmt.Errorf("recycle bin operation was aborted")
	}
	return nil
}
