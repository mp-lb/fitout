package apply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeSudo puts a sudo on PATH that accepts the password "s3cret" on stdin
// (-S) or from $SUDO_ASKPASS (-A), and logs the commands it runs.
func fakeSudo(t *testing.T) (log string) {
	t.Helper()
	bin := t.TempDir()
	log = filepath.Join(t.TempDir(), "sudo.log")
	script := `#!/bin/sh
case "$1" in
  -S) read -r pw; [ "$pw" = s3cret ] ;;
  -A) shift; [ "$("$SUDO_ASKPASS")" = s3cret ] && echo "$*" >> ` + shQuote(log) + ` ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "sudo"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	return log
}

func passwordFile(t *testing.T, pw string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "pw")
	if err := os.WriteFile(f, []byte(pw), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestSudoWithPasswordCoversChildProcesses(t *testing.T) {
	log := fakeSudo(t)
	path := os.Getenv("PATH")
	stop, err := sudoWithPassword(passwordFile(t, "s3cret\n"))
	if err != nil {
		t.Fatal(err)
	}
	askpass := os.Getenv("SUDO_ASKPASS")
	dir := filepath.Dir(askpass)
	for _, f := range []string{"sudo", "askpass"} {
		data, _ := os.ReadFile(filepath.Join(dir, f))
		if strings.Contains(string(data), "s3cret") {
			t.Fatalf("%s holds the password", f)
		}
	}
	// A kind's script, a grandchild of fitout, runs plain sudo.
	if out, err := exec.Command("bash", "-c", "sudo dnf install -y x").CombinedOutput(); err != nil {
		t.Fatalf("sudo in a child: %v %s", err, out)
	}
	stop()
	got, _ := os.ReadFile(log)
	if string(got) != "dnf install -y x\n" {
		t.Fatalf("sudo log = %q", got)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("helper folder left behind: %v", err)
	}
	if os.Getenv("PATH") != path || os.Getenv("SUDO_ASKPASS") != "" {
		t.Fatal("environment not restored")
	}
}

func TestSudoWithPasswordWrong(t *testing.T) {
	fakeSudo(t)
	_, err := sudoWithPassword(passwordFile(t, "nope"))
	if err == nil || strings.Contains(err.Error(), "nope") {
		t.Fatalf("err = %v", err)
	}
}

func TestReadSudoPassword(t *testing.T) {
	pw, err := readSudoPassword("-", strings.NewReader("s3cret\r\n"))
	if err != nil || string(pw) != "s3cret" {
		t.Fatalf("pw = %q, err = %v", pw, err)
	}
	if _, err := readSudoPassword("-", strings.NewReader("\n")); err == nil {
		t.Fatal("empty password accepted")
	}
	if _, err := readSudoPassword(filepath.Join(t.TempDir(), "missing"), nil); err == nil {
		t.Fatal("missing file accepted")
	}
}
