package manifest

// Manifest declares the apps and CLI tools a workstation should have.
type Manifest struct {
	Apps  map[string]App `yaml:"apps"`
	Tools []string       `yaml:"tools,omitempty"`
}
