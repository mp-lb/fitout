package apply

import (
	"errors"
	"os"
	"os/exec"
	"time"
)

// unlockSudo asks for the admin password once and keeps sudo unlocked until
// stop is called, so the run never stops halfway for a password. Given a
// password file, it uses that instead and asks nothing.
func unlockSudo(opts Options) (stop func(), err error) {
	if opts.SudoPasswordFile != "" {
		return sudoWithPassword(opts.SudoPasswordFile)
	}
	if opts.Yes || !opts.Interactive {
		if exec.Command("sudo", "-n", "true").Run() != nil {
			return nil, errors.New("some steps need the admin password and sudo is locked; run in a terminal, or pass --sudo-password-file <file> (- reads it from stdin)")
		}
	} else {
		cmd := exec.Command("sudo", "-v")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return nil, errors.New("could not unlock sudo")
		}
	}
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(50 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				_ = exec.Command("sudo", "-n", "-v").Run()
			}
		}
	}()
	return func() { close(done) }, nil
}
