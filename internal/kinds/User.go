package kinds

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// User is a step a person does by hand: up shows a message and waits until
// they are done (or until check passes); down shows an optional undo message.
type User struct{ base }

func (User) Name() string { return "user" }

func (User) Params() []Param {
	return []Param{{Name: "msg", Required: true}, {Name: "check"}, {Name: "undo"}}
}

func (User) Status(c *Context) (Status, error) {
	check := c.Params["check"]
	return Status{Present: check != "" && runCheck(check)}, nil
}

func (User) Up(c *Context) error {
	check := c.Params["check"]
	if check != "" && runCheck(check) {
		c.Run.Log("check passed: "+check, nil)
		return nil
	}
	fmt.Fprintf(c.Out, "\n%s: %s\n", c.Name, c.Params["msg"])
	if !c.Interactive {
		return errors.New("this step needs you; run fitout in a terminal")
	}
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Fprint(c.Out, "Press Enter when done (s to skip): ")
		answer, _ := reader.ReadString('\n')
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(answer)), "s") {
			return errors.New("skipped")
		}
		if check == "" || runCheck(check) {
			c.Run.Log("done by hand: "+c.Params["msg"], nil)
			return nil
		}
		fmt.Fprintf(c.Out, "Not done yet (%s fails).\n", check)
	}
}

func (User) Down(c *Context) error {
	if undo := c.Params["undo"]; undo != "" {
		fmt.Fprintf(c.Out, "%s: %s\n", c.Name, undo)
		c.Run.Log("asked to undo by hand: "+undo, nil)
	}
	return nil
}

func runCheck(check string) bool {
	cmd := exec.Command("sh", "-c", check)
	cmd.Dir, _ = os.UserHomeDir()
	return cmd.Run() == nil
}
