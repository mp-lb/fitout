package manifest

import (
	"strings"
	"testing"

	"github.com/mp-lb/fitout/internal/platform"
)

const validManifest = `
apps:
  obs-studio:
    name: OBS Studio
    url: https://obsproject.com/download
    macos: { cask: obs }
    linux: { flatpak: com.obsproject.Studio }
  ladybird:
    name: Ladybird
    url: https://ladybird.org
    linux:
      flatpak: org.ladybird.Ladybird
      ref: https://flatpak.ladybird.org/ladybird.flatpakref
  comfyui:
    name: ComfyUI
    url: https://www.comfy.org/download
tools:
  - ripgrep
`

func TestParseAcceptsValidManifest(t *testing.T) {
	m, err := Parse([]byte(validManifest))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := SortedAppIDs(m); strings.Join(got, ",") != "comfyui,ladybird,obs-studio" {
		t.Fatalf("unexpected ids %v", got)
	}
	if m.Apps["ladybird"].Linux.Ref == "" {
		t.Fatalf("ref not parsed")
	}
}

func TestParseRejectsBadManifests(t *testing.T) {
	cases := map[string]struct{ yaml, want string }{
		"unknown field":      {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    colour: red\n", "colour"},
		"missing url":        {"apps:\n  a:\n    name: A\n", "url is required"},
		"two methods":        {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    macos: { cask: a, brew: a }\n", "exactly one"},
		"cask on linux":      {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    linux: { cask: a }\n", "cask is macOS only"},
		"flatpak on mac":     {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    macos: { flatpak: a.b }\n", "flatpak is Linux only"},
		"ref not flatpakref": {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    linux: { flatpak: a.b, ref: https://r.dev/repo/ }\n", "ending in .flatpakref"},
		"ref without id":     {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    linux: { ref: https://r.dev/a.flatpakref }\n", "ref needs flatpak"},
		"quote in name":      {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    macos: { cask: 'a\"b' }\n", "invalid package name"},
		"bad platform":       {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    platforms: [windows]\n", "unknown platform"},
		"bad id":             {"apps:\n  Bad_ID:\n    name: A\n    url: https://a.dev\n", "lowercase"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(tc.yaml))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestAppIDsForFiltersByPlatform(t *testing.T) {
	m, err := Parse([]byte("apps:\n  orbstack:\n    name: OrbStack\n    url: https://orbstack.dev\n    platforms: [macos]\n    macos: { cask: orbstack }\n  obs:\n    name: OBS\n    url: https://obs.dev\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := AppIDsFor(m, platform.Linux); len(got) != 1 || got[0] != "obs" {
		t.Fatalf("linux: %v", got)
	}
	if got := AppIDsFor(m, platform.MacOS); len(got) != 2 {
		t.Fatalf("macos: %v", got)
	}
}
