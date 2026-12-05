package manifest

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// AddApp appends an app to manifest YAML, keeping existing comments and
// formatting, and returns the new document. It fails if the id already exists.
func AddApp(data []byte, id string, app App) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("manifest root must be a mapping")
	}
	apps := mappingValue(root, "apps")
	if apps == nil || apps.Kind == yaml.ScalarNode {
		apps = &yaml.Node{Kind: yaml.MappingNode}
		setMappingValue(root, "apps", apps)
	}
	if mappingValue(apps, id) != nil {
		return nil, fmt.Errorf("app %q already exists", id)
	}
	var value yaml.Node
	if err := value.Encode(app); err != nil {
		return nil, fmt.Errorf("encode app: %w", err)
	}
	apps.Content = append(apps.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: id}, &value)

	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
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
