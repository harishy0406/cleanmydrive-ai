package footprints

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/rules"
)

// ComponentKind classifies a piece of an application's storage footprint.
type ComponentKind string

const (
	KindInstall    ComponentKind = "install"
	KindProfile    ComponentKind = "profile"
	KindExtensions ComponentKind = "extensions"
	KindCache      ComponentKind = "cache"
)

// AppComponent represents one directory belonging to an application.
type AppComponent struct {
	Label     string        `json:"label"`
	Path      string        `json:"path"`
	SizeBytes int64         `json:"size_bytes"`
	Kind      ComponentKind `json:"kind"`
	Cleanable bool          `json:"cleanable"`
	RiskTier  string        `json:"risk_tier"`
}

// AppFootprint aggregates scattered locations of an application into one unified card.
type AppFootprint struct {
	FootprintID    string         `json:"footprint_id"`
	ScanID         string         `json:"scan_id"`
	AppID          string         `json:"app_id"`
	AppName        string         `json:"app_name"`
	InstallPath    string         `json:"install_path"`
	TotalBytes     int64          `json:"total_bytes"`
	CleanableBytes int64          `json:"cleanable_bytes"`
	Components     []AppComponent `json:"components"`
}

type appSignature struct {
	AppID      string
	AppName    string
	Locations  []locationSpec
}

type locationSpec struct {
	Label     string
	EnvRoot   string // LOCALAPPDATA | APPDATA | USERPROFILE | PROGRAMDATA
	RelPath   string
	Kind      ComponentKind
	Cleanable bool
	RiskTier  string
}

var knownAppSignatures = []appSignature{
	{
		AppID:   "google-chrome",
		AppName: "Google Chrome",
		Locations: []locationSpec{
			{Label: "User Profile & Data", EnvRoot: "LOCALAPPDATA", RelPath: "Google/Chrome/User Data", Kind: KindProfile, Cleanable: false, RiskTier: "protected"},
		},
	},
	{
		AppID:   "microsoft-edge",
		AppName: "Microsoft Edge",
		Locations: []locationSpec{
			{Label: "User Profile & Data", EnvRoot: "LOCALAPPDATA", RelPath: "Microsoft/Edge/User Data", Kind: KindProfile, Cleanable: false, RiskTier: "protected"},
		},
	},
	{
		AppID:   "vscode",
		AppName: "Visual Studio Code",
		Locations: []locationSpec{
			{Label: "Install Files", EnvRoot: "LOCALAPPDATA", RelPath: "Programs/Microsoft VS Code", Kind: KindInstall, Cleanable: false, RiskTier: "protected"},
			{Label: "Extensions", EnvRoot: "USERPROFILE", RelPath: ".vscode/extensions", Kind: KindExtensions, Cleanable: false, RiskTier: "review"},
			{Label: "Workspace & User Config", EnvRoot: "APPDATA", RelPath: "Code/User", Kind: KindProfile, Cleanable: false, RiskTier: "protected"},
			{Label: "Code Cache & Logs", EnvRoot: "APPDATA", RelPath: "Code/Cache", Kind: KindCache, Cleanable: true, RiskTier: "review"},
			{Label: "CachedData", EnvRoot: "APPDATA", RelPath: "Code/CachedData", Kind: KindCache, Cleanable: true, RiskTier: "review"},
		},
	},
	{
		AppID:   "docker-desktop",
		AppName: "Docker Desktop",
		Locations: []locationSpec{
			{Label: "Docker Data & VHDX", EnvRoot: "LOCALAPPDATA", RelPath: "Docker/wsl", Kind: KindProfile, Cleanable: false, RiskTier: "review"},
			{Label: "Docker Logs", EnvRoot: "LOCALAPPDATA", RelPath: "Docker/log", Kind: KindCache, Cleanable: true, RiskTier: "safe"},
		},
	},
	{
		AppID:   "steam",
		AppName: "Steam",
		Locations: []locationSpec{
			{Label: "Steam Client Cache", EnvRoot: "LOCALAPPDATA", RelPath: "Steam", Kind: KindCache, Cleanable: true, RiskTier: "review"},
		},
	},
	{
		AppID:   "obs-studio",
		AppName: "OBS Studio",
		Locations: []locationSpec{
			{Label: "Scenes & Profiles", EnvRoot: "APPDATA", RelPath: "obs-studio/basic", Kind: KindProfile, Cleanable: false, RiskTier: "protected"},
			{Label: "Session Logs", EnvRoot: "APPDATA", RelPath: "obs-studio/logs", Kind: KindCache, Cleanable: true, RiskTier: "safe"},
		},
	},
}

