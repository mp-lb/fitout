package apply

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mp-lb/fitout/internal/appdata"
	"github.com/mp-lb/fitout/internal/journal"
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/progress"
	"github.com/mp-lb/fitout/internal/state"
)

// Confirm shows the plan and asks once. It reports whether to execute.
func Confirm(p *Plan, opts Options, runID string) (bool, error) {
	Show(p, opts.Out)
	if p.Root() {
		how := "Fitout asks for it once, before starting"
		if opts.SudoPasswordFile != "" {
			how = "Fitout uses the one from --sudo-password-file"
		}
		fmt.Fprintf(opts.Out, "Some steps need the admin password; %s.\n", how)
	}
	active := p.Active()
	if len(active) == 0 && len(p.Junk) == 0 {
		fmt.Fprintln(opts.Out, "\nNothing to do.")
		return false, nil
	}
	if opts.DryRun {
		logPlan(p, opts, runID, "planned")
		fmt.Fprintln(opts.Out, "\nDry run: nothing changed.")
		return false, nil
	}
	if !opts.Yes {
		if !opts.Interactive {
			return false, errors.New("fitout asks before changing anything: run it in a terminal, or pass --yes (or --dry-run to see the plan)")
		}
		if !ask(opts, fmt.Sprintf("\nRun this plan (%d step(s))? [y/N] ", len(active)+len(p.Junk)), false) {
			logPlan(p, opts, runID, "cancelled")
			fmt.Fprintln(opts.Out, "Cancelled. Nothing changed.")
			return false, nil
		}
	}
	return true, nil
}

// Execute runs the plan with no further questions (manual steps aside). A
// failed layer stops what depends on it, not unrelated layers.
func Execute(p *Plan, opts Options, runID string) error {
	if p.Root() {
		stop, err := unlockSudo(opts)
		if err != nil {
			return err
		}
		defer stop()
	}
	// Downloads made with fitout fetch: kept where FITOUT_CACHE says, else in
	// a folder for this run only.
	if os.Getenv("FITOUT_CACHE") == "" {
		dir, err := os.MkdirTemp("", "fitout-cache-")
		if err != nil {
			return err
		}
		os.Setenv("FITOUT_CACHE", dir)
		defer func() { os.Unsetenv("FITOUT_CACHE"); os.RemoveAll(dir) }()
	}
	finish := finishPath(opts, runID)
	blocked := map[string]string{}
	var failed []string
	defer func() { showFinish(finish, opts, p.Restart, len(failed) == 0) }()
	rep := reporter(opts)
	logs := filepath.Join(opts.Store.Root, "last-run")
	_ = os.RemoveAll(logs)
	active := p.Active()
	for i, s := range active {
		if why, ok := blocked[s.ID]; ok {
			rep.Note(fmt.Sprintf("%s: not run, %s", s.ID, why))
			continue
		}
		if p.Verb == "install" {
			if why := blockedBy(s, blocked, failed); why != "" {
				blocked[s.ID] = why
				rep.Note(fmt.Sprintf("%s: not run, %s", s.ID, why))
				continue
			}
		}
		stepOpts := opts
		stepOpts.Out = rep.Start(progress.Step{
			ID: s.ID, Action: string(s.Action), N: i + 1, Total: len(active),
			Interactive: s.Kind.Name() == "user",
			LogPath:     filepath.Join(logs, s.ID+".log"),
		})
		started := time.Now()
		var err error
		if s.Action == ActReplace {
			if err = down(s.Old, stepOpts, runID); err == nil {
				err = up(s, stepOpts, runID)
			}
		} else if p.Verb == "install" {
			err = up(s, stepOpts, runID)
		} else {
			err = down(s, stepOpts, runID)
		}
		if err == nil && p.Verb == "install" && (s.Finish != "" || s.Restart) {
			_ = AddFinish(finish, s.Restart, s.Finish)
		}
		rep.Done(err, time.Since(started))
		if err != nil {
			failed = append(failed, s.ID)
			if p.Verb == "uninstall" {
				blockNeeds(s, p, blocked)
			}
		}
	}
	if len(p.Junk) > 0 && len(failed) == 0 {
		r := runner(opts, runID, "junk", "delete")
		for _, j := range p.Junk {
			err := removeAll(j)
			r.Log("rm -rf "+journal.Quote([]string{j}), err)
		}
	}
	if p.Verb == "uninstall" && len(failed) == 0 {
		cleanupFitout(opts, runID)
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d layer(s) failed: %s. Rerun to finish; each layer picks up where it stopped", len(failed), strings.Join(failed, ", "))
	}
	fmt.Fprintln(opts.Out, "\nDone.")
	return nil
}

