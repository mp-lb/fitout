package apply

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestShowFinishOffersRestartOnlyWhenAStepAsked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "finish.txt")
	if err := AddFinish(path, false, "Restart Firefox."); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	showFinish(path, Options{Out: &out, Yes: true}, false, true)
	if !strings.Contains(out.String(), "Restart Firefox.") || strings.Contains(out.String(), "Restart the computer") {
		t.Fatalf("restart offered though no step asked:\n%s", out.String())
	}

	for range 2 {
		if err := AddFinish(path, true, "Restart so PATH loads."); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	showFinish(path, Options{Out: &out, Yes: true}, false, true)
	got := out.String()
	if strings.Count(got, "Restart so PATH loads.") != 1 || !strings.Contains(got, "Restart the computer to finish.") {
		t.Fatalf("want the message once and a restart line:\n%s", got)
	}
}

func TestShowFinishNoRestartAfterAFailedRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "finish.txt")
	if err := AddFinish(path, true, ""); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	showFinish(path, Options{Out: &out, Yes: true}, true, false)
	if out.Len() != 0 {
		t.Fatalf("unexpected output after a failed run: %q", out.String())
	}
}
