package progress

import (
	"fmt"
	"io"
	"os"
	"time"
)

// Plain prints every line of every step, as it comes.
type Plain struct {
	Out  io.Writer
	step Step
	file *os.File
}

func (p *Plain) Start(s Step) io.Writer {
	p.step = s
	fmt.Fprintf(p.Out, "\n==> %s %s  [%d/%d]\n", s.Action, s.ID, s.N, s.Total)
	p.file = openLog(s.LogPath)
	if p.file == nil {
		return p.Out
	}
	return io.MultiWriter(p.Out, p.file)
}

func (p *Plain) Done(err error, took time.Duration) {
	closeLog(p.file)
	p.file = nil
	took = took.Round(time.Second)
	switch {
	case err != nil:
		fmt.Fprintf(p.Out, "%s: failed after %s: %v\n", p.step.ID, took, err)
	case took >= 10*time.Second:
		fmt.Fprintf(p.Out, "    %s done in %s\n", p.step.ID, took)
	}
}

func (p *Plain) Note(msg string) {
	fmt.Fprintf(p.Out, "\n%s\n", msg)
}
