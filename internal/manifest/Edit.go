package manifest

import (
	"bytes"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// AddLayer appends a layer (under layers:, or apps: in a 0.2 manifest) and
// returns the new document. It only inserts the layer's lines: everything
// else stays byte for byte the same. value is the layer's fields, as YAML
// would hold them. It fails if the id is already used.
func AddLayer(data []byte, id string, value any) ([]byte, error) {
	before, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if before.Layer(id) != nil {
		return nil, fmt.Errorf("%q is already in the manifest", id)
	}
	root, err := rootMapping(data)
	if err != nil {
		return nil, err
	}
	var entry bytes.Buffer
	enc := yaml.NewEncoder(&entry)
	enc.SetIndent(2)
	if err := enc.Encode(map[string]any{id: value}); err != nil {
		return nil, fmt.Errorf("encode layer: %w", err)
	}
	lines := splitLines(data)
	section := "layers"
	if mappingValue(root, "layers") == nil && mappingValue(root, "apps") != nil {
		section = "apps"
	}
	key, sec := mappingEntry(root, section)
	var out []string
	switch {
	case sec == nil:
		block := append([]string{section + ":\n"}, indentLines(entry.Bytes(), 2)...)
		out = appendBlock(lines, block)
	case sec.Kind == yaml.MappingNode && sec.Style&yaml.FlowStyle == 0 && len(sec.Content) > 0:
		last := sec.Content[len(sec.Content)-2]
		_, end := entryLines(lines, sec, len(sec.Content)-2, root)
		block := indentLines(entry.Bytes(), last.Column-1)
		if spaced(lines, sec) {
			block = append([]string{"\n"}, block...)
		}
		out = insertLines(lines, end, block)
	case sec.Kind == yaml.ScalarNode && sec.Tag == "!!null" && sec.Value == "":
		out = insertLines(lines, key.Line, indentLines(entry.Bytes(), 2))
	default:
		return nil, fmt.Errorf("%s: is not a block mapping, so Fitout can't add to it; add %q by hand", section, id)
	}
	return checked(out, id, true)
}

// RemoveLayer deletes a layer from layers: or apps: and returns the new
// document. It only deletes the layer's lines (and a comment directly above
// it): everything else stays byte for byte the same.
func RemoveLayer(data []byte, id string) ([]byte, error) {
	root, err := rootMapping(data)
	if err != nil {
		return nil, err
	}
	lines := splitLines(data)
	for _, name := range LayerKeys {
		sec := mappingValue(root, name)
		if sec == nil || sec.Kind != yaml.MappingNode {
			continue
		}
		for i := 0; i+1 < len(sec.Content); i += 2 {
			if sec.Content[i].Value != id {
				continue
			}
			if sec.Style&yaml.FlowStyle != 0 {
				return nil, fmt.Errorf("%s: is a flow mapping, so Fitout can't remove from it; remove %q by hand", name, id)
			}
			start, end := entryLines(lines, sec, i, root)
			// Keep the spacing between what's left: no doubled blank line, and
			// none left at the top of the section or the end of the file.
			blankBefore := start > 0 && blank(lines[start-1])
			blankAfter := end < len(lines) && blank(lines[end])
			switch {
			case blankAfter && (blankBefore || i+2 < len(sec.Content)):
				end++
			case blankBefore && end == len(lines):
				start--
			}
			out := append(append([]string{}, lines[:start]...), lines[end:]...)
			return checked(out, id, false)
		}
	}
	return nil, fmt.Errorf("%q is not in the manifest", id)
}

// entryLines returns the half-open range of line indexes the i-th key of a
// block mapping spans: the comment directly above its key, the key, and its
// value, but not the blank lines or comments that lead into what follows.
func entryLines(lines []string, sec *yaml.Node, i int, root *yaml.Node) (int, int) {
	key := sec.Content[i]
	start := headStart(lines, key)
	end := len(lines)
	if i+2 < len(sec.Content) {
		end = sec.Content[i+2].Line - 1
	} else if next := nextKeyLine(root, key.Line); next > 0 {
		end = next - 1
	}
	for end > key.Line && (blank(lines[end-1]) || commentIndent(lines[end-1]) >= 0 && commentIndent(lines[end-1]) < key.Column) {
		end--
	}
	return start, end
}

// headStart is the index of a key's line, or of the comment directly above it.
func headStart(lines []string, key *yaml.Node) int {
	start := key.Line - 1
	for start > 0 && commentIndent(lines[start-1]) == key.Column-1 {
		start--
	}
	return start
}

// spaced reports whether a block mapping's entries are separated by blank lines.
func spaced(lines []string, sec *yaml.Node) bool {
	for i := 2; i < len(sec.Content); i += 2 {
		if start := headStart(lines, sec.Content[i]); start > 0 && blank(lines[start-1]) {
			return true
		}
	}
	return false
}

// nextKeyLine is the line of the first top-level key after line, or 0.
func nextKeyLine(root *yaml.Node, line int) int {
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Line > line {
			return root.Content[i].Line
		}
	}
	return 0
}

func checked(lines []string, id string, present bool) ([]byte, error) {
	out := []byte(strings.Join(lines, ""))
	m, err := Parse(out)
	if err != nil {
		return nil, err
	}
	if (m.Layer(id) != nil) != present {
		return nil, fmt.Errorf("editing the manifest for %q went wrong; edit it by hand", id)
	}
	return out, nil
}

func rootMapping(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if doc.Kind == 0 {
		return &yaml.Node{Kind: yaml.MappingNode}, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode || root.Style&yaml.FlowStyle != 0 {
		return nil, fmt.Errorf("manifest root must be a block mapping")
	}
	return root, nil
}

// splitLines splits data into lines that keep their line endings.
func splitLines(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	lines := strings.SplitAfter(string(data), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func indentLines(data []byte, n int) []string {
	pad := strings.Repeat(" ", n)
	var out []string
	for _, line := range splitLines(data) {
		out = append(out, pad+line)
	}
	return out
}

func insertLines(lines []string, at int, block []string) []string {
	out := append(append([]string{}, lines[:at]...), block...)
	if at > 0 && !strings.HasSuffix(out[at-1], "\n") {
		out[at-1] += "\n"
	}
	return append(out, lines[at:]...)
}

// appendBlock adds a top-level block at the end, after a blank line.
func appendBlock(lines []string, block []string) []string {
	if len(lines) > 0 && !blank(lines[len(lines)-1]) {
		block = append([]string{"\n"}, block...)
	}
	return insertLines(lines, len(lines), block)
}

func blank(line string) bool {
	return strings.TrimSpace(line) == ""
}

// commentIndent is the 0-based column of a comment-only line, or -1.
func commentIndent(line string) int {
	trimmed := strings.TrimLeft(line, " \t")
	if !strings.HasPrefix(trimmed, "#") {
		return -1
	}
	return len(line) - len(trimmed)
}

func mappingValue(mapping *yaml.Node, key string) *yaml.Node {
	_, value := mappingEntry(mapping, key)
	return value
}

func mappingEntry(mapping *yaml.Node, key string) (*yaml.Node, *yaml.Node) {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i], mapping.Content[i+1]
		}
	}
	return nil, nil
}
