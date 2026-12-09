package apply

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// finishPath is the run's file of end-of-run messages, removed once shown.
func finishPath(opts Options, runID string) string {
	return filepath.Join(opts.Store.Root, "finish-"+runID+".txt")
}

// AddFinish appends a message for the end of the run. restart marks it as
// one a restart takes care of ("PATH changes load"); the message may then be
// empty.
func AddFinish(path string, restart bool, msg string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	tag := "-"
	if restart {
		tag = "restart"
	}
	_, err = fmt.Fprintf(f, "%s\t%s\n", tag, strings.ReplaceAll(msg, "\n", " "))
	return err
}

// showFinish prints the run's messages once each. Then, if the run succeeded
// and a layer that ran asked for a restart (or the manifest always does), it
// offers to restart. That ends the session, so it comes last.
func showFinish(path string, opts Options, always, ok bool) {
	msgs, asked := readFinish(path)
	if len(msgs) > 0 {
		fmt.Fprintln(opts.Out, "\nTo finish:")
		for _, m := range msgs {
			fmt.Fprintln(opts.Out, "  - "+m)
		}
	}
	if ok && (always || asked) {
		offerRestart(opts)
	}
}

// readFinish reads and removes the run's messages, without repeats, and
// reports whether any asked for a restart. "logout" is the tag kinds from
// before 1.6 write for the same thing.
func readFinish(path string) ([]string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	var msgs []string
	seen := map[string]bool{}
	restart := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		tag, msg, _ := strings.Cut(sc.Text(), "\t")
		restart = restart || tag == "restart" || tag == "logout"
		if msg != "" && !seen[msg] {
			seen[msg] = true
			msgs = append(msgs, msg)
		}
	}
	f.Close()
	_ = os.Remove(path)
	return msgs, restart
}

// offerRestart asks to restart the computer (default yes). With --yes or no
// terminal it only says to.
func offerRestart(opts Options) {
	cmd := restartCommand()
	if cmd == nil || !opts.Interactive || opts.Yes {
		fmt.Fprintln(opts.Out, "\nRestart the computer to finish.")
		return
	}
	if !ask(opts, "\nRestart now to finish? Save your work in other apps first. [Y/n] ", true) {
		fmt.Fprintln(opts.Out, "Restart the computer when you can.")
		return
	}
	cmd.Stdout, cmd.Stderr = opts.Out, opts.Out
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(opts.Out, "Could not restart (%v); restart from the system menu.\n", err)
	}
}

// restartCommand restarts the computer, or is nil where Fitout doesn't know how.
func restartCommand() *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("osascript", "-e", `tell application "System Events" to restart`)
	case "linux":
		if _, err := exec.LookPath("systemctl"); err == nil {
			return exec.Command("systemctl", "reboot")
		}
	}
	return nil
}
