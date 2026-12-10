package apply

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/term"
)

// sudoWithPassword unlocks sudo with a password from a file (or stdin, for
// "-"), for runs with no terminal. Without a terminal, sudo keeps a separate
// ticket for each parent process, so one unlock can't cover the sudo calls in
// kinds' scripts. Instead every sudo the run starts goes through a shim on
// PATH that runs the real sudo with an askpass helper. The password never
// reaches argv, the environment, the log or an error; it sits in a private
// file that stop deletes.
func sudoWithPassword(path string) (stop func(), err error) {
	if path == "-" && term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, errors.New("--sudo-password-file -: stdin is a terminal; leave the flag out and Fitout asks for the password")
	}
	pw, err := readSudoPassword(path, os.Stdin)
	if err != nil {
		return nil, err
	}
	real, err := exec.LookPath("sudo")
	if err != nil {
		return nil, errors.New("some steps need the admin password, but sudo isn't installed")
	}
	check := exec.Command(real, "-S", "-p", "", "-v")
	check.Stdin = bytes.NewReader(append(pw, '\n'))
	if check.Run() != nil {
		return nil, errors.New("could not unlock sudo with the password from --sudo-password-file")
	}
	dir, err := os.MkdirTemp(os.Getenv("XDG_RUNTIME_DIR"), "fitout-sudo-")
	if err != nil {
		return nil, err
	}
	if err := writeSudoHelpers(dir, real, pw); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	oldPath := os.Getenv("PATH")
	oldAskpass, hadAskpass := os.LookupEnv("SUDO_ASKPASS")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+oldPath)
	os.Setenv("SUDO_ASKPASS", filepath.Join(dir, "askpass"))
	return func() {
		os.Setenv("PATH", oldPath)
		if hadAskpass {
			os.Setenv("SUDO_ASKPASS", oldAskpass)
		} else {
			os.Unsetenv("SUDO_ASKPASS")
		}
		os.RemoveAll(dir)
	}, nil
}
