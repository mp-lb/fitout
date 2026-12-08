package apply

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

var envRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}|\$([A-Za-z_][A-Za-z0-9_]*)`)

// loadLoginEnv applies the user's environment.d PATH settings to this
// process, so a layer that puts a folder on PATH for future logins (mise's
// shims) works for the layers after it in the same run. Linux only.
func loadLoginEnv() {
	if runtime.GOOS != "linux" {
		return
	}
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if cfg == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		cfg = filepath.Join(home, ".config")
	}
	files, _ := filepath.Glob(filepath.Join(cfg, "environment.d", "*.conf"))
	sort.Strings(files)
	for _, f := range files {
		applyEnvFile(f)
	}
}

func applyEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, value, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok || key != "PATH" {
			continue
		}
		value = envRef.ReplaceAllStringFunc(value, func(m string) string {
			name := envRef.FindStringSubmatch(m)
			if name[1] != "" {
				return os.Getenv(name[1])
			}
			return os.Getenv(name[2])
		})
		os.Setenv("PATH", dedupePath(value))
	}
}

// dedupePath drops repeated entries, keeping the first.
func dedupePath(p string) string {
	seen := map[string]bool{}
	var out []string
	for _, dir := range filepath.SplitList(p) {
		if dir != "" && !seen[dir] {
			seen[dir] = true
			out = append(out, dir)
		}
	}
	return strings.Join(out, string(os.PathListSeparator))
}
