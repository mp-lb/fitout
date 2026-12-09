package apply

import (
	"fmt"
	"github.com/mp-lb/fitout/internal/paths"
	"io"
	"text/tabwriter"
)

// Show prints the plan: manual work first, then every step in order.
func Show(p *Plan, out io.Writer) {
	for _, n := range p.Notes {
		fmt.Fprintln(out, n)
	}
	if len(p.Manual) > 0 {
		fmt.Fprintln(out, "\nInstall these by hand (no automated method on this OS):")
		for _, l := range p.Manual {
			fmt.Fprintf(out, "  %s: %s\n", l.Label(), l.URL)
		}
	}
	if len(p.Steps) == 0 && len(p.Junk) == 0 {
		return
	}
	fmt.Fprintf(out, "\nPlan (%s):\n", p.Verb)
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	for _, s := range p.Steps {
		fmt.Fprintf(w, "  %s\t%s\t%s\t%s\n", s.Action, s.ID, s.Kind.Name(), s.Note)
		// Cleanup paths are deleted when the layer goes down, not before.
		if p.Verb == "uninstall" {
			for _, c := range s.Cleanup {
				fmt.Fprintf(w, "  \t\tdelete\t%s\n", c)
			}
			for _, c := range s.Safe {
				fmt.Fprintf(w, "  \t\tdelete\t%s (made since up)\n", paths.Tilde(c))
			}
		}
		for _, d := range s.AppData {
			fmt.Fprintf(w, "  \t\tdelete\t%s (app data)\n", d)
		}
	}
	for _, j := range p.Junk {
		fmt.Fprintf(w, "  junk\t\tdelete\t%s\n", j)
	}
	w.Flush()
	if p.Root() {
		fmt.Fprintln(out, "Some steps need the admin password; Fitout asks for it once, before starting.")
	}
}
