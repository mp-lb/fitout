package manifest

// Shorthand maps "<key>: <value>" to a built-in kind and the parameter the
// value fills. `flatpak: org.signal.Signal` is kind flatpak, id
// org.signal.Signal. The 0.2 format is this shorthand.
var Shorthand = map[string]struct{ Kind, Param string }{
	"flatpak": {"flatpak", "id"},
	"cask":    {"cask", "id"},
	"brew":    {"brew", "id"},
	"mise":    {"mise-tool", "tool"},
	"npm":     {"npm", "package"},
}
