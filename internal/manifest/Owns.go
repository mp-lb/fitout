package manifest

// Owns lists paths a tool keeps things in, beyond what a layer's up records
// itself. Safe paths hold what the tool can make again (caches, downloaded
// versions): down deletes them if they didn't exist before up. Data paths may
// hold something the user made or configured (history, logins): uninstall
// only offers them, default no. A kind declares them in kind.yaml, a layer in
// the manifest (for generic kinds, where the paths depend on the tool).
//
// A path may use {param} for a layer parameter and ~ for the home folder.
type Owns struct {
	Safe []string `yaml:"safe,omitempty"`
	Data []string `yaml:"data,omitempty"`
}
