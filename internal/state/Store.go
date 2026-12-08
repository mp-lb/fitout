package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"go.yaml.in/yaml/v3"
)

// Store keeps one folder per layer that is up:
//
//	<root>/layers/<id>/          the kind's own records (FITOUT_STATE)
//	<root>/layers/<id>/.fitout/  Fitout's record, kind copy, app data list
type Store struct {
	Root string
}

// LayerDir is the layer's state folder, handed to its kind.
func (s Store) LayerDir(id string) string {
	return filepath.Join(s.Root, "layers", id)
}

// MetaDir holds Fitout's own files for the layer.
func (s Store) MetaDir(id string) string {
	return filepath.Join(s.LayerDir(id), ".fitout")
}

// SharedDir holds records shared by every layer of a kind.
func (s Store) SharedDir(kind string) string {
	return filepath.Join(s.Root, "shared", kind)
}

// CacheDir holds downloaded custom kinds.
func (s Store) CacheDir() string {
	return filepath.Join(s.Root, "cache")
}

// Load returns the layer's record, or false if the layer is not up.
func (s Store) Load(id string) (*Record, bool, error) {
	data, err := os.ReadFile(filepath.Join(s.MetaDir(id), "record.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var r Record
	if err := yaml.Unmarshal(data, &r); err != nil {
		return nil, false, fmt.Errorf("layer %s: bad record: %w", id, err)
	}
	return &r, true, nil
}

// Save writes the record, creating the layer's folders.
func (s Store) Save(r *Record) error {
	if err := os.MkdirAll(s.MetaDir(r.ID), 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.MetaDir(r.ID), "record.yaml"), data, 0o644)
}

// Remove deletes the layer's folder: the last step of down.
func (s Store) Remove(id string) error {
	if err := os.RemoveAll(s.LayerDir(id)); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(s.Root, "layers")) // only if empty
	return nil
}

// List returns every recorded layer, sorted by id.
func (s Store) List() ([]*Record, error) {
	entries, err := os.ReadDir(filepath.Join(s.Root, "layers"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var records []*Record
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		r, ok, err := s.Load(e.Name())
		if err != nil {
			return nil, err
		}
		if ok {
			records = append(records, r)
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	return records, nil
}
