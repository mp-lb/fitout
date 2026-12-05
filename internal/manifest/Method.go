package manifest

// Method is one native install command. Set one of Cask, Brew or Flatpak.
// Ref is an optional .flatpakref URL for apps hosted outside Flathub.
type Method struct {
	Cask    string `yaml:"cask,omitempty"`
	Brew    string `yaml:"brew,omitempty"`
	Flatpak string `yaml:"flatpak,omitempty"`
	Ref     string `yaml:"ref,omitempty"`
}
