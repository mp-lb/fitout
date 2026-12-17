package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Run the actual registry scripts without network, root or a host RPM database.
func rpmFixture(t *testing.T, pkg, tag, asset string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("FITOUT_STATE", dir)
	t.Setenv("FITOUT_PARAM_PACKAGE", pkg)
	t.Setenv("FITOUT_PARAM_TAG", tag)
	t.Setenv("FITOUT_PARAM_ASSET", asset)
	t.Setenv("FITOUT_PARAM_GITHUB", "mp-lb/releases")
	t.Setenv("FITOUT_PARAM_KEY", "https://example.org/key")
	t.Setenv("FITOUT_PARAM_KEY_SHA256", "pinned")
	t.Setenv("FITOUT_MODE", "update")
	for name, script := range map[string]string{
		"curl": `case "$*" in
  *page=2) cat "$FITOUT_STATE/page2" ;;
  *) cat "$FITOUT_STATE/releases" ;;
 esac`,
		"rpm": `case "$*" in
  *NAME*) echo "$FITOUT_PARAM_PACKAGE" ;;
  *VERSION*) echo 0.1.10 ;;
  *NEVRA*) echo "$FITOUT_PARAM_PACKAGE-0.1.11-1.x86_64" ;;
  *DBINSTANCE*) [ -z "${MISMATCH:-}" ] || exit 1; cat "$FITOUT_STATE/instance" ;;
 esac`,
		"fitout": `echo "$*" >> "$FITOUT_STATE/log"
 case "$1" in
  fetch) [ "$4" != "https://example.org/key" ] || [ -z "${BAD_PIN:-}" ] || exit 1; echo "$FITOUT_STATE/releases" ;;
  run) if [ -z "${NOOP:-}" ]; then echo 2 > "$FITOUT_STATE/instance"; fi ;;
 esac`,
		"rpmkeys": `echo "$*" >> "$FITOUT_STATE/log"
 if [ -z "${BAD_SIGNATURE:-}" ]; then echo "digests signatures OK"; fi`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/bash\n"+script+"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "instance"), []byte("1"), 0600); err != nil {
		t.Fatal(err)
	}
	var releases []map[string]any
	add := func(tag, name string, draft, pre bool) {
		releases = append(releases, map[string]any{
			"tag_name": tag, "draft": draft, "prerelease": pre,
			"assets": []any{map[string]string{
				"name": name, "browser_download_url": "https://example.org/" + tag,
				"digest": "sha256:" + tag,
			}},
		})
	}
	filename := strings.Replace(asset, "*", "0.1.11", 1)
	prefix := strings.TrimSuffix(tag, "*")
	add(prefix+"0.1.9", filename, false, false)
	add("other-v99", filename, false, false)
	add(prefix+"0.1.15", filename, true, false)
	add(prefix+"0.1.14", filename, false, true)
	add(prefix+"0.1.14-rc.1", filename, false, false)
	add(prefix+"latest", filename, false, false)
	add(prefix+"0.1.13", "arm64.rpm", false, false)
	if pkg == "forum-desktop" {
		for len(releases) < 100 {
			add("unrelated-v1", filename, false, false)
		}
	}
	add(prefix+"0.1.11", filename, false, false)
	add(prefix+"0.1.10", filename, false, false)
	if len(releases) > 100 {
		writePage(t, dir, "page2", releases[100:])
		releases = releases[:100]
	}
	writePage(t, dir, "releases", releases)
	return dir
}

func writePage(t *testing.T, dir, name string, releases []map[string]any) {
	t.Helper()
	data, err := json.Marshal(releases)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestRPMRelease(t *testing.T) {
	for _, app := range []string{"simplweb", "simplkode", "forum", "simplvoice", "artcraft-launcher"} {
		t.Run(app, func(t *testing.T) {
			pkg, tag, asset := app+"-desktop", app+"-desktop-v*", app+"-linux-x86_64.rpm"
			if app == "simplvoice" {
				pkg = app
			}
			if app == "artcraft-launcher" {
				pkg, tag, asset = app, "v*", "artcraft-launcher-*-linux-x86_64.rpm"
			}
			dir := rpmFixture(t, pkg, tag, asset)
			out, err := exec.Command("bash", "rpm/status.sh").CombinedOutput()
			if err != nil || string(out) != "up 0.1.10\navailable 0.1.11\n" {
				t.Errorf("status: %s %v", out, err)
			}
			out, err = exec.Command("bash", "rpm/up.sh").CombinedOutput()
			if err != nil {
				t.Fatalf("update: %s %v", out, err)
			}
			log, _ := os.ReadFile(filepath.Join(dir, "log"))
			release := strings.TrimSuffix(tag, "*") + "0.1.11"
			for _, want := range []string{
				fmt.Sprintf("fetch --sha256 %s https://example.org/%s", release, release),
				"fetch --sha256 pinned https://example.org/key",
				"--import", "_pkgverify_level all -K",
				"run -- sudo dnf install -y",
			} {
				if !strings.Contains(string(log), want) {
					t.Errorf("missing %q in %s", want, log)
				}
			}
		})
	}
}

func TestRPMReinstall(t *testing.T) {
	for _, tc := range []struct {
		name, failure, message string
		runDNF                 bool
	}{
		{"same build", "", "", true},
		{"no transaction", "NOOP", "did not reinstall", true},
		{"different build", "MISMATCH", "without --reinstall", false},
		{"bad signature", "BAD_SIGNATURE", "signature check FAILED", false},
		{"wrong key", "BAD_PIN", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := rpmFixture(t, "simplweb-desktop", "simplweb-desktop-v*", "simplweb-linux-x86_64.rpm")
			t.Setenv("FITOUT_MODE", "reinstall")
			if tc.failure != "" {
				t.Setenv(tc.failure, "1")
			}
			out, err := exec.Command("bash", "rpm/up.sh").CombinedOutput()
			log, _ := os.ReadFile(filepath.Join(dir, "log"))
			if (err != nil) != (tc.failure != "") || !strings.Contains(string(out), tc.message) || strings.Contains(string(log), "dnf reinstall") != tc.runDNF {
				t.Fatalf("%v: %s\n%s", err, out, log)
			}
		})
	}
}

func TestRPMMissingDigest(t *testing.T) {
	dir := rpmFixture(t, "app", "v*", "app.rpm")
	path := filepath.Join(dir, "releases")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "sha256:v0.1.11", "")), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("bash", "rpm/up.sh").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "no checksum") {
		t.Fatalf("%v: %s", err, out)
	}
}
