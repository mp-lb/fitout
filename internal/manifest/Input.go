package manifest

// Input is a value that belongs to the person or machine rather than the
// manifest (a device name, a git email). Fitout asks for it once, saves the
// answer per machine, and puts it into any layer parameter that says {id}.
type Input struct {
	ID      string
	Ask     string `yaml:"ask"`
	Default string `yaml:"default"`
}
