package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Entry is one line of the log: one step of one layer in one run.
type Entry struct {
	Time   time.Time `json:"time"`
	Run    string    `json:"run"`
	Layer  string    `json:"layer"`
	Action string    `json:"action"`
	Step   string    `json:"step"`
	Result string    `json:"result"`
}

// Append adds an entry to the log at path. The log is never rewritten.
func Append(path string, e Entry) error {
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s\n", line)
	return err
}
