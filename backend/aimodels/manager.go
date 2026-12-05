package aimodels

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/platform"
)

// ModelAsset represents a discovered local AI model or vector store artifact.
type ModelAsset struct {
	ModelEntryID  string   `json:"model_entry_id"`
	ScanID        string   `json:"scan_id"`
	Runtime       string   `json:"runtime"` // ollama | huggingface | lm_studio | gguf | stable_diffusion | vector_db
	ModelName     string   `json:"model_name"`
	Path          string   `json:"path"`
	SizeBytes     int64    `json:"size_bytes"`
	PartialHash   string   `json:"partial_hash"`
	LastAccessed  string   `json:"last_accessed"`
	DependentApps []string `json:"dependent_apps"`
	IsDuplicate   bool     `json:"is_duplicate"`
	DuplicateOf   string   `json:"duplicate_of"`
	RiskTier      string   `json:"risk_tier"` // always "review" (never auto-delete)
}

// InventoryReport summarizes all local AI storage assets.
type InventoryReport struct {
	Assets         []ModelAsset `json:"assets"`
	TotalBytes     int64        `json:"total_bytes"`
	DuplicateBytes int64        `json:"duplicate_bytes"`
	DuplicateCount int          `json:"duplicate_count"`
}

// Manager discovers local AI models, detects duplicates, and maps runtime dependencies.
type Manager struct {
	os platform.OSAdapter
	db *database.DB
}

// NewManager constructs an AI Model Storage Manager.
func NewManager(osAdapter platform.OSAdapter, db *database.DB) *Manager {
	return &Manager{os: osAdapter, db: db}
}

// Scan discovers AI models across standard local runtimes and optional extra roots.
func (m *Manager) Scan(scanID string, extraRoots ...string) (InventoryReport, error) {
	dirs, err := m.os.GetUserDirectories()
	if err != nil {
		return InventoryReport{}, err
	}

	type rootSpec struct {
		runtime string
		app     string
		path    string
	}

	var roots []rootSpec
	if dirs.UserProfile != "" {
		roots = append(roots,
			rootSpec{"ollama", "Ollama", filepath.Join(dirs.UserProfile, ".ollama", "models")},
			rootSpec{"huggingface", "Hugging Face Hub", filepath.Join(dirs.UserProfile, ".cache", "huggingface", "hub")},
			rootSpec{"lm_studio", "LM Studio", filepath.Join(dirs.UserProfile, ".cache", "lm-studio", "models")},
			rootSpec{"lm_studio", "LM Studio", filepath.Join(dirs.UserProfile, ".lmstudio", "models")},
		)
	}
	if hfHome := os.Getenv("HF_HOME"); hfHome != "" {
		roots = append(roots, rootSpec{"huggingface", "Hugging Face Hub", filepath.Join(hfHome, "hub")})
	}
	if ollamaModels := os.Getenv("OLLAMA_MODELS"); ollamaModels != "" {
		roots = append(roots, rootSpec{"ollama", "Ollama", ollamaModels})
	}
	if dirs.LocalAppData != "" {
		roots = append(roots, rootSpec{"gguf", "CleanMyDrive AI", filepath.Join(dirs.LocalAppData, "CleanMyDriveAI", "Models")})
	}
	for _, r := range extraRoots {
		if strings.TrimSpace(r) != "" {
			roots = append(roots, rootSpec{"custom", "Local AI Tool", filepath.Clean(r)})
		}
	}

	seenPaths := make(map[string]bool)
	var assets []ModelAsset

	for _, rs := range roots {
		if _, err := os.Stat(rs.path); err != nil {
			continue
		}
		_ = filepath.WalkDir(rs.path, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}

			ext := strings.ToLower(filepath.Ext(d.Name()))
			isOllamaBlob := rs.runtime == "ollama" && strings.Contains(strings.ToLower(path), "blobs")
			isModelFile := ext == ".gguf" || ext == ".safetensors" || ext == ".ckpt" || ext == ".bin" || ext == ".onnx" || d.Name() == "chroma.sqlite3"
			if !isModelFile && !isOllamaBlob {
				return nil
			}

			info, err := d.Info()
			if err != nil || info.Size() < 1024*1024 { // ignore tiny metadata < 1 MiB unless vector db
				if d.Name() != "chroma.sqlite3" {
					return nil
				}
			}
			if err != nil {
				return nil
			}

			norm := strings.ToLower(filepath.Clean(path))
			if seenPaths[norm] {
				return nil
			}
			seenPaths[norm] = true

			runtimeName := rs.runtime
			if ext == ".safetensors" || ext == ".ckpt" {
				runtimeName = "stable_diffusion"
			} else if d.Name() == "chroma.sqlite3" {
				runtimeName = "vector_db"
			}

			hash, _ := partialSHA256(path, info.Size())
			assets = append(assets, ModelAsset{
				ModelEntryID:  makeID(scanID, path),
				ScanID:        scanID,
				Runtime:       runtimeName,
				ModelName:     inferModelName(path, d.Name(), runtimeName),
				Path:          filepath.Clean(path),
				SizeBytes:     info.Size(),
				PartialHash:   hash,
				LastAccessed:  info.ModTime().UTC().Format(time.RFC3339),
				DependentApps: []string{rs.app},
				RiskTier:      "review",
			})
			return nil
		})
	}

	sort.Slice(assets, func(i, j int) bool {
		return assets[i].SizeBytes > assets[j].SizeBytes
	})

	// Detect exact duplicates via PartialHash.
	firstByHash := make(map[string]string)
	var totalBytes, dupBytes int64
	var dupCount int

	for i := range assets {
		totalBytes += assets[i].SizeBytes
		h := assets[i].PartialHash
		if h == "" {
			continue
		}
		if primaryPath, exists := firstByHash[h]; exists {
			assets[i].IsDuplicate = true
			assets[i].DuplicateOf = primaryPath
			dupBytes += assets[i].SizeBytes
			dupCount++
		} else {
			firstByHash[h] = assets[i].Path
		}
	}

	if m.db != nil && scanID != "" && len(assets) > 0 {
		if err := m.save(scanID, assets); err != nil {
			return InventoryReport{}, err
		}
	}

	return InventoryReport{
		Assets:         assets,
		TotalBytes:     totalBytes,
		DuplicateBytes: dupBytes,
		DuplicateCount: dupCount,
	}, nil
}

