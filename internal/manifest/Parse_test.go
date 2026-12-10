package manifest

import (
	"strings"
	"testing"

	"github.com/mp-lb/fitout/internal/platform"
)

const v02Manifest = `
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

func TestParseReadsV02Manifests(t *testing.T) {
	m, err := Parse([]byte(v02Manifest))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	lady := m.Layer("ladybird").SpecFor(platform.Linux)
	if lady.Kind != "flatpak" || lady.Params["id"] != "org.ladybird.Ladybird" || lady.Params["ref"] == "" {
		t.Fatalf("ladybird: %+v", lady)
	}
	if m.Layer("obs-studio").SpecFor(platform.MacOS).Kind != "cask" {
		t.Fatal("obs cask")
	}
	if m.Layer("comfyui").SpecFor(platform.Linux) != nil {
		t.Fatal("comfyui should be manual")
	}
	rg := m.Layer("ripgrep")
	if rg == nil || rg.AppliesTo(platform.Linux) || rg.SpecFor(platform.MacOS).Kind != "brew" {
		t.Fatalf("legacy tool: %+v", rg)
	}
}

const v1Manifest = `
kinds:
  github-rpm: https://raw.githubusercontent.com/me/kinds/3f9c2e1/github-rpm/
  zsh-setup: ./kinds/zsh
layers:
  forum:
    name: Forum
    url: https://forumlabs.net/
    linux: { kind: github-rpm, repo: mp-lb/releases, asset: forum.rpm }
    cleanup: [~/.config/Forum]
  mise: { kind: mise, restart: true }
  node: { mise: node@lts, needs: [mise], default: yes, tags: [work] }
  download:
    kind: user
    msg: Download it
  zsh: { kind: zsh-setup, needs: [mise] }
  gh-login: { up: gh auth login, down: gh auth logout, check: gh auth status }
junk: [~/scratch]
restart: true
inputs:
  git-email: { ask: Email for git commits, default: me@example.com }
`

func TestParseReadsLayers(t *testing.T) {
	m, err := Parse([]byte(v1Manifest))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(m.Inputs) != 1 || m.Inputs[0].ID != "git-email" || m.Inputs[0].Default != "me@example.com" {
		t.Fatalf("inputs: %+v", m.Inputs)
	}
	if !m.Restart {
		t.Fatal("restart: true not read")
	}
	if !m.Layer("mise").Restart {
		t.Fatal("layer restart: true not read")
	}
	node := m.Layer("node")
	if node.Spec.Kind != "mise-tool" || node.Spec.Params["tool"] != "node@lts" || !node.Default {
		t.Fatalf("node: %+v", node.Spec)
	}
	if !node.HasTag("mise-tool") || !node.HasTag("work") || node.HasTag("apps") {
		t.Fatal("tags")
	}
	if f := m.Layer("forum").SpecFor(platform.Linux); f.Kind != "github-rpm" || f.Params["repo"] != "mp-lb/releases" {
		t.Fatalf("forum: %+v", f)
	}
	if m.Layer("download").Spec.Params["msg"] != "Download it" {
		t.Fatal("user params")
	}
	var ids []string
	for _, l := range m.Layers {
		ids = append(ids, l.ID)
	}
	if g := m.Layer("gh-login").Spec; g.Kind != "sh" || g.Params["down"] != "gh auth logout" {
		t.Fatalf("inline: %+v", g)
	}
	if strings.Join(ids, ",") != "forum,mise,node,download,zsh,gh-login" {
		t.Fatalf("order %v", ids)
	}
}

func TestParseReadsHardware(t *testing.T) {
	m, err := Parse([]byte("layers:\n  nvidia:\n    kind: package\n    names: akmod-nvidia\n    hardware: { vendor: 10de, class: \"03\" }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if h := m.Layer("nvidia").Hardware; h == nil || h.Vendor != "10de" || h.Class != "03" {
		t.Fatalf("hardware: %+v", h)
	}
}

func TestParseRejectsBadManifests(t *testing.T) {
	cases := map[string]struct{ yaml, want string }{
		"unknown top field":  {"colours: red\n", "unknown field"},
		"unknown layer key":  {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    colour: red\n", "colour"},
		"missing url":        {"apps:\n  a:\n    name: A\n", "url is required"},
		"no kind for macos":  {"layers:\n  a:\n    linux: { flatpak: a.b }\n", "no kind for macos"},
		"two shorthands":     {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    macos: { cask: a, brew: a }\n", "exactly one"},
		"bad platform":       {"apps:\n  a:\n    name: A\n    url: https://a.dev\n    platforms: [windows]\n", "unknown platform"},
		"bad id":             {"apps:\n  Bad_ID:\n    name: A\n    url: https://a.dev\n", "lowercase"},
		"unknown need":       {"layers:\n  a: { kind: mise, needs: [b] }\n", "not in the manifest"},
		"duplicate id":       {"layers:\n  a: { kind: mise }\napps:\n  a: { kind: mise }\n", "used twice"},
		"old sections":       {"scripts:\n  a: { kind: mise }\n", "unknown field"},
		"branch kind url":    {"kinds:\n  k: https://raw.githubusercontent.com/me/k/main/k/\n", "pinned"},
		"claude junk":        {"junk: [~/.claude/projects]\n", "Claude"},
		"home junk":          {"junk: [\"~\"]\n", "refusing"},
		"nothing to install": {"layers:\n  a: { needs: [] }\n", "set a kind"},
		"hardware no vendor": {"layers:\n  a: { kind: mise, hardware: { class: \"03\" } }\n", "needs vendor"},
		"hardware bad class": {"layers:\n  a: { kind: mise, hardware: { vendor: 10de, class: \"3\" } }\n", "hardware class"},
		"hardware unknown":   {"layers:\n  a: { kind: mise, hardware: { vendor: 10de, model: x } }\n", "model"},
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
