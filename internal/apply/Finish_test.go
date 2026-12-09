package apply

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestShowFinishSaysToRestartWithYes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "finish.txt")
	if err := AddFinish(path, true, "Restart so PATH loads."); err != nil {
		t.Fatal(err)
	}
	if err := AddFinish(path, true, "Restart so PATH loads."); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	showFinish(path, Options{Out: &out, Yes: true, Interactive: true}, true)
	got := out.String()
	if strings.Count(got, "Restart so PATH loads.") != 1 {
		t.Fatalf("message not shown once:\n%s", got)
	}
	if !strings.Contains(got, "Restart the computer to finish.") {
		t.Fatalf("no restart line:\n%s", got)
	}
	if strings.Contains(got, "Log out") {
		t.Fatalf("logout offered alongside restart:\n%s", got)
	}
}

func TestShowFinishWithoutRestartSaysNothingExtra(t *testing.T) {
	var out bytes.Buffer
	showFinish(filepath.Join(t.TempDir(), "none.txt"), Options{Out: &out}, false)
	if out.Len() != 0 {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