func (m *Manager) save(scanID string, assets []ModelAsset) error {
	tx, err := m.db.SQL().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, _ = tx.Exec(`DELETE FROM ai_models_inventory WHERE scan_id = ?`, scanID)
	stmt, err := tx.Prepare(`
		INSERT INTO ai_models_inventory (
			model_entry_id, scan_id, runtime, model_name, path,
			size_bytes, partial_hash, last_accessed, dependent_apps_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, a := range assets {
		appsJSON, _ := json.Marshal(a.DependentApps)
		if _, err := stmt.Exec(
			a.ModelEntryID,
			scanID,
			a.Runtime,
			a.ModelName,
			a.Path,
			a.SizeBytes,
			a.PartialHash,
			a.LastAccessed,
			string(appsJSON),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// partialSHA256 hashes file size + up to 64 KiB from head, middle, and tail for fast duplicate detection.
func partialSHA256(path string, size int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%d|", size)

	const chunk = 64 * 1024
	buf := make([]byte, chunk)
	offsets := []int64{0}
	if size > chunk*2 {
		offsets = append(offsets, size/2-chunk/2)
	}
	if size > chunk {
		offsets = append(offsets, size-chunk)
	}

	for _, off := range offsets {
		if off < 0 {
			off = 0
		}
		n, err := f.ReadAt(buf, off)
		if n > 0 {
			_, _ = h.Write(buf[:n])
		}
		if err != nil && err != io.EOF {
			break
		}
	}
	return hex.EncodeToString(h.Sum(nil)[:16]), nil
}

func inferModelName(fullPath, fileName, runtime string) string {
	if runtime == "huggingface" {
		parts := strings.Split(filepath.ToSlash(fullPath), "/")
		for _, p := range parts {
			if strings.HasPrefix(p, "models--") {
				return strings.ReplaceAll(strings.TrimPrefix(p, "models--"), "--", "/")
			}
		}
	}
	return fileName
}

func makeID(scanID, path string) string {
	h := sha1.Sum([]byte(scanID + "|" + strings.ToLower(filepath.Clean(path))))
	return hex.EncodeToString(h[:12])
}
