package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mp-lb/fitout/internal/apply"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/mp-lb/fitout/internal/selection"
	"github.com/spf13/cobra"
)

func newAddCommand(manifestPath *string) *cobra.Command {
	var app manifest.App
	var cask, macBrew, flatpak, remote, remoteURL string
	var noApply bool
	cmd := &cobra.Command{
		Use:   "add <id>",
		Short: "Add an app to the manifest and install it",
		Example: "  fitout add obs-studio --name \"OBS Studio\" --url https://obsproject.com/download \\\n" +
			"    --cask obs --flatpak com.obsproject.Studio",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			if cask != "" || macBrew != "" {
				app.MacOS = &manifest.Method{Cask: cask, Brew: macBrew}
			}
			if flatpak != "" || remote != "" || remoteURL != "" {
				app.Linux = &manifest.Method{Flatpak: flatpak, Remote: remote, RemoteURL: remoteURL}
			}
			if err := addToManifest(*manifestPath, id, app); err != nil {
				return err
			}
			if err := markChosen(id); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added %s to %s\n", id, *manifestPath)
			if noApply {
				return nil
			}
			return apply.Run(apply.Options{
				ManifestPath:  *manifestPath,
				SelectionPath: paths.Selection(),
				Only:          []string{id},
				Interactive:   isInteractive(),
				Out:           cmd.OutOrStdout(),
			})
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&app.Name, "name", "", "display name (required)")
	flags.StringVar(&app.URL, "url", "", "download page for manual installs (required)")
	flags.StringVar(&cask, "cask", "", "macOS: Homebrew cask")
	flags.StringVar(&macBrew, "brew", "", "macOS: Homebrew formula")
	flags.StringVar(&flatpak, "flatpak", "", "Linux: Flatpak app id")
	flags.StringVar(&remote, "remote", "", "Linux: Flatpak remote name, when not Flathub")
	flags.StringVar(&remoteURL, "remote-url", "", "Linux: Flatpak remote URL, when not Flathub")
	flags.BoolVar(&noApply, "no-apply", false, "only edit the manifest")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}

func addToManifest(path, id string, app manifest.App) error {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated, err := manifest.AddApp(data, id, app)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, updated, 0o644)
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