func up(s *Step, opts Options, runID string) error {
	rec, ok, err := opts.Store.Load(s.ID)
	if err != nil {
		return err
	}
	if !ok {
		rec = &state.Record{ID: s.ID, Since: time.Now()}
	}
	// Record before changing anything, so a half-finished up can go down.
	rec.Name, rec.Section, rec.Tags = s.Label, s.Section, s.Tags
	rec.Kind, rec.Custom, rec.Params = s.Kind.Name(), s.Custom, s.Params
	rec.Needs, rec.Cleanup, rec.Owns, rec.Status = s.Needs, s.Cleanup, s.Owns, state.Partial
	if err := opts.Store.Save(rec); err != nil {
		return err
	}
	snapshot := filepath.Join(opts.Store.MetaDir(s.ID), "app-data-before.txt")
	if !exists(snapshot) {
		if err := appdata.Snapshot(snapshot); err != nil {
			return err
		}
	}
	if err := recordOwned(s, opts); err != nil {
		return err
	}
	loadLoginEnv()
	for _, cmd := range s.Kind.Requires() {
		if _, err := exec.LookPath(cmd); err != nil {
			return fmt.Errorf("%s (%s): no %s", s.ID, s.Kind.Name(), cmd)
		}
	}
	mode := kinds.Install
	switch s.Action {
	case ActUpdate:
		mode = kinds.Update
	case ActReinstall:
		mode = kinds.Reinstall
	}
	r := runner(opts, runID, s.ID, string(s.Action))
	err = s.Kind.Up(context(s, opts, r, mode))
	r.Log("layer "+string(s.Action), err)
	if err != nil {
		return err
	}
	rec.Status = state.Up
	return opts.Store.Save(rec)
}

func down(s *Step, opts Options, runID string) error {
	r := runner(opts, runID, s.ID, "down")
	err := s.Kind.Down(context(s, opts, r, ""))
	if err == nil {
		err = removeSafe(s, opts, r)
	}
	if err == nil {
		for _, p := range append(append([]string{}, s.Cleanup...), s.AppData...) {
			e := removeAll(p)
			r.Log("rm -rf "+journal.Quote([]string{p}), e)
			if e != nil && err == nil {
				err = e
			}
		}
	}
	r.Log("layer down", err)
	if err != nil {
		return err
	}
	return opts.Store.Remove(s.ID)
}

func context(s *Step, opts Options, r *journal.Runner, mode kinds.Mode) *kinds.Context {
	runID := r.Run
	shared := opts.Store.SharedDir(s.Kind.Name())
	_ = os.MkdirAll(shared, 0o755)
	return &kinds.Context{
		Layer: s.ID, Name: s.Label, Params: s.Params,
		State: opts.Store.LayerDir(s.ID), Meta: opts.Store.MetaDir(s.ID), Shared: shared,
		ManifestDir: manifestDir(opts), Finish: finishPath(opts, runID),
		Mode: mode, Run: r, Out: opts.Out, Interactive: opts.Interactive && !opts.Yes,
	}
}

func runner(opts Options, runID, layer, action string) *journal.Runner {
	return &journal.Runner{LogPath: opts.LogPath, Run: runID, Layer: layer, Action: action, Out: opts.Out}
}

// blockedBy reports why an install step can't run: something it needs failed
// or was blocked.
func blockedBy(s *Step, blocked map[string]string, failed []string) string {
	for _, n := range s.Needs {
		for _, f := range failed {
			if f == n {
				return "it needs " + n + ", which failed"
			}
		}
		if _, ok := blocked[n]; ok {
			return "it needs " + n + ", which did not run"
		}
	}
	return ""
}

// blockNeeds keeps up whatever a layer that failed to go down still needs.
func blockNeeds(s *Step, p *Plan, blocked map[string]string) {
	queue := append([]string{}, s.Needs...)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if _, ok := blocked[id]; ok {
			continue
		}
		blocked[id] = s.ID + " still needs it"
		for _, st := range p.Steps {
			if st.ID == id {
				queue = append(queue, st.Needs...)
			}
		}
	}
}

// cleanupFitout removes Fitout's own install data once no layer is up: the
// kind cache and shared records. The log and choices stay.
func cleanupFitout(opts Options, runID string) {
	records, err := opts.Store.List()
	if err != nil || len(records) > 0 {
		return
	}
	r := runner(opts, runID, "fitout", "down")
	for _, dir := range []string{opts.Store.CacheDir(), filepath.Join(opts.Store.Root, "shared")} {
		if exists(dir) {
			r.Log("rm -rf "+journal.Quote([]string{dir}), os.RemoveAll(dir))
		}
	}
}

func logPlan(p *Plan, opts Options, runID, result string) {
	for _, s := range p.Active() {
		_ = journal.Append(opts.LogPath, journal.Entry{Run: runID, Layer: s.ID, Action: string(s.Action), Step: "layer " + string(s.Action), Result: result})
	}
}

// reporter picks how steps are shown: the live view in a terminal, every
// line otherwise (pipes, CI) or with --verbose.
func reporter(opts Options) progress.Reporter {
	if opts.Interactive && !opts.Verbose && opts.Width > 0 && os.Getenv("TERM") != "dumb" {
		return &progress.Live{Out: opts.Out, Width: opts.Width}
	}
	return &progress.Plain{Out: opts.Out}
}