// Detective discovers and aggregates multi-location application footprints.
type Detective struct {
	os platform.OSAdapter
	db *database.DB
}

// NewDetective constructs an App Footprint Detective.
func NewDetective(osAdapter platform.OSAdapter, db *database.DB) *Detective {
	return &Detective{os: osAdapter, db: db}
}

// Analyze builds unified footprints from known app signatures, rule matches, and OS registry installs.
func (d *Detective) Analyze(scanID string, ruleMatches []rules.RuleMatch) ([]AppFootprint, error) {
	dirs, err := d.os.GetUserDirectories()
	if err != nil {
		return nil, err
	}

	installed, _ := d.os.ListInstalledApps()
	installMap := make(map[string]string)
	for _, app := range installed {
		if app.InstallLocation != "" {
			installMap[strings.ToLower(app.Name)] = filepath.Clean(app.InstallLocation)
		}
	}

	// Group cleanable rule matches by normalized AppName.
	matchesByApp := make(map[string][]rules.RuleMatch)
	for _, m := range ruleMatches {
		if m.AppName == "" {
			continue
		}
		key := strings.ToLower(m.AppName)
		matchesByApp[key] = append(matchesByApp[key], m)
	}

	byAppID := make(map[string]*AppFootprint)

	for _, sig := range knownAppSignatures {
		fp := &AppFootprint{
			FootprintID: makeID(scanID, sig.AppID),
			ScanID:      scanID,
			AppID:       sig.AppID,
			AppName:     sig.AppName,
		}

		// Attach registry install location if present.
		if instPath := findInstallPath(sig.AppName, installMap); instPath != "" {
			fp.InstallPath = instPath
			if sz := measureDirSize(instPath); sz > 0 {
				fp.Components = append(fp.Components, AppComponent{
					Label:     "Installation Directory",
					Path:      instPath,
					SizeBytes: sz,
					Kind:      KindInstall,
					Cleanable: false,
					RiskTier:  "protected",
				})
			}
		}

		seenPaths := make(map[string]bool)
		// Add cleanable rule matches first so we can subtract them from parent profile totals.
		var cleanableFromRules int64
		for _, m := range matchesByApp[strings.ToLower(sig.AppName)] {
			seenPaths[strings.ToLower(filepath.Clean(m.Path))] = true
			cleanableFromRules += m.SizeBytes
			fp.Components = append(fp.Components, AppComponent{
				Label:     m.RuleName,
				Path:      m.Path,
				SizeBytes: m.SizeBytes,
				Kind:      KindCache,
				Cleanable: true,
				RiskTier:  string(m.RiskTier),
			})
		}

		for _, loc := range sig.Locations {
			base := resolveEnvDir(loc.EnvRoot, dirs)
			if base == "" {
				continue
			}
			fullPath := filepath.Join(base, filepath.FromSlash(loc.RelPath))
			norm := strings.ToLower(filepath.Clean(fullPath))
			if seenPaths[norm] {
				continue
			}
			if _, err := os.Stat(fullPath); err != nil {
				continue
			}
			sz := measureDirSize(fullPath)
			// Avoid double counting cache subdirectories already accounted for by rule matches.
			if loc.Kind == KindProfile && cleanableFromRules > 0 && sz > cleanableFromRules {
				sz -= cleanableFromRules
			}
			if sz <= 0 {
				continue
			}
			seenPaths[norm] = true
			fp.Components = append(fp.Components, AppComponent{
				Label:     loc.Label,
				Path:      fullPath,
				SizeBytes: sz,
				Kind:      loc.Kind,
				Cleanable: loc.Cleanable,
				RiskTier:  loc.RiskTier,
			})
		}

		if len(fp.Components) > 0 {
			finalizeTotals(fp)
			byAppID[sig.AppID] = fp
		}
	}

	// Include any remaining rule-matched apps not in knownAppSignatures.
	for appKey, appMatches := range matchesByApp {
		already := false
		for _, fp := range byAppID {
			if strings.EqualFold(fp.AppName, appKey) {
				already = true
				break
			}
		}
		if already || len(appMatches) == 0 {
			continue
		}
		appName := appMatches[0].AppName
		appID := strings.ReplaceAll(strings.ToLower(appName), " ", "-")
		fp := &AppFootprint{
			FootprintID: makeID(scanID, appID),
			ScanID:      scanID,
			AppID:       appID,
			AppName:     appName,
		}
		for _, m := range appMatches {
			fp.Components = append(fp.Components, AppComponent{
				Label:     m.RuleName,
				Path:      m.Path,
				SizeBytes: m.SizeBytes,
				Kind:      KindCache,
				Cleanable: true,
				RiskTier:  string(m.RiskTier),
			})
		}
		finalizeTotals(fp)
		byAppID[appID] = fp
	}

	out := make([]AppFootprint, 0, len(byAppID))
	for _, fp := range byAppID {
		out = append(out, *fp)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].TotalBytes > out[j].TotalBytes
	})

	if d.db != nil && scanID != "" && len(out) > 0 {
		if err := d.save(scanID, out); err != nil {
			return out, err
		}
	}
	return out, nil
}

