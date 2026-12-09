// Package docs holds Fitout's built-in documentation: what Fitout does and
// how to use it, printed by `fitout docs [topic]`.
package docs

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	registry "github.com/mp-lb/fitout/kinds"
)

//go:embed *.md
var pages embed.FS

// Topics lists the topics `fitout docs` knows, besides the overview.
var Topics = []string{"manifest", "kinds", "custom-kinds"}

// Page returns a topic's text; "" is the overview.
func Page(topic string) (string, error) {
	switch topic {
	case "", "overview":
		return read("overview.md")
	case "kinds":
		return Kinds()
	}
	for _, t := range Topics {
		if t == topic {
			return read(topic + ".md")
		}
	}
	return "", fmt.Errorf("no docs topic %q; topics: %s", topic, strings.Join(Topics, ", "))
}

func read(name string) (string, error) {
	data, err := pages.ReadFile(name)
	return string(data), err
}

// builtins are the kinds compiled into Fitout.
var builtins = []struct{ name, about, params string }{
	{"flatpak", "A Flatpak app from Flathub, for your user. Down uninstalls it, and the Flathub remote if Fitout added it and nothing else uses it.", "id (required), ref (a .flatpakref URL, for vendor repos)"},
	{"brew", "A Homebrew formula (macOS). Down uninstalls it.", "id (required)"},
	{"cask", "A Homebrew cask (macOS). Down uninstalls it.", "id (required)"},
	{"sh", "Shell commands given in the manifest.", "up, down (required), check (exits 0 when done), root (yes: uses sudo)"},
	{"user", "A step done by hand: up shows msg and waits; skipped if check passes.", "msg (required), check, undo (shown on down)"},
}

// Kinds describes every built-in and registry kind.
func Kinds() (string, error) {
	var b strings.Builder
	b.WriteString("# Kinds\n\nBuilt in:\n\n")
	for _, k := range builtins {
		fmt.Fprintf(&b, "## %s\n\n%s\n\nParameters: %s\n\n", k.name, k.about, k.params)
	}
	b.WriteString("From the registry (fetched when a layer uses one):\n\n")
	files, err := fs.Glob(registry.Files, "*/kind.yaml")
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	for _, f := range files {
		data, err := registry.Files.ReadFile(f)
		if err != nil {
			return "", err
		}
		b.WriteString(describe(path.Dir(f), string(data)))
	}
	b.WriteString("Write your own: fitout docs custom-kinds\n")
	return b.String(), nil
}

// describe turns a kind.yaml into a section: its header comment, then its
// parameters with their line comments.
func describe(name, src string) string {
	var about []string
	for _, line := range strings.Split(src, "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		about = append(about, strings.TrimSpace(strings.TrimPrefix(line, "#")))
	}
	var doc yaml.Node
	_ = yaml.Unmarshal([]byte(src), &doc)
	var params []string
	if len(doc.Content) > 0 {
		root := doc.Content[0]
		for i := 0; i+1 < len(root.Content); i += 2 {
			if root.Content[i].Value != "params" {
				continue
			}
			p := root.Content[i+1]
			for j := 0; j+1 < len(p.Content); j += 2 {
				key, val := p.Content[j], p.Content[j+1]
				line := key.Value
				var spec struct {
					Required bool   `yaml:"required"`
					Default  string `yaml:"default"`
				}
				_ = val.Decode(&spec)
				switch {
				case spec.Required:
					line += " (required)"
				case spec.Default != "":
					line += " (default " + spec.Default + ")"
				}
				if c := strings.TrimSpace(strings.TrimPrefix(val.LineComment, "#")); c != "" {
					line += ": " + c
				} else if c := strings.TrimSpace(strings.TrimPrefix(key.LineComment, "#")); c != "" {
					line += ": " + c
				}
				params = append(params, "- "+line)
			}
		}
	}
	out := fmt.Sprintf("## %s\n\n%s\n\n", name, strings.Join(about, "\n"))
	if len(params) > 0 {
		out += "Parameters:\n" + strings.Join(params, "\n") + "\n\n"
	}
	return out
}
