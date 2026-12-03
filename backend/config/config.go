package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Theme values supported by the UI.
const (
	ThemeSystem = "system"
	ThemeDark   = "dark"
	ThemeLight  = "light"
)

// Config holds persisted user preferences and safety policies.
type Config struct {
	Theme                   string   `json:"theme"`
	LaunchOnStartup         bool     `json:"launch_on_startup"`
	ScanExclusions          []string `json:"scan_exclusions"`
	ProtectedPaths          []string `json:"protected_paths"`
	ConfirmTier1Cleanup     bool     `json:"confirm_tier1_cleanup"`
	AIEnabled               bool     `json:"ai_enabled"`
	SelectedModelID         string   `json:"selected_model_id"`
	QuarantineRetentionDays int      `json:"quarantine_retention_days"`
	QuarantineMaxGB         int      `json:"quarantine_max_gb"`
	LeakMonitorEnabled      bool     `json:"leak_monitor_enabled"`
	MemoryRetentionEnabled  bool     `json:"memory_retention_enabled"`
	ScanConcurrency         int      `json:"scan_concurrency"`
	RuleAutoUpdate          bool     `json:"rule_auto_update"`
}

// DefaultConfig returns safe initial defaults aligned with the PRD.
func DefaultConfig() Config {
	return Config{
		Theme:                   ThemeDark,
		LaunchOnStartup:         false,
		ScanExclusions:          []string{},
		ProtectedPaths:          []string{},
		ConfirmTier1Cleanup:     true,
		AIEnabled:               false,
		SelectedModelID:         "",
		QuarantineRetentionDays: 14,
		QuarantineMaxGB:         10,
		LeakMonitorEnabled:      true,
		MemoryRetentionEnabled:  true,
		ScanConcurrency:         4,
		RuleAutoUpdate:          false,
	}
}

// Manager loads, validates, and atomically persists application configuration.
type Manager struct {
	mu         sync.RWMutex
	configPath string
	current    Config
}

// NewManager creates a config Manager bound to <baseDir>/config.json and loads existing state.
func NewManager(baseDir string) (*Manager, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}

	m := &Manager{
		configPath: filepath.Join(baseDir, "config.json"),
		current:    DefaultConfig(),
	}

	if err := m.Load(); err != nil {
		return nil, err
	}
	return m, nil
}

// ConfigPath returns the path to config.json.
func (m *Manager) ConfigPath() string {
	return m.configPath
}

// Load reads config.json from disk, creating it with defaults if missing.
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			def := DefaultConfig()
			m.current = def
			return m.saveLocked(def)
		}
		return fmt.Errorf("read config: %w", err)
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	normalized, err := ValidateAndNormalize(cfg)
	if err != nil {
		return err
	}
	m.current = normalized
	return nil
}

// Get returns a copy of the current configuration.
func (m *Manager) Get() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cp := m.current
	cp.ScanExclusions = append([]string(nil), m.current.ScanExclusions...)
	cp.ProtectedPaths = append([]string(nil), m.current.ProtectedPaths...)
	return cp
}

// Update validates and atomically persists a new configuration.
func (m *Manager) Update(cfg Config) (Config, error) {
	normalized, err := ValidateAndNormalize(cfg)
	if err != nil {
		return Config{}, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.saveLocked(normalized); err != nil {
		return Config{}, err
	}
	m.current = normalized
	return m.GetLocked(), nil
}

func (m *Manager) GetLocked() Config {
	cp := m.current
	cp.ScanExclusions = append([]string(nil), m.current.ScanExclusions...)
	cp.ProtectedPaths = append([]string(nil), m.current.ProtectedPaths...)
	return cp
}

func (m *Manager) saveLocked(cfg Config) error {
	payload, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	tmpPath := m.configPath + ".tmp"
	if err := os.WriteFile(tmpPath, payload, 0o600); err != nil {
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := os.Rename(tmpPath, m.configPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}

// ValidateAndNormalize checks bounds and cleans path lists.
func ValidateAndNormalize(cfg Config) (Config, error) {
	switch cfg.Theme {
	case ThemeSystem, ThemeDark, ThemeLight:
	case "":
		cfg.Theme = ThemeDark
	default:
		return Config{}, fmt.Errorf("invalid theme %q: must be system, dark, or light", cfg.Theme)
	}

	if cfg.QuarantineRetentionDays < 1 || cfg.QuarantineRetentionDays > 365 {
		return Config{}, fmt.Errorf("quarantine_retention_days must be between 1 and 365")
	}
	if cfg.QuarantineMaxGB < 1 || cfg.QuarantineMaxGB > 500 {
		return Config{}, fmt.Errorf("quarantine_max_gb must be between 1 and 500")
	}
	if cfg.ScanConcurrency < 1 || cfg.ScanConcurrency > 32 {
		return Config{}, fmt.Errorf("scan_concurrency must be between 1 and 32")
	}

	cfg.ScanExclusions = cleanUniquePaths(cfg.ScanExclusions)
	cfg.ProtectedPaths = cleanUniquePaths(cfg.ProtectedPaths)
	cfg.SelectedModelID = strings.TrimSpace(cfg.SelectedModelID)
	return cfg, nil
}

func cleanUniquePaths(paths []string) []string {
	seen := make(map[string]struct{}, len(paths))
	out := make([]string, 0, len(paths))
	for _, raw := range paths {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		cleaned := filepath.Clean(trimmed)
		key := strings.ToLower(cleaned)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, cleaned)
	}
	return out
}
