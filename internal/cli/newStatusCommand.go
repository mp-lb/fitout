package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/mp-lb/fitout/internal/hardware"
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/mp-lb/fitout/internal/platform"
	"github.com/mp-lb/fitout/internal/selection"
	"github.com/mp-lb/fitout/internal/state"
	"github.com/spf13/cobra"
)

func newStatusCommand(manifestPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show every layer: chosen, up or down",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			m, err := manifest.Load(*manifestPath)
			if err != nil {
				return err
			}
			os, err := platform.Current()
			if err != nil {
				return err
			}
			store := state.Store{Root: paths.StateDir()}
			saved, _, err := selection.Load(paths.Selection())
			if err != nil {
				return err
			}
			reg := kinds.NewRegistry(m, store.CacheDir())
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Manifest: %s\n\n", *manifestPath)
			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "LAYER\tKIND\tCHOICE\tSTATE")
			listed := map[string]bool{}
			neededBy := map[string]string{}
			for _, l := range m.LayersFor(os) {
				for _, n := range l.Needs {
					if neededBy[n] == "" {
						neededBy[n] = l.ID
					}
				}
			}
			for _, l := range m.LayersFor(os) {
				listed[l.ID] = true
				kindName, stateText := "by hand", "-"
				chosen := choice(l.ID, saved)
				if l.Hardware != nil && !hardware.Present(*l.Hardware) {
					chosen = "no such hardware"
				}
				if spec := l.SpecFor(os); spec != nil {
					kindName = spec.Kind
					stateText = layerState(l.ID, spec, store, reg)
					// Never asked about: what needs it brings it in.
					if spec.Kind == "user" && neededBy[l.ID] != "" {
						chosen = "for " + neededBy[l.ID]
					}
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", l.ID, kindName, chosen, stateText)
			}
			records, err := store.List()
			if err != nil {
				return err
			}
			for _, r := range records {
				if !listed[r.ID] {
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.ID, r.Kind, "not in manifest", r.Status)
				}
			}
			return w.Flush()
		},
	}
}

func layerState(id string, spec *manifest.Spec, store state.Store, reg *kinds.Registry) string {
	if rec, ok, _ := store.Load(id); ok {
		return rec.Status
	}
	kind, params, err := reg.ForSpec(spec)
	if err != nil {
		return "error: " + err.Error()
	}
	st, err := kind.Status(&kinds.Context{Layer: id, Params: params, State: store.LayerDir(id), Meta: store.MetaDir(id)})
	if err == nil && st.Present && kind.Name() == "sh" {
		return "done outside Fitout"
	}
	if err == nil && st.Present && kind.Name() != "user" {
		return "installed outside Fitout"
	}
	return "down"
}

func choice(id string, s *selection.Selection) string {
	for _, c := range s.Chosen {
		if c == id {
			return "chosen"
		}
	}
	for _, d := range s.Declined {
		if d == id {
			return "declined"
		}
	}
	return "not asked yet"
}
