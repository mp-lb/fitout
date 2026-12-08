package kinds

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// Sh is an inline layer: one-line `up`, `down` and optional `check` shell
// commands in the manifest. Down runs the command recorded at up, so editing
// the manifest later never changes what down does.
type Sh struct{ base }

func (Sh) Name() string { return "sh" }

func (Sh) Params() []Param {
	return []Param{{Name: "up", Required: true}, {Name: "down", Required: true}, {Name: "check"}, {Name: "root", Default: "no"}}
}

func (Sh) Validate(p map[string]string) error {
	switch p["root"] {
	case "yes", "no", "true", "false":
		return nil
	}
	return errors.New("sh: root must be yes or no")
}

// RootFor reports whether this layer's commands need the admin password.
func (Sh) RootFor(p map[string]string) bool { return p["root"] == "yes" || p["root"] == "true" }

func (Sh) Status(c *Context) (Status, error) {
	check := c.Params["check"]
	return Status{Present: check != "" && shell(c, check, false) == nil}, nil
}

func (Sh) Up(c *Context) error   { return shell(c, c.Params["up"], true) }
func (Sh) Down(c *Context) error { return shell(c, c.Params["down"], true) }

// shell runs a command with bash in the user's home folder; changes are
// logged as one step.
func shell(c *Context, command string, log bool) error {
	cmd := exec.Command("bash", "-c", command)
	cmd.Dir, _ = os.UserHomeDir()
	env := os.Environ()
	if exe, err := os.Executable(); err == nil {
		env = append(env, "PATH="+filepath.Dir(exe)+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	cmd.Env = append(env, "FITOUT_LAYER="+c.Layer, "FITOUT_STATE="+c.State, "FITOUT_FINISH="+c.Finish)
	if log {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, c.Out, c.Out
	}
	err := cmd.Run()
	if log && c.Run != nil {
		c.Run.Log(command, err)
	}
	return err
}