func (d *Detective) save(scanID string, footprints []AppFootprint) error {
	tx, err := d.db.SQL().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, _ = tx.Exec(`DELETE FROM app_footprints WHERE scan_id = ?`, scanID)
	stmt, err := tx.Prepare(`
		INSERT INTO app_footprints (
			footprint_id, scan_id, app_id, app_name, install_path,
			total_bytes, cleanable_bytes, components_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, fp := range footprints {
		compJSON, _ := json.Marshal(fp.Components)
		if _, err := stmt.Exec(
			fp.FootprintID,
			scanID,
			fp.AppID,
			fp.AppName,
			fp.InstallPath,
			fp.TotalBytes,
			fp.CleanableBytes,
			string(compJSON),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func finalizeTotals(fp *AppFootprint) {
	var total, cleanable int64
	for _, c := range fp.Components {
		total += c.SizeBytes
		if c.Cleanable {
			cleanable += c.SizeBytes
		}
	}
	fp.TotalBytes = total
	fp.CleanableBytes = cleanable
}

func findInstallPath(appName string, installMap map[string]string) string {
	target := strings.ToLower(appName)
	if p, ok := installMap[target]; ok {
		return p
	}
	for name, p := range installMap {
		if strings.Contains(name, target) {
			return p
		}
	}
	return ""
}

func resolveEnvDir(env string, dirs platform.UserDirectories) string {
	switch env {
	case "LOCALAPPDATA":
		return dirs.LocalAppData
	case "APPDATA":
		return dirs.AppData
	case "USERPROFILE":
		return dirs.UserProfile
	case "PROGRAMDATA":
		return dirs.ProgramData
	default:
		return ""
	}
}

func measureDirSize(root string) int64 {
	info, err := os.Lstat(root)
	if err != nil {
		return 0
	}
	if !info.IsDir() {
		return info.Size()
	}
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

func makeID(scanID, key string) string {
	h := sha1.Sum([]byte(scanID + "|" + key))
	return hex.EncodeToString(h[:12])
}
