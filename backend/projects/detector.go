package projects

import (
	"crypto/sha1"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/platform"
)

// ArtifactDir describes a regenerable build/dependency folder inside a project.
type ArtifactDir struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	SizeBytes int64  `json:"size_bytes"`
	Kind      string `json:"kind"` // dependencies | build_output | cache
}

// ProjectFinding summarizes a developer/creator project and its cleanable artifacts.
type ProjectFinding struct {
	ProjectID         string        `json:"project_id"`
	Name              string        `json:"name"`
	Path              string        `json:"path"`
	ProjectType       string        `json:"project_type"` // node | rust | python | go | dotnet | video
	HasGit            bool          `json:"has_git"`
	InactiveDays      int           `json:"inactive_days"`
	LastSourceEdit    string        `json:"last_source_edit"`
	TotalArtifactSize int64         `json:"total_artifact_size"`
	Artifacts         []ArtifactDir `json:"artifacts"`
	Stale             bool          `json:"stale"`
}

var projectMarkers = map[string]string{
	"package.json":   "node",
	"cargo.toml":     "rust",
	"pyproject.toml": "python",
	"go.mod":         "go",
}

var artifactSpecs = map[string]string{
	"node_modules":  "dependencies",
	".venv":         "dependencies",
	"venv":          "dependencies",
	"target":        "build_output",
	"dist":          "build_output",
	"build":         "build_output",
	".next":         "build_output",
	"__pycache__":   "cache",
	".pytest_cache": "cache",
	"cacheclip":     "cache",
}

// Detector scans user project roots for stale projects with large regenerable artifacts.
type Detector struct {
	os platform.OSAdapter
}

// NewDetector constructs a Project Lifecycle Detector.
func NewDetector(osAdapter platform.OSAdapter) *Detector {
	return &Detector{os: osAdapter}
}

// Scan inspects roots (or default user profile/Documents/Desktop) up to depth 4.
func (d *Detector) Scan(staleThresholdDays int, customRoots ...string) ([]ProjectFinding, error) {
	if staleThresholdDays <= 0 {
		staleThresholdDays = 30
	}

	var roots []string
	if len(customRoots) > 0 {
		roots = customRoots
	} else {
		dirs, err := d.os.GetUserDirectories()
		if err != nil {
			return nil, err
		}
		for _, candidate := range []string{
			dirs.Documents,
			dirs.Desktop,
			filepath.Join(dirs.UserProfile, "Projects"),
			filepath.Join(dirs.UserProfile, "source"),
		} {
			if candidate != "" {
				if info, err := os.Stat(candidate); err == nil && info.IsDir() {
					roots = append(roots, candidate)
				}
			}
		}
	}

	seen := make(map[string]bool)
	var findings []ProjectFinding

	for _, root := range roots {
		d.walkForProjects(filepath.Clean(root), 0, 4, staleThresholdDays, seen, &findings)
	}

	sort.Slice(findings, func(i, j int) bool {
		return findings[i].TotalArtifactSize > findings[j].TotalArtifactSize
	})
	return findings, nil
}

func (d *Detector) walkForProjects(
	dir string,
	depth int,
	maxDepth int,
	staleDays int,
	seen map[string]bool,
	out *[]ProjectFinding,
) {
	if depth > maxDepth {
		return
	}
	if d.os != nil {
		if rp, err := d.os.IsReparsePoint(dir); err == nil && rp {
			return
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	var (
		hasGit      bool
		projType    string
		subdirs     []string
		artifactHit []ArtifactDir
	)

	for _, e := range entries {
		nameLower := strings.ToLower(e.Name())
		if e.IsDir() {
			if nameLower == ".git" {
				hasGit = true
				continue
			}
			if kind, isArt := artifactSpecs[nameLower]; isArt {
				artPath := filepath.Join(dir, e.Name())
				sz := measureSize(artPath)
				if sz > 0 {
					artifactHit = append(artifactHit, ArtifactDir{
						Name:      e.Name(),
						Path:      artPath,
						SizeBytes: sz,
						Kind:      kind,
					})
				}
				continue
			}
			if !strings.HasPrefix(nameLower, ".") {
				subdirs = append(subdirs, filepath.Join(dir, e.Name()))
			}
			continue
		}

		if pt, ok := projectMarkers[nameLower]; ok && projType == "" {
			projType = pt
		} else if strings.HasSuffix(nameLower, ".sln") && projType == "" {
			projType = "dotnet"
		} else if (strings.HasSuffix(nameLower, ".prproj") || strings.HasSuffix(nameLower, ".drp")) && projType == "" {
			projType = "video"
		}
	}

	if (hasGit || projType != "") && len(artifactHit) > 0 {
		key := strings.ToLower(filepath.Clean(dir))
		if !seen[key] {
			seen[key] = true
			if projType == "" {
				projType = "git"
			}
			lastEdit := latestSourceEdit(dir)
			inactiveDays := int(time.Since(lastEdit).Hours() / 24)
			if inactiveDays < 0 {
				inactiveDays = 0
			}
			var totalArt int64
			for _, a := range artifactHit {
				totalArt += a.SizeBytes
			}
			*out = append(*out, ProjectFinding{
				ProjectID:         makeID(dir),
				Name:              filepath.Base(dir),
				Path:              dir,
				ProjectType:       projType,
				HasGit:            hasGit,
				InactiveDays:      inactiveDays,
				LastSourceEdit:    lastEdit.UTC().Format(time.RFC3339),
				TotalArtifactSize: totalArt,
				Artifacts:         artifactHit,
				Stale:             inactiveDays >= staleDays,
			})
		}
		// Do not recurse inside an identified project's nested subdirs to avoid double counting.
		return
	}

	for _, sub := range subdirs {
		d.walkForProjects(sub, depth+1, maxDepth, staleDays, seen, out)
	}
}

func latestSourceEdit(projectDir string) time.Time {
	var latest time.Time
	_ = filepath.WalkDir(projectDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		nameLow := strings.ToLower(d.Name())
		if d.IsDir() {
			if nameLow == ".git" {
				return filepath.SkipDir
			}
			if _, isArt := artifactSpecs[nameLow]; isArt {
				return filepath.SkipDir
			}
			return nil
		}
		if fi, err := d.Info(); err == nil {
			if fi.ModTime().After(latest) {
				latest = fi.ModTime()
			}
		}
		return nil
	})
	if latest.IsZero() {
		if fi, err := os.Stat(projectDir); err == nil {
			return fi.ModTime()
		}
		return time.Now()
	}
	return latest
}

func measureSize(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			total += fi.Size()
		}
		return nil
	})
	return total
}

func makeID(path string) string {
	h := sha1.Sum([]byte(strings.ToLower(filepath.Clean(path))))
	return hex.EncodeToString(h[:12])
}
