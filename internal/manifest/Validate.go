package manifest

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/mp-lb/fitout/internal/platform"
)

var (
	appIDPattern   = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	packagePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@/+-]*$`)
	unsafeURLChars = regexp.MustCompile(`["\\\s]`)
)

// Validate checks every app and tool, returning all problems at once.
func Validate(m *Manifest) error {
	var errs []error
	for _, id := range SortedAppIDs(m) {
		errs = append(errs, validateApp(id, m.Apps[id])...)
	}
	for _, tool := range m.Tools {
		if !packagePattern.MatchString(tool) {
			errs = append(errs, fmt.Errorf("tools: invalid package name %q", tool))
		}
	}
	return errors.Join(errs...)
}

func validateApp(id string, app App) []error {
	var errs []error
	if !appIDPattern.MatchString(id) {
		errs = append(errs, fmt.Errorf("apps.%s: id must be lowercase words joined by hyphens", id))
	}
	if app.Name == "" {
		errs = append(errs, fmt.Errorf("apps.%s: name is required", id))
	}
	if err := validateURL(app.URL); err != nil {
		errs = append(errs, fmt.Errorf("apps.%s: url %w", id, err))
	}
	for _, p := range app.Platforms {
		if p != platform.MacOS && p != platform.Linux {
			errs = append(errs, fmt.Errorf("apps.%s: unknown platform %q (use macos or linux)", id, p))
		}
	}
	errs = append(errs, validateMethod(id, platform.MacOS, app.MacOS)...)
	errs = append(errs, validateMethod(id, platform.Linux, app.Linux)...)
	return errs
}

func validateMethod(id string, os platform.OS, m *Method) []error {
	if m == nil {
		return nil
	}
	where := fmt.Sprintf("apps.%s.%s", id, os)
	var errs []error
	set := 0
	for _, value := range []string{m.Cask, m.Brew, m.Flatpak} {
		if value != "" {
			set++
			if !packagePattern.MatchString(value) {
				errs = append(errs, fmt.Errorf("%s: invalid package name %q", where, value))
			}
		}
	}
	if set != 1 {
		errs = append(errs, fmt.Errorf("%s: set exactly one of cask, brew or flatpak", where))
	}
	if m.Cask != "" && os != platform.MacOS {
		errs = append(errs, fmt.Errorf("%s: cask is macOS only", where))
	}
	if m.Flatpak != "" && os != platform.Linux {
		errs = append(errs, fmt.Errorf("%s: flatpak is Linux only", where))
	}
	if m.Ref != "" {
		if m.Flatpak == "" {
			errs = append(errs, fmt.Errorf("%s: ref needs flatpak", where))
		}
		if err := validateURL(m.Ref); err != nil {
			errs = append(errs, fmt.Errorf("%s: ref %w", where, err))
		} else if !strings.HasPrefix(m.Ref, "https://") || !strings.HasSuffix(m.Ref, ".flatpakref") {
			errs = append(errs, fmt.Errorf("%s: ref must be an https URL ending in .flatpakref", where))
		}
	}
	return errs
}

func validateURL(raw string) error {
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
