package apply

import (
	"errors"
	"fmt"

	"github.com/mp-lb/fitout/internal/brew"
	"github.com/mp-lb/fitout/internal/brewfile"
	"github.com/mp-lb/fitout/internal/flatpak"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/mise"
	"github.com/mp-lb/fitout/internal/platform"
)

// Run makes the machine match the manifest and this machine's choices.
func Run(opts Options) error {
	m, err := manifest.Load(opts.ManifestPath)
	if err != nil {
		return err
	}
	currentOS, err := platform.Current()
	if err != nil {
		return err
	}
	ids, err := ChooseApps(m, currentOS, opts)
	if err != nil {
		return err
	}
	plan := BuildPlan(m, currentOS, ids, len(opts.Only) == 0)

	fp, hasFlatpak := flatpak.Locate(opts.Out)
	if !hasFlatpak && len(plan.FlatpakApps()) > 0 {
		plan, _ = plan.WithoutFlatpaks()
		fmt.Fprintln(opts.Out, "Flatpak is not installed; install it with your system package manager to automate Linux apps.")
	}

	var failed []PlannedApp
	var errs []error

	brewApps := plan.BrewApps()
	if len(plan.Tools) > 0 || len(brewApps) > 0 {
		if err := runBundle(plan.Tools, brewApps, opts); err != nil {
			errs = append(errs, err)
			failed = append(failed, brewApps...)
		}
	}
	for _, app := range plan.FlatpakApps() {
		if err := fp.Install(*app.Method); err != nil {
			errs = append(errs, fmt.Errorf("install %s: %w", app.App.Name, err))
			failed = append(failed, app)
		}
	}

	if len(opts.Only) == 0 {
		found, err := mise.InstallGlobal()
		if !found {
			fmt.Fprintln(opts.Out, "mise is not installed; skipping runtimes.")
		}
		errs = append(errs, err)
	}

	printManual(plan.Manual, "Install these by hand:", opts)
	printManual(failed, "These may not have installed. If any are missing, install them by hand:", opts)
	return errors.Join(errs...)
}

func runBundle(tools []string, apps []PlannedApp, opts Options) error {
	brewPath, ok := brew.Locate()
	if !ok {
		if !opts.Interactive {
			return fmt.Errorf("homebrew is not installed; install it with:\n  %s", brew.InstallCommand())
		}
		fmt.Fprintln(opts.Out, "Homebrew is not installed. Running its official installer.")
		var err error
		if brewPath, err = brew.Install(); err != nil {
			return err
		}
	}
	return brew.Bundle(brewPath, brewfile.Render(tools, MethodsOf(apps)))
}

func printManual(apps []PlannedApp, heading string, opts Options) {
	if len(apps) == 0 {
		return
	}
	fmt.Fprintln(opts.Out, "\n"+heading)
	for _, a := range apps {
		fmt.Fprintf(opts.Out, "  %s: %s\n", a.App.Name, a.App.URL)
	}
}
