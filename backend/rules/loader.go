package rules

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadFromFS walks an fs.FS (such as embedded rules) and loads/validates all .yaml/.yml rules.
func LoadFromFS(fsys fs.FS) ([]Rule, error) {
	var loaded []Rule
	seenIDs := make(map[string]bool)

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}

		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return fmt.Errorf("read rule %s: %w", path, err)
		}

		var r Rule
		if err := yaml.Unmarshal(data, &r); err != nil {
			return fmt.Errorf("parse rule %s: %w", path, err)
		}
		if err := ValidateRule(r); err != nil {
			return fmt.Errorf("validate rule %s: %w", path, err)
		}
		if seenIDs[r.ID] {
			return fmt.Errorf("duplicate rule id %q in %s", r.ID, path)
		}
		seenIDs[r.ID] = true
		loaded = append(loaded, r)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(loaded, func(i, j int) bool {
		if loaded[i].Category != loaded[j].Category {
			return loaded[i].Category < loaded[j].Category
		}
		return loaded[i].ID < loaded[j].ID
	})
	return loaded, nil
}

// LoadFromDir loads and validates all YAML rules from a directory on disk.
func LoadFromDir(dir string) ([]Rule, error) {
	return LoadFromFS(os.DirFS(dir))
}

// FilterForOS returns enabled rules targeting the specified OS (e.g. "windows").
func FilterForOS(all []Rule, targetOS string) []Rule {
	out := make([]Rule, 0, len(all))
	for _, r := range all {
		if !r.Enabled {
			continue
		}
		for _, osTarget := range r.OSTargets {
			if strings.EqualFold(osTarget, targetOS) {
				out = append(out, r)
				break
			}
		}
	}
	return out
}
