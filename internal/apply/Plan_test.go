package apply

import (
	"testing"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/platform"
)

func testManifest() *manifest.Manifest {
	return &manifest.Manifest{
		Tools: []string{"ripgrep"},
		Apps: map[string]manifest.App{
			"obs":   {Name: "OBS", URL: "https://obs.dev", MacOS: &manifest.Method{Cask: "obs"}, Linux: &manifest.Method{Flatpak: "com.obs"}},
			"comfy": {Name: "Comfy", URL: "https://comfy.dev"},
		},
	}
}

func TestBuildPlanSplitsAutomatedAndManual(t *testing.T) {
	plan := BuildPlan(testManifest(), platform.Linux, []string{"obs", "comfy"}, true)
	if len(plan.Automated) != 1 || plan.Automated[0].ID != "obs" {
		t.Fatalf("automated: %+v", plan.Automated)
	}
	if len(plan.Manual) != 1 || plan.Manual[0].ID != "comfy" {
		t.Fatalf("manual: %+v", plan.Manual)
	}
	if len(plan.Tools) != 1 {
		t.Fatalf("tools: %v", plan.Tools)
	}
	if got := BuildPlan(testManifest(), platform.Linux, []string{"obs"}, false); len(got.Tools) != 0 {
		t.Fatalf("tools should be skipped: %v", got.Tools)
	}
}

func TestBrewAndFlatpakAppsSplit(t *testing.T) {
	mac := BuildPlan(testManifest(), platform.MacOS, []string{"obs"}, false)
	if len(mac.BrewApps()) != 1 || len(mac.FlatpakApps()) != 0 {
		t.Fatalf("mac: %+v", mac)
	}
	linux := BuildPlan(testManifest(), platform.Linux, []string{"obs"}, false)
	if len(linux.BrewApps()) != 0 || len(linux.FlatpakApps()) != 1 {
		t.Fatalf("linux: %+v", linux)
	}
}

func TestWithoutFlatpaksMovesThemToManual(t *testing.T) {
	plan := BuildPlan(testManifest(), platform.Linux, []string{"obs"}, false)
	plan, moved := plan.WithoutFlatpaks()
	if len(moved) != 1 || len(plan.Automated) != 0 || len(plan.Manual) != 1 {
		t.Fatalf("plan=%+v moved=%+v", plan, moved)
	}
}
