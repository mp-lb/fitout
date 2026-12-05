package manifest

// Method maps to exactly one Brewfile line. Set one of Cask, Brew or Flatpak.
// Remote and RemoteURL select a non-Flathub Flatpak repository.
type Method struct {
	Cask      string `yaml:"cask,omitempty"`
	Brew      string `yaml:"brew,omitempty"`
	Flatpak   string `yaml:"flatpak,omitempty"`
	Remote    string `yaml:"remote,omitempty"`
	RemoteURL string `yaml:"remote_url,omitempty"`
}
