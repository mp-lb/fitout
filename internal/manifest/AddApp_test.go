package manifest

import (
	"strings"
	"testing"
)

func TestAddAppKeepsCommentsAndValidates(t *testing.T) {
	input := "# My workstation\napps:\n  # Streaming\n  obs-studio:\n    name: OBS Studio\n    url: https://obsproject.com/download\n"
	out, err := AddApp([]byte(input), "blender", App{
		Name:  "Blender",
		URL:   "https://www.blender.org/download/",
		Linux: &Method{Flatpak: "org.blender.Blender"},
	})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	text := string(out)
	for _, want := range []string{"# My workstation", "# Streaming", "blender:", "flatpak: org.blender.Blender"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
}

func TestAddAppToEmptyFile(t *testing.T) {
	out, err := AddApp(nil, "a", App{Name: "A", URL: "https://a.dev"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := Parse(out); err != nil {
		t.Fatalf("result invalid: %v\n%s", err, out)
	}
}

func TestAddAppRejectsDuplicatesAndInvalidApps(t *testing.T) {
	input := []byte("apps:\n  a:\n    name: A\n    url: https://a.dev\n")
	if _, err := AddApp(input, "a", App{Name: "A", URL: "https://a.dev"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if _, err := AddApp(input, "b", App{Name: "B"}); err == nil {
		t.Fatal("expected validation error for missing url")
	}
}
