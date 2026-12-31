package relocator

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
)

// Recommendation proposes moving a relocatable workload from a constrained drive to a roomier drive.
type Recommendation struct {
	ID               string `json:"id"`
	Workload         string `json:"workload"`
	SourcePath       string `json:"source_path"`
	SourceDrive      string `json:"source_drive"`
	DestDrive        string `json:"dest_drive"`
	SuggestedDest    string `json:"suggested_dest"`
	SizeBytes        int64  `json:"size_bytes"`
	Method           string `json:"method"` // app_native | env_var
	EnvVarName       string `json:"env_var_name"`
	PerformanceNote  string `json:"performance_note"`
	CommandPreview   string `json:"command_preview"`
	RollbackGuidance string `json:"rollback_guidance"`
}

// Advisor inspects connected drives and relocatable developer/creator/AI directories.
type Advisor struct {
	os platform.OSAdapter
	db *database.DB
}

// NewAdvisor constructs an Intelligent Storage Relocation Advisor.
func NewAdvisor(osAdapter platform.OSAdapter, db *database.DB) *Advisor {
	return &Advisor{os: osAdapter, db: db}
}

// Recommend detects constrained drives and returns app-native cross-drive relocation suggestions.
func (a *Advisor) Recommend() ([]Recommendation, error) {
	drives, err := a.os.ListDrives()
	if err != nil {
		return nil, err
	}
	dirs, err := a.os.GetUserDirectories()
	if err != nil {
		return nil, err
	}

	var fixed []platform.DriveInfo
	for _, d := range drives {
		if d.DriveType == "fixed" {
			fixed = append(fixed, d)
		}
	}
	if len(fixed) < 2 {
		return nil, nil // Relocation requires at least two fixed drives.
	}

	// Pick the fixed drive with the most available space as preferred destination.
	sort.Slice(fixed, func(i, j int) bool {
		return fixed[i].AvailableBytes > fixed[j].AvailableBytes
	})
	destDrive := fixed[0]

	candidates := []struct {
		workload   string
		path       string
		envVar     string
		leaf       string
		cmdFmt     string
		rollback   string
		perfNote   string
	}{
		{
			workload: "Android SDK",
			path:     filepath.Join(dirs.LocalAppData, "Android", "Sdk"),
			envVar:   "ANDROID_HOME",
			leaf:     `DevCache\Android\Sdk`,
			cmdFmt:   `setx ANDROID_HOME "%s"`,
			rollback: `Move the folder back and run setx ANDROID_HOME "%s"`,
			perfNote: "Keep on an SSD if possible; HDD slows emulator boot times.",
		},
		{
			workload: "Hugging Face Hub Cache",
			path:     filepath.Join(dirs.UserProfile, ".cache", "huggingface"),
			envVar:   "HF_HOME",
			leaf:     `AIMetrics\huggingface`,
			cmdFmt:   `setx HF_HOME "%s"`,
			rollback: `Revert HF_HOME env var and move directory back.`,
			perfNote: "Large model reads benefit from NVMe/SSD; HDD increases cold model load time.",
		},
		{
			workload: "Ollama Models",
			path:     filepath.Join(dirs.UserProfile, ".ollama", "models"),
			envVar:   "OLLAMA_MODELS",
			leaf:     `AIModels\ollama`,
			cmdFmt:   `setx OLLAMA_MODELS "%s"`,
			rollback: `Restart Ollama after reverting OLLAMA_MODELS.`,
			perfNote: "Models stay in RAM/VRAM once loaded; secondary SSD is ideal.",
		},
		{
			workload: "npm Package Cache",
			path:     filepath.Join(dirs.LocalAppData, "npm-cache"),
			envVar:   "npm_config_cache",
			leaf:     `DevCache\npm-cache`,
			cmdFmt:   `npm config set cache "%s" --global`,
			rollback: `npm config delete cache --global`,
			perfNote: "Minimal performance impact on any fixed drive.",
		},
		{
			workload: "Gradle Caches",
			path:     filepath.Join(dirs.UserProfile, ".gradle"),
			envVar:   "GRADLE_USER_HOME",
			leaf:     `DevCache\gradle`,
			cmdFmt:   `setx GRADLE_USER_HOME "%s"`,
			rollback: `Revert GRADLE_USER_HOME and move folder back.`,
			perfNote: "Prefer SSD for faster Android/JVM incremental builds.",
		},
	}

	var recs []Recommendation
	for _, c := range candidates {
		if c.path == "" {
			continue
		}
		srcVol := strings.ToUpper(filepath.VolumeName(c.path))
		dstVol := strings.ToUpper(filepath.VolumeName(destDrive.DrivePath))
		if srcVol == "" || srcVol == dstVol {
			continue
		}
		if _, err := os.Stat(c.path); err != nil {
			continue
		}
		sz := measureDir(c.path)
		if sz < 100*1024*1024 { // only recommend relocating >= 100 MiB
			continue
		}
		dstPath := filepath.Join(destDrive.DrivePath, c.leaf)
		cmd := fmt.Sprintf(c.cmdFmt, dstPath)
		rb := c.rollback
		if strings.Contains(rb, "%s") {
			rb = fmt.Sprintf(rb, c.path)
		}

		recs = append(recs, Recommendation{
			ID:               newID("rel"),
			Workload:         c.workload,
			SourcePath:       c.path,
			SourceDrive:      srcVol + `\`,
			DestDrive:        destDrive.DrivePath,
			SuggestedDest:    dstPath,
			SizeBytes:        sz,
			Method:           "env_var",
			EnvVarName:       c.envVar,
			PerformanceNote:  c.perfNote,
			CommandPreview:   cmd,
			RollbackGuidance: rb,
		})
	}

	sort.Slice(recs, func(i, j int) bool { return recs[i].SizeBytes > recs[j].SizeBytes })
	return recs, nil
}

// RecordGuidedRelocation logs an approved relocation plan into SQLite relocation_history.
func (a *Advisor) RecordGuidedRelocation(rec Recommendation, status string) error {
	if a.db == nil {
		return nil
	}
	_, err := a.db.SQL().Exec(`
		INSERT INTO relocation_history (
			relocation_id, app_or_target, source_path, dest_path, method, size_bytes, status, rollback_info_json, timestamp
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		newID("reloc"),
		rec.Workload,
		rec.SourcePath,
		rec.SuggestedDest,
		rec.Method,
		rec.SizeBytes,
		status,
		fmt.Sprintf(`{"env_var":%q,"rollback":%q}`, rec.EnvVarName, rec.RollbackGuidance),
		time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func measureDir(root string) int64 {
	var total int64
	_ = filepath.Walk(root, func(_ string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		total += info.Size()
		return nil
	})
	return total
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
