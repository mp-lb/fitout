package journal

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Runner runs the commands that change the machine and logs each one.
type Runner struct {
	LogPath string
	Run     string
	Layer   string
	Action  string
	Out     io.Writer
	Env     []string
}

// Exec runs a command attached to the terminal and logs it with its result.
func (r *Runner) Exec(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, r.Out, r.Out
	if len(r.Env) > 0 {
		cmd.Env = append(os.Environ(), r.Env...)
	}
	err := cmd.Run()
	r.Log(Quote(append([]string{name}, args...)), err)
	return err
}

// Log records a step done some other way (for example a file Fitout wrote).
func (r *Runner) Log(step string, err error) {
	result := "ok"
	if err != nil {
		result = "failed: " + err.Error()
	}
	if logErr := Append(r.LogPath, Entry{Run: r.Run, Layer: r.Layer, Action: r.Action, Step: step, Result: result}); logErr != nil {
		fmt.Fprintf(r.Out, "warning: could not write the log: %v\n", logErr)
	}
}

// Quote joins a command line, quoting arguments that need it.
func Quote(argv []string) string {
	parts := make([]string, len(argv))
	for i, a := range argv {
		if a == "" || strings.ContainsAny(a, " \t\n'\"\\$`*?[]{}()<>|&;#~") {
			parts[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		} else {
			parts[i] = a
		}
	}
	return strings.Join(parts, " ")
}
