package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/mp-lb/fitout/internal/selection"
	"github.com/spf13/cobra"
)

// appEntry is how add writes an app into the manifest.
type appEntry struct {
	Name  string            `yaml:"name"`
	URL   string            `yaml:"url"`
	MacOS map[string]string `yaml:"macos,omitempty"`
	Linux map[string]string `yaml:"linux,omitempty"`
}

func newAddCommand(manifestPath *string) *cobra.Command {
	var f runFlags
	var e appEntry
	var cask, brew, flatpak, ref string
	var noApply bool
	cmd := &cobra.Command{
		Use:   "add <id>",
		Short: "Add an app to the manifest and bring it up",
		Example: "  fitout add obs-studio --name \"OBS Studio\" --url https://obsproject.com/download \\\n" +
			"    --cask obs --flatpak com.obsproject.Studio",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			if cask != "" {
				e.MacOS = map[string]string{"cask": cask}
			} else if brew != "" {
				e.MacOS = map[string]string{"brew": brew}
			}
			if flatpak != "" {
				e.Linux = map[string]string{"flatpak": flatpak}
				if ref != "" {
					e.Linux["ref"] = ref
				}
			}
			data, err := os.ReadFile(*manifestPath)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			updated, err := manifest.AddLayer(data, id, e)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(*manifestPath), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(*manifestPath, updated, 0o644); err != nil {
				return err
			}
			if err := markChosen(id); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added %s to %s\n", id, *manifestPath)
			if noApply {
				return nil
			}
			opts := f.options(*manifestPath, cmd.OutOrStdout())
			opts.Only = []string{id}
			return runInstall(opts)
		},
	}
	f.add(cmd)
	flags := cmd.Flags()
	flags.StringVar(&e.Name, "name", "", "display name (required)")
	flags.StringVar(&e.URL, "url", "", "download page for manual installs (required)")
	flags.StringVar(&cask, "cask", "", "macOS: Homebrew cask")
	flags.StringVar(&brew, "brew", "", "macOS: Homebrew formula")
	flags.StringVar(&flatpak, "flatpak", "", "Linux: Flatpak app id")
	flags.StringVar(&ref, "ref", "", "Linux: .flatpakref URL, for apps not on Flathub")
	flags.BoolVar(&noApply, "no-apply", false, "only edit the manifest")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}

func markChosen(id string) error {
	path := paths.Selection()
	saved, _, err := selection.Load(path)
	if err != nil {
		return err
	}
	saved.Record([]string{id}, []string{id})
	return saved.Save(path)
}
