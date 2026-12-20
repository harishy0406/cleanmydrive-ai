package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ModelSpec describes a curated quantized local GGUF model.
type ModelSpec struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Family        string `json:"family"`
	FileName      string `json:"file_name"`
	SizeLabel     string `json:"size_label"`
	SizeBytes     int64  `json:"size_bytes"`
	RAMRequiredGB int    `json:"ram_required_gb"`
	Quantization  string `json:"quantization"`
	License       string `json:"license"`
	DownloadURL   string `json:"download_url"`
	SHA256        string `json:"sha256"`
	Description   string `json:"description"`
	Installed     bool   `json:"installed"`
	LocalPath     string `json:"local_path"`
}

// DownloadProgress reports progress while fetching a GGUF file.
type DownloadProgress struct {
	ModelID         string  `json:"model_id"`
	DownloadedBytes int64   `json:"downloaded_bytes"`
	TotalBytes      int64   `json:"total_bytes"`
	Percent         float64 `json:"percent"`
}

var defaultCatalog = []ModelSpec{
	{
		ID:            "qwen2.5-1.5b-instruct-q4_k_m",
		Name:          "Qwen 2.5 1.5B Instruct",
		Family:        "Qwen",
		FileName:      "qwen2.5-1.5b-instruct-q4_k_m.gguf",
		SizeLabel:     "~1.1 GB",
		SizeBytes:     1_117_320_736,
		RAMRequiredGB: 4,
		Quantization:  "Q4_K_M",
		License:       "Apache-2.0",
		DownloadURL:   "https://huggingface.co/Qwen/Qwen2.5-1.5B-Instruct-GGUF/resolve/main/qwen2.5-1.5b-instruct-q4_k_m.gguf",
		Description:   "Lightweight and fast for explaining folders and answering storage questions on laptops.",
	},
	{
		ID:            "qwen2.5-3b-instruct-q4_k_m",
		Name:          "Qwen 2.5 3B Instruct",
		Family:        "Qwen",
		FileName:      "qwen2.5-3b-instruct-q4_k_m.gguf",
		SizeLabel:     "~2.1 GB",
		SizeBytes:     2_104_932_768,
		RAMRequiredGB: 6,
		Quantization:  "Q4_K_M",
		License:       "Apache-2.0",
		DownloadURL:   "https://huggingface.co/Qwen/Qwen2.5-3B-Instruct-GGUF/resolve/main/qwen2.5-3b-instruct-q4_k_m.gguf",
		Description:   "Stronger reasoning quality for storage analysis and structured JSON explanations.",
	},
	{
		ID:            "phi-3.5-mini-instruct-q4_k_m",
		Name:          "Phi-3.5 Mini Instruct",
		Family:        "Microsoft Phi",
		FileName:      "Phi-3.5-mini-instruct-Q4_K_M.gguf",
		SizeLabel:     "~2.4 GB",
		SizeBytes:     2_393_232_064,
		RAMRequiredGB: 6,
		Quantization:  "Q4_K_M",
		License:       "MIT",
		DownloadURL:   "https://huggingface.co/bartowski/Phi-3.5-mini-instruct-GGUF/resolve/main/Phi-3.5-mini-instruct-Q4_K_M.gguf",
		Description:   "Compact Microsoft reasoning model well suited for technical developer environments.",
	},
	{
		ID:            "gemma-2-2b-it-q4_k_m",
		Name:          "Gemma 2 2B Instruct",
		Family:        "Google Gemma",
		FileName:      "gemma-2-2b-it-Q4_K_M.gguf",
		SizeLabel:     "~1.7 GB",
		SizeBytes:     1_708_582_400,
		RAMRequiredGB: 5,
		Quantization:  "Q4_K_M",
		License:       "Gemma Terms",
		DownloadURL:   "https://huggingface.co/bartowski/gemma-2-2b-it-GGUF/resolve/main/gemma-2-2b-it-Q4_K_M.gguf",
		Description:   "Balanced footprint and crisp natural-language explanations.",
	},
}

// ModelManager manages local GGUF model files inside modelsDir.
type ModelManager struct {
	modelsDir string
}

// NewModelManager creates a ModelManager rooted at modelsDir.
func NewModelManager(modelsDir string) (*ModelManager, error) {
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create models dir: %w", err)
	}
	return &ModelManager{modelsDir: filepath.Clean(modelsDir)}, nil
}

// ModelsDir returns the configured local models directory.
func (m *ModelManager) ModelsDir() string {
	return m.modelsDir
}

// ListCatalog returns all curated models annotated with local installation status.
func (m *ModelManager) ListCatalog() []ModelSpec {
	out := make([]ModelSpec, 0, len(defaultCatalog))
	for _, spec := range defaultCatalog {
		localPath := filepath.Join(m.modelsDir, spec.FileName)
		if info, err := os.Stat(localPath); err == nil && !info.IsDir() {
			spec.Installed = true
			spec.LocalPath = localPath
			spec.SizeBytes = info.Size()
		}
		out = append(out, spec)
	}
	return out
}

// FindModel looks up a model spec by ID.
func (m *ModelManager) FindModel(modelID string) (ModelSpec, bool) {
	for _, spec := range m.ListCatalog() {
		if spec.ID == modelID {
			return spec, true
		}
	}
	return ModelSpec{}, false
}

// DeleteModel removes an installed GGUF file by model ID.
func (m *ModelManager) DeleteModel(modelID string) error {
	spec, ok := m.FindModel(modelID)
	if !ok {
		return fmt.Errorf("model %q not found in catalog", modelID)
	}
	localPath := filepath.Join(m.modelsDir, spec.FileName)
	if _, err := os.Stat(localPath); err != nil {
		return fmt.Errorf("model %q is not installed", modelID)
	}
	return os.Remove(localPath)
}

// DownloadModel fetches a curated GGUF model to disk with optional SHA-256 verification.
func (m *ModelManager) DownloadModel(ctx context.Context, modelID string, onProgress func(DownloadProgress)) (string, error) {
	spec, ok := m.FindModel(modelID)
	if !ok {
		return "", fmt.Errorf("model %q not found in catalog", modelID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.DownloadURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}

	destPath := filepath.Join(m.modelsDir, spec.FileName)
	tmpPath := destPath + ".part"

	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("create temp model file: %w", err)
	}

	hasher := sha256.New()
	total := resp.ContentLength
	var written int64
	buf := make([]byte, 64*1024)

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := out.Write(buf[:n]); wErr != nil {
				_ = out.Close()
				_ = os.Remove(tmpPath)
				return "", wErr
			}
			_, _ = hasher.Write(buf[:n])
			written += int64(n)
			if onProgress != nil {
				pct := 0.0
				if total > 0 {
					pct = (float64(written) / float64(total)) * 100.0
				}
				onProgress(DownloadProgress{
					ModelID:         modelID,
					DownloadedBytes: written,
					TotalBytes:      total,
					Percent:         pct,
				})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = out.Close()
			_ = os.Remove(tmpPath)
			return "", readErr
		}
	}

	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}

	if expected := strings.ToLower(strings.TrimSpace(spec.SHA256)); expected != "" {
		actual := hex.EncodeToString(hasher.Sum(nil))
		if actual != expected {
			_ = os.Remove(tmpPath)
			return "", fmt.Errorf("sha256 mismatch: expected %s got %s", expected, actual)
		}
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}
	return destPath, nil
}
