package progress

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Live keeps the running step's header pinned, with a timer and its last
// few output lines in a dim colour, and collapses each finished step to one
// line. A failed step keeps its last lines on screen.
type Live struct {
	Out io.Writer
	// Width is the terminal's width; lines are cut to fit so redraws stay
	// in place.
	Width int
	// Lines is how many output lines to show under the header (default 8).
	Lines int

	mu      sync.Mutex
	step    Step
	started time.Time
	tail    []string // last finished lines, newest last
	partial string   // the line being written
	drawn   int      // lines on screen to clear on the next redraw
	file    *os.File
	stop    chan struct{}
	plain   *Plain
	begun   bool
}

const (
	dim   = "\x1b[2m"
	bold  = "\x1b[1m"
	green = "\x1b[32m"
	red   = "\x1b[31m"
	reset = "\x1b[0m"
	keep  = 15 // lines kept on screen when a step fails
)

func (l *Live) Start(s Step) io.Writer {
	if !l.begun {
		l.begun = true
		fmt.Fprintln(l.Out) // a blank line after the plan
	}
	if s.Interactive {
		l.plain = &Plain{Out: l.Out}
		return l.plain.Start(s)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.step, l.started = s, time.Now()
	l.tail, l.partial, l.drawn = nil, "", 0
	l.file = openLog(s.LogPath)
	l.stop = make(chan struct{})
	l.redraw()
	go l.tick(l.stop)
	return writerFunc(l.write)
}

func (l *Live) Done(err error, took time.Duration) {
	if l.plain != nil {
		l.plain.Done(err, took)
		l.plain = nil
		return
	}
	close(l.stop)
	l.mu.Lock()
	defer l.mu.Unlock()
	closeLog(l.file)
	l.file = nil
	l.clear()
	took = took.Round(time.Second)
	s := l.step
	if err == nil {
		fmt.Fprintf(l.Out, "%s✓%s %s %s  %s[%d/%d]  %s%s\n", green, reset, s.Action, s.ID, dim, s.N, s.Total, took, reset)
		return
	}
	fmt.Fprintf(l.Out, "%s✗ %s %s%s  %s[%d/%d]  %s%s\n", red, s.Action, s.ID, reset, dim, s.N, s.Total, took, reset)
	lines := l.lines()
	if len(lines) > keep {
		lines = lines[len(lines)-keep:]
	}
	for _, line := range lines {
		fmt.Fprintf(l.Out, "    %s%s%s\n", dim, l.cut(line, 4), reset)
	}
	fmt.Fprintf(l.Out, "    %v\n", err)
	if s.LogPath != "" {
		fmt.Fprintf(l.Out, "    %sfull output: %s%s\n", dim, s.LogPath, reset)
	}
}

func (l *Live) Note(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintf(l.Out, "%s\n", msg)
}

func (l *Live) tick(stop chan struct{}) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			l.mu.Lock()
			l.redraw()
			l.mu.Unlock()
		}
	}
}

func (l *Live) write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		_, _ = l.file.Write(p)
	}
	for _, r := range ansi.ReplaceAllString(string(p), "") {
		switch r {
		case '\n':
			l.push(l.partial)
			l.partial = ""
		case '\r':
			l.partial = "" // a progress bar redrawing its line
		default:
			l.partial += string(r)
		}
	}
	l.redraw()
	return len(p), nil
}

func (l *Live) push(line string) {
	if strings.TrimSpace(line) == "" {
		return
	}
	l.tail = append(l.tail, line)
	if len(l.tail) > keep {
		l.tail = l.tail[len(l.tail)-keep:]
	}
}

// lines is the output so far, including the line being written.
func (l *Live) lines() []string {
	lines := append([]string{}, l.tail...)
	if strings.TrimSpace(l.partial) != "" {
		lines = append(lines, l.partial)
	}
	return lines
}

func (l *Live) redraw() {
	l.clear()
	s := l.step
	elapsed := time.Since(l.started).Round(time.Second)
	fmt.Fprintf(l.Out, "%s==> %s %s%s  %s[%d/%d]  %s%s\n", bold, s.Action, s.ID, reset, dim, s.N, s.Total, clock(elapsed), reset)
	lines := l.lines()
	n := l.Lines
	if n <= 0 {
		n = 8
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for _, line := range lines {
		fmt.Fprintf(l.Out, "    %s%s%s\n", dim, l.cut(line, 4), reset)
	}
	l.drawn = 1 + len(lines)
}

// clear moves up over what was drawn and clears to the end of the screen.
func (l *Live) clear() {
	if l.drawn > 0 {
		fmt.Fprintf(l.Out, "\x1b[%dF\x1b[J", l.drawn)
		l.drawn = 0
	}
}

func (l *Live) cut(line string, indent int) string {
	line = strings.ReplaceAll(line, "\t", "  ")
	max := l.Width - indent - 1
	if max < 10 {
		max = 10
	}
	r := []rune(line)
	if len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return line
}

func clock(d time.Duration) string {
	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

// ansi matches escape sequences in command output (colours, cursor moves).
var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07|\x1b[@-Z\\-_]`)

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
