package apply

import (
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/platform"
)

// PlannedApp is a chosen app with its method on this OS (nil means manual).
type PlannedApp struct {
	ID     string
	App    manifest.App
	Method *manifest.Method
}

// Plan is what one apply run will do.
type Plan struct {
	Tools     []string
	Automated []PlannedApp
	Manual    []PlannedApp
}

// BuildPlan splits the chosen apps into automated and manual for os.
func BuildPlan(m *manifest.Manifest, os platform.OS, ids []string, includeTools bool) Plan {
	var plan Plan
	if includeTools {
		plan.Tools = m.Tools
	}
	for _, id := range ids {
		app := m.Apps[id]
		planned := PlannedApp{ID: id, App: app, Method: app.MethodFor(os)}
		if planned.Method == nil {
			plan.Manual = append(plan.Manual, planned)
		} else {
			plan.Automated = append(plan.Automated, planned)
		}
	}
	return plan
}

// BrewApps returns automated apps installed by Homebrew (casks, formulae).
func (p Plan) BrewApps() []PlannedApp {
	var apps []PlannedApp
	for _, a := range p.Automated {
		if a.Method.Flatpak == "" {
			apps = append(apps, a)
		}
	}
	return apps
}

// FlatpakApps returns automated apps installed by Flatpak.
func (p Plan) FlatpakApps() []PlannedApp {
	var apps []PlannedApp
	for _, a := range p.Automated {
		if a.Method.Flatpak != "" {
			apps = append(apps, a)
		}
	}
	return apps
}

// MethodsOf returns the install methods of apps.
func MethodsOf(apps []PlannedApp) []manifest.Method {
	methods := make([]manifest.Method, 0, len(apps))
	for _, a := range apps {
		methods = append(methods, *a.Method)
	}
	return methods
}

// WithoutFlatpaks moves Flatpak apps to manual, for machines without flatpak.
func (p Plan) WithoutFlatpaks() (Plan, []PlannedApp) {
	var moved []PlannedApp
	kept := p.Automated[:0:0]
	for _, a := range p.Automated {
		if a.Method.Flatpak != "" {
			moved = append(moved, a)
		} else {
			kept = append(kept, a)
		}
	}
	p.Automated = kept
	p.Manual = append(p.Manual, moved...)
	return p, moved
}
