package apply

import (
	"errors"
	"fmt"
	"os/exec"

	"github.com/mp-lb/fitout/internal/brew"
	"github.com/mp-lb/fitout/internal/brewfile"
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
	ids, err := ChooseApps(m, opts)
	if err != nil {
		return err
	}
	plan := BuildPlan(m, currentOS, ids, len(opts.Only) == 0)

	if currentOS == platform.Linux {
		if _, err := exec.LookPath("flatpak"); err != nil {
			var moved []PlannedApp
			if plan, moved = plan.WithoutFlatpaks(); len(moved) > 0 {
				fmt.Fprintln(opts.Out, "Flatpak is not installed; install it with your system package manager to automate these apps.")
			}
		}
	}

	var bundleErr error
	if len(plan.Tools) > 0 || len(plan.Automated) > 0 {
		bundleErr = runBundle(plan, opts)
	}

	var miseErr error
	if len(opts.Only) == 0 {
		found, err := mise.InstallGlobal()
		if !found {
			fmt.Fprintln(opts.Out, "mise is not installed; skipping runtimes.")
		}
		miseErr = err
	}

	printManual(plan.Manual, "Install these by hand:", opts)
	if bundleErr != nil {
		printManual(plan.Automated, "Automatic install did not finish. If any of these are missing, install them by hand:", opts)
	}
	return errors.Join(bundleErr, miseErr)
}

func runBundle(plan Plan, opts Options) error {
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
	return brew.Bundle(brewPath, brewfile.Render(plan.Tools, plan.Methods()))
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
