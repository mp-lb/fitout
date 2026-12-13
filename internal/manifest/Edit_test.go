package manifest

import (
	"strings"
	"testing"
)

type testEntry struct {
	Name  string            `yaml:"name"`
	URL   string            `yaml:"url"`
	Linux map[string]string `yaml:"linux"`
}

const spacedManifest = `# Our setup.

# Custom kinds.
kinds:
  docker: ./kinds/docker       # Docker from Fedora's repos
  zsh: ./kinds/zsh             # zsh and Oh My Zsh

inputs:
  git-name:    { ask: Name for git commits }

layers:
  # Comes first.
  signal:
    name: Signal
    url: https://signal.org
    linux: { kind: flatpak, id: org.signal.Signal }

  # Offline Wikipedia.
  kiwix:
    name: Kiwix
    url: https://kiwix.org
    linux: { kind: flatpak, id: org.kiwix.desktop }

  pinta:
    name: Pinta
    url: https://pinta.dev # the site
    # Flatpak only.
    linux: { kind: flatpak, id: com.github.PintaProject.Pinta }

# Trailing notes.
junk:
  - ~/scratch
`

func TestRemoveLayerOnlyDeletesItsLines(t *testing.T) {
	cases := map[string]string{
		"middle": strings.Replace(spacedManifest, `  # Offline Wikipedia.
  kiwix:
    name: Kiwix
    url: https://kiwix.org
    linux: { kind: flatpak, id: org.kiwix.desktop }

`, "", 1),
		"first": strings.Replace(spacedManifest, `  # Comes first.
  signal:
    name: Signal
    url: https://signal.org
    linux: { kind: flatpak, id: org.signal.Signal }

`, "", 1),
		"last": strings.Replace(spacedManifest, `

  pinta:
    name: Pinta
    url: https://pinta.dev # the site
    # Flatpak only.
    linux: { kind: flatpak, id: com.github.PintaProject.Pinta }
`, "\n", 1),
	}
	ids := map[string]string{"middle": "kiwix", "first": "signal", "last": "pinta"}
	for name, want := range cases {
		out, err := RemoveLayer([]byte(spacedManifest), ids[name])
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != want {
			t.Errorf("%s: got:\n%s\nwant:\n%s", name, out, want)
		}
	}
	if _, err := RemoveLayer([]byte(spacedManifest), "nope"); err == nil {
		t.Fatal("missing id accepted")
	}
}

func TestRemoveLastLayerAtEndOfFile(t *testing.T) {
	src := "layers:\n  a:\n    url: https://a\n\n  b:\n    url: https://b\n"
	out, err := RemoveLayer([]byte(src), "b")
	if err != nil {
		t.Fatal(err)
	}
	if want := "layers:\n  a:\n    url: https://a\n"; string(out) != want {
		t.Fatalf("got:\n%q\nwant:\n%q", out, want)
	}
}

func TestAddLayerOnlyInsertsItsLines(t *testing.T) {
	out, err := AddLayer([]byte(spacedManifest), "obs", testEntry{"OBS", "https://obsproject.com", map[string]string{"flatpak": "com.obsproject.Studio"}})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(spacedManifest, "com.github.PintaProject.Pinta }\n", `com.github.PintaProject.Pinta }

  obs:
    name: OBS
    url: https://obsproject.com
    linux:
      flatpak: com.obsproject.Studio
`, 1)
	if string(out) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
	if _, err := AddLayer(out, "obs", testEntry{}); err == nil {
		t.Fatal("duplicate accepted")
	}
}

func TestAddLayerToCompactAndMissingSections(t *testing.T) {
	cases := []struct{ src, want string }{
		{"# apps\napps:\n  signal: # chat\n    url: https://signal.org\n", "# apps\napps:\n  signal: # chat\n    url: https://signal.org\n  obs:\n    url: https://obs\n"},
		{"layers:\n", "layers:\n  obs:\n    url: https://obs\n"},
		{"kinds:\n  x: ./x", "kinds:\n  x: ./x\n\nlayers:\n  obs:\n    url: https://obs\n"},
		{"", "layers:\n  obs:\n    url: https://obs\n"},
	}
	for _, c := range cases {
		out, err := AddLayer([]byte(c.src), "obs", map[string]string{"url": "https://obs"})
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != c.want {
			t.Errorf("from %q got:\n%q\nwant:\n%q", c.src, out, c.want)
		}
	}
}
