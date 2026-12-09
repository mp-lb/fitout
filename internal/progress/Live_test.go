package progress

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// final is what's on screen after the last clear: the collapsed result.
func final(out string) string {
	if i := strings.LastIndex(out, "\x1b[J"); i >= 0 {
		return out[i+len("\x1b[J"):]
	}
	return out
}

func TestLiveCollapsesASuccessfulStepToOneLine(t *testing.T) {
	var out bytes.Buffer
	log := filepath.Join(t.TempDir(), "x.log")
	l := &Live{Out: &out, Width: 60}
	w := l.Start(Step{ID: "voxtype", Action: "up", N: 3, Total: 15, LogPath: log})
	_, _ = w.Write([]byte("\x1b[32mDownloading\x1b[0m 10%\r 50%\r100%\nInstalled voxtype\n"))
	l.Done(nil, 12*time.Second)
	got := final(out.String())
	if !strings.Contains(got, "✓") || !strings.Contains(got, "up voxtype") || !strings.Contains(got, "12s") {
		t.Fatalf("no tick line:\n%q", got)
	}
	if strings.Contains(got, "Installed voxtype") {
		t.Fatalf("output not collapsed:\n%q", got)
	}
	data, _ := os.ReadFile(log)
	if !strings.Contains(string(data), "Installed voxtype") {
		t.Fatalf("full output not saved: %q", data)
	}
}

func TestLiveKeepsTheLastLinesOfAFailedStep(t *testing.T) {
	var out bytes.Buffer
	l := &Live{Out: &out, Width: 60}
	w := l.Start(Step{ID: "forum", Action: "up", N: 1, Total: 2})
	_, _ = w.Write([]byte("resolving\nError: checksum mismatch\n"))
	l.Done(errors.New("exit status 1"), time.Second)
	got := final(out.String())
	for _, want := range []string{"✗", "up forum", "Error: checksum mismatch", "exit status 1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q:\n%q", want, got)
		}
	}
}

func TestLiveShowsOnlyTheLastLinesWhileRunning(t *testing.T) {
	var out bytes.Buffer
	l := &Live{Out: &out, Width: 60, Lines: 2}
	w := l.Start(Step{ID: "dnf", Action: "up", N: 1, Total: 1})
	_, _ = w.Write([]byte("one\ntwo\nthree\n"))
	screen := final(out.String())
	if strings.Contains(screen, "one") || !strings.Contains(screen, "two") || !strings.Contains(screen, "three") {
		t.Fatalf("want the last 2 lines:\n%q", screen)
	}
	l.Done(nil, 0)
}

func TestLiveCutsLongLinesToTheWidth(t *testing.T) {
	l := &Live{Width: 20}
	if got := l.cut(strings.Repeat("x", 50), 4); len([]rune(got)) != 15 || !strings.HasSuffix(got, "…") {
		t.Fatalf("cut: %q", got)
	}
}
