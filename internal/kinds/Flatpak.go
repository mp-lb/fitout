package kinds

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mp-lb/fitout/internal/platform"
)

const flathubRepo = "https://dl.flathub.org/repo/flathub.flatpakrepo"

var (
	flatpakID    = regexp.MustCompile(`^[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)+$`)
	unusedRow    = regexp.MustCompile(`^\s*\d+\.\s+(\S+)\s+(\S+)`)
	flatpakrefRe = regexp.MustCompile(`^https://\S+\.flatpakref$`)
)

// Flatpak installs desktop apps per user, so installs need no admin rights
// and keep signature checking. Down also removes runtimes and remotes this
// layer added that nothing uses any more.
type Flatpak struct{ base }

func (Flatpak) Name() string { return "flatpak" }

func (Flatpak) Params() []Param {
	return []Param{{Name: "id", Required: true}, {Name: "ref"}}
}

func (Flatpak) Platforms() []platform.OS { return []platform.OS{platform.Linux} }
func (Flatpak) Requires() []string       { return []string{"flatpak"} }

func (Flatpak) Validate(p map[string]string) error {
	if !flatpakID.MatchString(p["id"]) {
		return fmt.Errorf("flatpak: invalid app id %q", p["id"])
	}
	if p["ref"] != "" && !flatpakrefRe.MatchString(p["ref"]) {
		return errors.New("flatpak: ref must be an https URL ending in .flatpakref")
	}
	return nil
}

func (Flatpak) Status(c *Context) (Status, error) {
	if _, err := exec.LookPath("flatpak"); err != nil {
		return Status{}, nil
	}
	return Status{Present: succeeds("flatpak", "info", c.Params["id"])}, nil
}

func (Flatpak) Up(c *Context) error {
	id := c.Params["id"]
	runtimesBefore := filepath.Join(c.State, "runtimes-before")
	remotesBefore := filepath.Join(c.State, "remotes-before")
	// Record before changing; a rerun keeps the first record.
	if !exists(runtimesBefore) {
		if err := writeLines(runtimesBefore, userRuntimes()); err != nil {
			return err
		}
	}
	if !exists(remotesBefore) {
		if err := writeLines(remotesBefore, userRemotes()); err != nil {
			return err
		}
	}

	var err error
	switch {
	case c.Mode == Update:
		err = c.Run.Exec("flatpak", "update", "--user", "-y", "--noninteractive", id)
	case c.Params["ref"] != "":
		err = c.Run.Exec("flatpak", installArgs(c.Mode, c.Params["ref"])...)
	default:
		if !contains(userRemotes(), "flathub") {
			if err := c.Run.Exec("flatpak", "remote-add", "--user", "--if-not-exists", "flathub", flathubRepo); err != nil {
				return fmt.Errorf("add flathub remote: %w", err)
			}
		}
		err = c.Run.Exec("flatpak", installArgs(c.Mode, "flathub", id)...)
	}

	// Remember what this layer added, even if the install failed partway.
	added := minus(userRemotes(), readLines(remotesBefore))
	if len(added) > 0 {
		shared := filepath.Join(c.Shared, "added-remotes")
		all := readLines(shared)
		all = append(all, minus(added, all)...)
		_ = writeLines(shared, all)
	}
	_ = writeLines(filepath.Join(c.State, "runtimes-added"), minus(userRuntimes(), readLines(runtimesBefore)))
	return err
}

func installArgs(mode Mode, args ...string) []string {
	out := []string{"install", "--user", "-y", "--noninteractive"}
	if mode == Reinstall {
		out = append(out, "--reinstall")
	}
	return append(out, args...)
}

func (Flatpak) Down(c *Context) error {
	id := c.Params["id"]
	if succeeds("flatpak", "info", "--user", id) {
		if err := c.Run.Exec("flatpak", "uninstall", "--user", "-y", "--noninteractive", id); err != nil {
			return err
		}
	}
	// Runtimes this layer added that nothing uses now.
	unused := unusedRuntimes()
	for _, ref := range readLines(filepath.Join(c.State, "runtimes-added")) {
		if unused[refKey(ref)] {
			if err := c.Run.Exec("flatpak", "uninstall", "--user", "-y", "--noninteractive", ref); err != nil {
				return err
			}
		}
	}
	// Remotes Fitout added that no user install comes from any more.
	shared := filepath.Join(c.Shared, "added-remotes")
	origins := lines("flatpak", "list", "--user", "--columns=origin")
	var keep []string
	for _, r := range readLines(shared) {
		if contains(origins, r) || !contains(userRemotes(), r) {
			if contains(origins, r) {
				keep = append(keep, r)
			}
			continue
		}
		if err := c.Run.Exec("flatpak", "remote-delete", "--user", r); err != nil {
			return err
		}
	}
	return writeLines(shared, keep)
}

func userRuntimes() []string {
	return lines("flatpak", "list", "--user", "--runtime", "--columns=ref")
}

func userRemotes() []string {
	return lines("flatpak", "remotes", "--user", "--columns=name")
}

// unusedRuntimes asks flatpak which user runtimes nothing needs, answering
// no to its prompt, and returns them as "id branch".
func unusedRuntimes() map[string]bool {
	cmd := exec.Command("flatpak", "uninstall", "--user", "--unused")
	cmd.Stdin = strings.NewReader("n\n")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	_ = cmd.Run()
	res := map[string]bool{}
	for _, l := range strings.Split(out.String(), "\n") {
		if m := unusedRow.FindStringSubmatch(l); m != nil {
			res[m[1]+" "+m[2]] = true
		}
	}
	return res
}

// refKey turns id/arch/branch into "id branch".
func refKey(ref string) string {
	parts := strings.Split(ref, "/")
	if len(parts) != 3 {
		return ref
	}
	return parts[0] + " " + parts[2]
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
