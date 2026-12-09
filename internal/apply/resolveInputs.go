package apply

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mp-lb/fitout/internal/manifest"
)

// resolveInputs puts the manifest's inputs into the parameters of the layers
// this run brings up, asking for any this computer hasn't answered yet and
// saving the answers. Layers that are skipped don't need them.
func resolveInputs(p *Plan, inputs []manifest.Input, opts Options) error {
	if len(inputs) == 0 {
		return nil
	}
	answers, err := loadInputs(opts.InputsPath)
	if err != nil {
		return err
	}
	var missing []manifest.Input
	seen := map[string]bool{}
	for _, s := range p.Steps {
		if s.Action == ActSkip || s.Action == ActDown {
			continue
		}
		for _, in := range inputs {
			if _, ok := answers[in.ID]; !ok && !seen[in.ID] && usesInput(s.Params, in.ID) {
				seen[in.ID] = true
				missing = append(missing, in)
			}
		}
	}
	if len(missing) > 0 {
		if opts.DryRun {
			var ids []string
			for _, in := range missing {
				ids = append(ids, in.ID)
			}
			p.Notes = append(p.Notes, "Will ask for: "+strings.Join(ids, ", ")+".")
			return nil
		}
		if opts.Yes || !opts.Interactive || opts.In == nil {
			return fmt.Errorf("input %q has no saved answer on this computer: run fitout install in a terminal to answer it", missing[0].ID)
		}
		for _, in := range missing {
			answers[in.ID] = askInput(opts, in)
		}
		if err := saveInputs(opts.InputsPath, answers); err != nil {
			return err
		}
	}
	for _, s := range p.Steps {
		if s.Action == ActSkip || s.Action == ActDown {
			continue
		}
		s.Params = fillInputs(s.Params, inputs, answers)
	}
	return nil
}

func usesInput(params map[string]string, id string) bool {
	for _, v := range params {
		if strings.Contains(v, "{"+id+"}") {
			return true
		}
	}
	return false
}

// fillInputs returns a copy of params with each {id} replaced by its answer.
// Braces that don't name an input are left alone.
func fillInputs(params map[string]string, inputs []manifest.Input, answers map[string]string) map[string]string {
	out := make(map[string]string, len(params))
	for k, v := range params {
		for _, in := range inputs {
			if a, ok := answers[in.ID]; ok {
				v = strings.ReplaceAll(v, "{"+in.ID+"}", a)
			}
		}
		out[k] = v
	}
	return out
}

func askInput(opts Options, in manifest.Input) string {
	for {
		if in.Default != "" {
			fmt.Fprintf(opts.Out, "%s [%s]: ", in.Ask, in.Default)
		} else {
			fmt.Fprintf(opts.Out, "%s: ", in.Ask)
		}
		line, err := opts.In.ReadString('\n')
		answer := strings.TrimSpace(line)
		if answer == "" {
			answer = in.Default
		}
		if answer != "" || err != nil {
			return answer
		}
	}
}

func loadInputs(path string) (map[string]string, error) {
	answers := map[string]string{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return answers, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read inputs: %w", err)
	}
	if err := yaml.Unmarshal(data, &answers); err != nil {
		return nil, fmt.Errorf("parse inputs %s: %w", path, err)
	}
	return answers, nil
}

func saveInputs(path string, answers map[string]string) error {
	data, err := yaml.Marshal(answers)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
