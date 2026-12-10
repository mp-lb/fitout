package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/mp-lb/fitout/internal/platform"
	"go.yaml.in/yaml/v3"
)

// Load reads and validates a manifest file.
func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	m, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if abs, err := filepath.Abs(path); err == nil {
		m.Dir = filepath.Dir(abs)
	}
	return m, nil
}

// Parse decodes and validates manifest YAML, rejecting unknown fields.
func Parse(data []byte) (*Manifest, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	m := &Manifest{Kinds: map[string]string{}}
	if doc.Kind == 0 {
		return m, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, errors.New("parse manifest: the top level must be a mapping")
	}
	var errs []error
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := root.Content[i].Value, root.Content[i+1]
		switch {
		case key == "kinds":
			errs = append(errs, value.Decode(&m.Kinds))
		case key == "inputs":
			inputs, err := parseInputs(value)
			errs = append(errs, err)
			m.Inputs = inputs
		case key == "restart":
			errs = append(errs, value.Decode(&m.Restart))
		case key == "junk":
			errs = append(errs, value.Decode(&m.Junk))
		case key == "tools" && value.Kind == yaml.SequenceNode:
			errs = append(errs, value.Decode(&m.LegacyTools))
		case isSection(key):
			layers, err := parseSection(key, value)
			errs = append(errs, err)
			m.Layers = append(m.Layers, layers...)
		default:
			errs = append(errs, fmt.Errorf("line %d: unknown field %q", root.Content[i].Line, key))
		}
	}
	m.Layers = append(m.Layers, legacyToolLayers(m.LegacyTools)...)
	if err := errors.Join(errs...); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if err := Validate(m); err != nil {
		return nil, err
	}
	return m, nil
}

func isSection(key string) bool {
	for _, s := range LayerKeys {
		if s == key {
			return true
		}
	}
	return false
}

func parseSection(section string, node *yaml.Node) ([]*Layer, error) {
	if node.Kind == yaml.ScalarNode && node.Tag == "!!null" {
		return nil, nil
	}
	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: must be a mapping of layer ids", section)
	}
	var layers []*Layer
	var errs []error
	for i := 0; i+1 < len(node.Content); i += 2 {
		id := node.Content[i].Value
		l, err := parseLayer(node.Content[i+1])
		if err != nil {
			errs = append(errs, fmt.Errorf("%s.%s: %w", section, id, err))
			continue
		}
		l.ID, l.Section = id, section
		layers = append(layers, l)
	}
	return layers, errors.Join(errs...)
}

func parseLayer(node *yaml.Node) (*Layer, error) {
	if node.Kind != yaml.MappingNode {
		return nil, errors.New("must be a mapping")
	}
	l := &Layer{}
	rest := map[string]*yaml.Node{}
	var order []string
	var errs []error
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i].Value, node.Content[i+1]
		var err error
		switch key {
		case "name":
			err = value.Decode(&l.Name)
		case "url":
			err = value.Decode(&l.URL)
		case "platforms":
			err = value.Decode(&l.Platforms)
		case "needs":
			err = value.Decode(&l.Needs)
		case "tags":
			err = value.Decode(&l.Tags)
		case "cleanup":
			err = value.Decode(&l.Cleanup)
		case "owns":
			err = value.Decode(&l.Owns)
		case "default":
			err = value.Decode(&l.Default)
		case "finish":
			err = value.Decode(&l.Finish)
		case "restart":
			err = value.Decode(&l.Restart)
		case "hardware":
			err = decodeStrict(value, &l.Hardware)
		case "linux":
			l.Linux, err = parseSpecNode(value)
		case "macos":
			l.MacOS, err = parseSpecNode(value)
		default:
			rest[key] = value
			order = append(order, key)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", key, err))
		}
	}
	spec, err := parseSpec(rest, order)
	errs = append(errs, err)
	l.Spec = spec
	return l, errors.Join(errs...)
}

func parseSpecNode(node *yaml.Node) (*Spec, error) {
	if node.Kind != yaml.MappingNode {
		return nil, errors.New("must be a mapping")
	}
	rest := map[string]*yaml.Node{}
	var order []string
	for i := 0; i+1 < len(node.Content); i += 2 {
		rest[node.Content[i].Value] = node.Content[i+1]
		order = append(order, node.Content[i].Value)
	}
	spec, err := parseSpec(rest, order)
	if err == nil && spec == nil {
		err = errors.New("set a kind (for example flatpak: <app id>)")
	}
	return spec, err
}

// parseSpec turns the keys that aren't common layer fields into a kind and
// its parameters: `kind:` plus parameters, or a shorthand key.
func parseSpec(fields map[string]*yaml.Node, order []string) (*Spec, error) {
	if len(fields) == 0 {
		return nil, nil
	}
	params := map[string]string{}
	for _, key := range order {
		v := fields[key]
		if v.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("%s: parameters must be single values", key)
		}
		params[key] = v.Value
	}
	if kind, ok := params["kind"]; ok {
		delete(params, "kind")
		return &Spec{Kind: kind, Params: params}, nil
	}
	// An inline layer: up: and down: shell commands.
	if _, ok := params["up"]; ok {
		return &Spec{Kind: "sh", Params: params}, nil
	}
	var short []string
	for key := range params {
		if _, ok := Shorthand[key]; ok {
			short = append(short, key)
		}
	}
	sort.Strings(short)
	switch len(short) {
	case 1:
		s := Shorthand[short[0]]
		value := params[short[0]]
		delete(params, short[0])
		params[s.Param] = value
		return &Spec{Kind: s.Kind, Params: params}, nil
	case 0:
		return nil, fmt.Errorf("unknown field %s (or missing kind:)", strconv.Quote(order[0]))
	default:
		return nil, fmt.Errorf("set exactly one of %v, or use kind:", short)
	}
}

// legacyToolLayers turns the 0.2 `tools:` list into brew layers on macOS.
func legacyToolLayers(tools []string) []*Layer {
	var layers []*Layer
	for _, t := range tools {
		layers = append(layers, &Layer{
			ID: t, Section: "layers", Default: true, Tags: []string{"tools"},
			Platforms: []platform.OS{platform.MacOS},
			MacOS:     &Spec{Kind: "brew", Params: map[string]string{"id": t}},
		})
	}
	return layers
}

// parseInputs reads inputs: in file order. Each needs ask:.
func parseInputs(value *yaml.Node) ([]Input, error) {
	if value.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("line %d: inputs must be a mapping", value.Line)
	}
	var inputs []Input
	var errs []error
	for i := 0; i+1 < len(value.Content); i += 2 {
		in := Input{ID: value.Content[i].Value}
		if err := value.Content[i+1].Decode(&in); err != nil {
			errs = append(errs, fmt.Errorf("input %s: %w", in.ID, err))
			continue
		}
		in.ID = value.Content[i].Value
		if in.Ask == "" {
			errs = append(errs, fmt.Errorf("input %s: needs ask:", in.ID))
			continue
		}
		inputs = append(inputs, in)
	}
	return inputs, errors.Join(errs...)
}

// decodeStrict decodes node into out, rejecting fields out doesn't have.
func decodeStrict(node *yaml.Node, out any) error {
	data, err := yaml.Marshal(node)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	return dec.Decode(out)
}
