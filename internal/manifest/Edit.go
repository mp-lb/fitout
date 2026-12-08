package manifest

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// AddLayer appends a layer (under layers:, or apps: in a 0.2 manifest), keeping comments and formatting, and
// returns the new document. value is the layer's fields, as YAML would hold
// them. It fails if the id is already used.
func AddLayer(data []byte, id string, value any) ([]byte, error) {
	doc, root, err := editable(data)
	if err != nil {
		return nil, err
	}
	if before, err := Parse(data); err == nil && before.Layer(id) != nil {
		return nil, fmt.Errorf("%q is already in the manifest", id)
	}
	section := "layers"
	if mappingValue(root, "layers") == nil && mappingValue(root, "apps") != nil {
		section = "apps"
	}
	sec := mappingValue(root, section)
	if sec == nil || sec.Kind != yaml.MappingNode {
		sec = &yaml.Node{Kind: yaml.MappingNode}
		setMappingValue(root, section, sec)
	}
	var node yaml.Node
	if err := node.Encode(value); err != nil {
		return nil, fmt.Errorf("encode layer: %w", err)
	}
	sec.Content = append(sec.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: id}, &node)
	return write(doc)
}

// RemoveLayer deletes a layer from layers: or apps:.
func RemoveLayer(data []byte, id string) ([]byte, error) {
	doc, root, err := editable(data)
	if err != nil {
		return nil, err
	}
	for _, name := range LayerKeys {
		sec := mappingValue(root, name)
		if sec == nil || sec.Kind != yaml.MappingNode {
			continue
		}
		for i := 0; i+1 < len(sec.Content); i += 2 {
			if sec.Content[i].Value == id {
				sec.Content = append(sec.Content[:i], sec.Content[i+2:]...)
				return write(doc)
			}
		}
	}
	return nil, fmt.Errorf("%q is not in the manifest", id)
}

func editable(data []byte) (*yaml.Node, *yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, nil, fmt.Errorf("parse manifest: %w", err)
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("manifest root must be a mapping")
	}
	return &doc, root, nil
}

func write(doc *yaml.Node) ([]byte, error) {
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("write manifest: %w", err)
	}
	if _, err := Parse(out.Bytes()); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func mappingValue(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

func setMappingValue(mapping *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			mapping.Content[i+1] = value
			return
		}
	}
	mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, value)
}
