package manifest

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mp-lb/fitout/internal/platform"
)

var (
	idPattern      = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	unsafeURLChars = regexp.MustCompile(`["\\\s]`)
	commitPin      = regexp.MustCompile(`/[0-9a-f]{7,40}/`)
	pciID          = regexp.MustCompile(`^(0x)?[0-9a-fA-F]{4}$`)
	pciClass       = regexp.MustCompile(`^(0x)?([0-9a-fA-F]{2}){1,3}$`)
)

// Validate checks the manifest's structure, returning all problems at once.
// Each kind checks its own parameters later.
func Validate(m *Manifest) error {
	var errs []error
	seen := map[string]string{}
	for _, l := range m.Layers {
		where := l.ID
		if _, ok := seen[l.ID]; ok {
			errs = append(errs, fmt.Errorf("%s: id is used twice", where))
		}
		seen[l.ID] = l.Section
		errs = append(errs, validateLayer(where, l)...)
	}
	for _, l := range m.Layers {
		for _, n := range l.Needs {
			if _, ok := seen[n]; !ok {
				errs = append(errs, fmt.Errorf("%s: needs %q, which is not in the manifest", l.ID, n))
			}
		}
	}
	for name, source := range m.Kinds {
		if err := ValidateKindSource(source); err != nil {
			errs = append(errs, fmt.Errorf("kinds.%s: %w", name, err))
		}
	}
	for _, j := range m.Junk {
		if err := ValidateJunk(j); err != nil {
			errs = append(errs, fmt.Errorf("junk: %w", err))
		}
	}
	return errors.Join(errs...)
}

func validateLayer(where string, l *Layer) []error {
	var errs []error
	if !idPattern.MatchString(l.ID) {
		errs = append(errs, fmt.Errorf("%s: id must be lowercase words joined by hyphens", where))
	}
	if l.URL != "" {
		if err := ValidateURL(l.URL); err != nil {
			errs = append(errs, fmt.Errorf("%s: url %w", where, err))
		}
	}
	// With no kind for an OS it's used on, it's installed by hand: say where from.
	if l.URL == "" {
		for _, os := range []platform.OS{platform.Linux, platform.MacOS} {
			if l.AppliesTo(os) && l.SpecFor(os) == nil && (l.Linux != nil || l.MacOS != nil) {
				errs = append(errs, fmt.Errorf("%s: no kind for %s, so set url (for installing by hand) or platforms", where, os))
			}
		}
	}
	if h := l.Hardware; h != nil {
		if !pciID.MatchString(h.Vendor) {
			errs = append(errs, fmt.Errorf("%s: hardware needs vendor, a 4-digit hex PCI id (10de for NVIDIA)", where))
		}
		if h.Device != "" && !pciID.MatchString(h.Device) {
			errs = append(errs, fmt.Errorf("%s: hardware device must be a 4-digit hex PCI id", where))
		}
		if h.Class != "" && !pciClass.MatchString(h.Class) {
			errs = append(errs, fmt.Errorf("%s: hardware class must be 2, 4 or 6 hex digits (03 for any display)", where))
		}
	}
	for _, p := range l.Platforms {
		if p != platform.MacOS && p != platform.Linux {
			errs = append(errs, fmt.Errorf("%s: unknown platform %q (use macos or linux)", where, p))
		}
	}
	if l.Spec == nil && l.Linux == nil && l.MacOS == nil && l.URL == "" {
		errs = append(errs, fmt.Errorf("%s: set a kind, or a url for installing by hand (url is required)", where))
	}
	for _, c := range l.Cleanup {
		if err := ValidateJunk(c); err != nil {
			errs = append(errs, fmt.Errorf("%s: cleanup: %w", where, err))
		}
	}
	for _, c := range append(append([]string{}, l.Owns.Safe...), l.Owns.Data...) {
		if err := ValidateJunk(c); err != nil {
			errs = append(errs, fmt.Errorf("%s: owns: %w", where, err))
		}
	}
	return errs
}

// ValidateURL checks an http(s) URL that is safe to print and pass on.
func ValidateURL(raw string) error {
	if raw == "" {
		return errors.New("is required")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("must be an http(s) URL: %q", raw)
	}
	if unsafeURLChars.MatchString(raw) {
		return fmt.Errorf("must not contain quotes, backslashes or spaces: %q", raw)
	}
	return nil
}

// ValidateKindSource accepts a local path or an https URL pinned to a commit.
func ValidateKindSource(source string) error {
	if !strings.Contains(source, "://") {
		if source == "" {
			return errors.New("path is empty")
		}
		return nil
	}
	if !strings.HasPrefix(source, "https://") {
		return fmt.Errorf("must be https: %q", source)
	}
	if !strings.HasSuffix(source, "/") {
		return fmt.Errorf("must be a folder URL ending in /: %q", source)
	}
	if !commitPin.MatchString(source) {
		return fmt.Errorf("must be pinned to a commit (a branch can change under you): %q", source)
	}
	return nil
}

// ValidateJunk refuses paths whose deletion would be a disaster.
func ValidateJunk(path string) error {
	if path == "" {
		return errors.New("path is empty")
	}
	clean := filepath.Clean(path)
	protected := []string{"/", "~", "/home", "/usr", "/etc", "/opt", "/var", "~/.config", "~/.local", "~/.local/share", "~/.cache"}
	for _, p := range protected {
		if clean == p {
			return fmt.Errorf("refusing to delete %q", path)
		}
	}
	if clean == "~/.claude" || strings.HasPrefix(clean, "~/.claude/") {
		return fmt.Errorf("refusing %q: that is Claude Code's own config", path)
	}
	if !strings.HasPrefix(path, "~/") && !filepath.IsAbs(path) {
		return fmt.Errorf("%q must start with ~/ or /", path)
	}
	return nil
}
