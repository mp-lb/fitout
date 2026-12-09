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

// AddFinish appends a message for the end of the run. logout marks it as one
// that a logout takes care of ("log out so PATH changes load").
func AddFinish(path string, logout bool, msg string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	tag := "-"
	if logout {
		tag = "logout"
	}
	_, err = fmt.Fprintf(f, "%s\t%s\n", tag, strings.ReplaceAll(msg, "\n", " "))
	return err
}

// showFinish prints the run's messages once each. Then, if the manifest asks
// for a restart and the run succeeded, it offers to restart; otherwise, if a
// message asked for a logout, it offers that. Either ends the session, so it
// comes last.
func showFinish(path string, opts Options, restart bool) {
	msgs, logout := readFinish(path)
	if len(msgs) > 0 {
		fmt.Fprintln(opts.Out, "\nTo finish:")
		for _, m := range msgs {
			fmt.Fprintln(opts.Out, "  - "+m)
		}
	}
	if restart {
		offerRestart(opts)
		return
	}
	cmd := logoutCommand()
	if !logout || cmd == nil || !opts.Interactive || opts.Yes {
		return
	}
	if ask(opts, "\nLog out now? Save your work in other apps first. [y/N] ", false) {
		cmd.Stdout, cmd.Stderr = opts.Out, opts.Out
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(opts.Out, "Could not log out (%v); log out from the system menu.\n", err)
		}
	}
}

// readFinish reads and removes the run's messages, without repeats, and
// reports whether any asked for a logout.
func readFinish(path string) ([]string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	var msgs []string
	seen := map[string]bool{}
	logout := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		tag, msg, _ := strings.Cut(sc.Text(), "\t")
		logout = logout || tag == "logout"
		if msg != "" && !seen[msg] {
			seen[msg] = true
			msgs = append(msgs, msg)
		}
	}
	f.Close()
	_ = os.Remove(path)
	return msgs, logout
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

// logoutCommand ends the desktop session, or is nil where Fitout doesn't know how.
func logoutCommand() *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("osascript", "-e", `tell application "System Events" to log out`)
	case "linux":
		if _, err := exec.LookPath("gnome-session-quit"); err == nil && os.Getenv("XDG_CURRENT_DESKTOP") != "" {
			return exec.Command("gnome-session-quit", "--logout", "--no-prompt")
		}
		if id := os.Getenv("XDG_SESSION_ID"); id != "" {
			return exec.Command("loginctl", "terminate-session", id)
		}
	}
	return nil
}
