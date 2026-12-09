package selection

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"go.yaml.in/yaml/v3"
)

// Selection records which apps this computer wants and which it declined, so
// Fitout only asks about apps it has not seen before.
type Selection struct {
	Chosen   []string `yaml:"chosen"`
	Declined []string `yaml:"declined"`
}

// Load reads a saved selection. The second result is false when none exists.
func Load(path string) (*Selection, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Selection{}, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read selection: %w", err)
	}
	var s Selection
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, false, fmt.Errorf("parse selection %s: %w", path, err)
	}
	return &s, true, nil
}

// Save writes the selection, sorted for stable diffs.
func (s *Selection) Save(path string) error {
	sort.Strings(s.Chosen)
	sort.Strings(s.Declined)
	data, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
