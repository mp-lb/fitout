package apply

import (
	"os"
	"path/filepath"
	"strings"
)

// writeSudoHelpers writes, into a private folder, the password file, an
// askpass helper that prints it, and a sudo shim that runs the real sudo with
// that helper. Neither script contains the password.
func writeSudoHelpers(dir, real string, pw []byte) error {
	file := filepath.Join(dir, "password")
	if err := os.WriteFile(file, pw, 0o600); err != nil {
		return err
	}
	askpass := "#!/bin/sh\nexec cat " + shQuote(file) + "\n"
	if err := os.WriteFile(filepath.Join(dir, "askpass"), []byte(askpass), 0o700); err != nil {
		return err
	}
	shim := "#!/bin/sh\nexec " + shQuote(real) + " -A \"$@\"\n"
	return os.WriteFile(filepath.Join(dir, "sudo"), []byte(shim), 0o700)
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
