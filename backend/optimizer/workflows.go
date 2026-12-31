package optimizer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"cleanmydrive-ai/backend/platform"
)

// Workflow describes an opt-in, guided system-level optimization (FR-022, FR-023).
// Commands are displayed for user review/execution; CleanMyDrive AI never runs them silently.
type Workflow struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Category          string   `json:"category"`
	Detected          bool     `json:"detected"`
	EstimatedBytes    int64    `json:"estimated_bytes"`
	RequiresElevation bool     `json:"requires_elevation"`
	Reversible        bool     `json:"reversible"`
	Summary           string   `json:"summary"`
	Steps             []string `json:"steps"`
	Command           string   `json:"command"`
	Warning           string   `json:"warning"`
}

// Inspector checks system tools and virtual disks to build opt-in preventive workflows.
type Inspector struct {
	os platform.OSAdapter
}

// NewInspector constructs an optimization workflow Inspector.
func NewInspector(osAdapter platform.OSAdapter) *Inspector {
	return &Inspector{os: osAdapter}
}

// DiscoverWorkflows inspects Docker, WSL2 ext4.vhdx, hiberfil.sys, and browser/dev cache caps.
func (i *Inspector) DiscoverWorkflows() ([]Workflow, error) {
	dirs, err := i.os.GetUserDirectories()
	if err != nil {
		return nil, err
	}

	var workflows []Workflow

	// 1. Docker build cache & image pruning
	_, dockerErr := exec.LookPath("docker")
	dockerDetected := dockerErr == nil
	dockerSummary := "Docker CLI not detected on this system."
	if dockerDetected {
		dockerSummary = "Docker detected. Inspect and prune unused build cache and dangling image layers safely."
	}
	workflows = append(workflows, Workflow{
		ID:                "docker-prune",
		Title:             "Docker Build Cache & Image Cleanup",
		Category:          "developer",
		Detected:          dockerDetected,
		RequiresElevation: false,
		Reversible:        false,
		Summary:           dockerSummary,
		Steps: []string{
			"Run 'docker system df' to inspect exact build cache and image usage.",
			"Run 'docker builder prune' to reclaim rebuildable cache layers without removing volumes.",
			"Optionally set a buildkit garbage-collection cap in Docker Desktop settings.",
		},
		Command: "docker system df && docker builder prune",
		Warning: "Never run 'docker system prune --volumes' unless you want to delete database volumes.",
	})

	// 2. WSL2 virtual disk compaction
	var vhdxBytes int64
	var vhdxPaths []string
	if dirs.LocalAppData != "" {
		matches, _ := filepath.Glob(filepath.Join(dirs.LocalAppData, "Packages", "*", "LocalState", "ext4.vhdx"))
		for _, p := range matches {
			if info, err := os.Stat(p); err == nil {
				vhdxBytes += info.Size()
				vhdxPaths = append(vhdxPaths, p)
			}
		}
		if dockerVHDX := filepath.Join(dirs.LocalAppData, "Docker", "wsl", "data", "ext4.vhdx"); fileExists(dockerVHDX) {
			if info, err := os.Stat(dockerVHDX); err == nil {
				vhdxBytes += info.Size()
				vhdxPaths = append(vhdxPaths, dockerVHDX)
			}
		}
	}
	wslSummary := "No WSL2 ext4.vhdx virtual disks detected."
	if len(vhdxPaths) > 0 {
		wslSummary = fmt.Sprintf("Found %d WSL2 virtual disk(s) totaling %s. WSL disks grow automatically and rarely shrink without compaction.", len(vhdxPaths), fmtBytes(vhdxBytes))
	}
	workflows = append(workflows, Workflow{
		ID:                "wsl-compact",
		Title:             "WSL2 Virtual Disk Compaction",
		Category:          "developer",
		Detected:          len(vhdxPaths) > 0,
		EstimatedBytes:    vhdxBytes,
		RequiresElevation: true,
		Reversible:        true,
		Summary:           wslSummary,
		Steps: []string{
			"Shut down all running WSL distributions: 'wsl --shutdown'",
			"Open an elevated PowerShell and compact the target VHDX file (or use diskpart 'compact vdisk').",
			"Restart WSL normally; Linux files remain intact.",
		},
		Command: wslCompactCmd(vhdxPaths),
		Warning: "Compacting requires WSL shutdown and administrator privileges.",
	})

	// 3. Windows hibernation file (hiberfil.sys)
	var hiberSize int64
	if dirs.SystemDrive != "" {
		hiberPath := filepath.Join(dirs.SystemDrive, "hiberfil.sys")
		if info, err := os.Stat(hiberPath); err == nil {
			hiberSize = info.Size()
		}
	}
	hiberSummary := "Hibernation file not detected or inaccessible without elevation."
	if hiberSize > 0 {
		hiberSummary = fmt.Sprintf("hiberfil.sys occupies %s on %s. Disabling hibernation frees this space immediately.", fmtBytes(hiberSize), dirs.SystemDrive)
	}
	workflows = append(workflows, Workflow{
		ID:                "windows-hibernation",
		Title:             "Windows Hibernation Configuration",
		Category:          "windows",
		Detected:          hiberSize > 0,
		EstimatedBytes:    hiberSize,
		RequiresElevation: true,
		Reversible:        true,
		Summary:           hiberSummary,
		Steps: []string{
			"Run 'powercfg /h off' in an elevated terminal to remove hiberfil.sys.",
			"Re-enable anytime using 'powercfg /h on'.",
		},
		Command: "powercfg /h off",
		Warning: "Disables Windows Hibernate and Fast Startup.",
	})

	// 4. Package manager & browser cache retention policy
	workflows = append(workflows, Workflow{
		ID:                "cache-limits",
		Title:             "Preventive Cache Retention Caps",
		Category:          "developer",
		Detected:          true,
		RequiresElevation: false,
		Reversible:        true,
		Summary:           "Limit recurring growth by configuring package manager cache pruning and browser disk cache caps.",
		Steps: []string{
			"Use 'pnpm store prune' periodically to remove unreferenced packages.",
			"Use 'uv cache prune' or 'pip cache purge' after upgrading Python environments.",
			"Set 'go clean -cache' or relocate GOCACHE if your OS SSD runs low.",
		},
		Command: "pnpm store prune; uv cache prune; go clean -cache",
		Warning: "Next offline builds may need to re-download removed packages.",
	})

	return workflows, nil
}

func wslCompactCmd(paths []string) string {
	if len(paths) == 0 {
		return "wsl --shutdown"
	}
	return fmt.Sprintf(`wsl --shutdown; Optimize-VHD -Path "%s" -Mode Full`, strings.ReplaceAll(paths[0], `"`, ""))
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func fmtBytes(b int64) string {
	if b <= 0 {
		return "0 B"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit && exp < 4; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGT"[exp])
}
