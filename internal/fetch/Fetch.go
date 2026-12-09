// Package fetch downloads a file once into a cache folder and returns the
// local copy, checked against a sha256 when one is given.
package fetch

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Fetch returns a local copy of rawURL in cache, downloading it only if the
// cache lacks it. With want (a sha256 in hex) the copy is keyed and checked
// by it; without, it's keyed by the URL, so use that only for URLs whose
// content never changes (versioned release assets).
func Fetch(rawURL, want, cache string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", fmt.Errorf("not a download URL: %s", rawURL)
	}
	name := path.Base(u.Path)
	if name == "." || name == "/" || name == "" {
		name = "download"
	}
	want = strings.ToLower(strings.TrimSpace(want))
	key := want
	if key == "" {
		sum := sha256.Sum256([]byte(rawURL))
		key = "url-" + hex.EncodeToString(sum[:8])
	}
	dir := filepath.Join(cache, key)
	file := filepath.Join(dir, name)
	if _, err := os.Stat(file); err == nil {
		if want == "" {
			return file, nil
		}
		if got, err := sumFile(file); err == nil && got == want {
			return file, nil
		}
		_ = os.Remove(file) // damaged: download again
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".part-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	resp, err := http.Get(rawURL)
	if err != nil {
		tmp.Close()
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return "", fmt.Errorf("%s: %s", rawURL, resp.Status)
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), resp.Body); err != nil {
		tmp.Close()
		return "", fmt.Errorf("%s: %w", rawURL, err)
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); want != "" && got != want {
		return "", fmt.Errorf("%s: checksum mismatch (got %s, want %s)", rawURL, got, want)
	}
	// Readable by all, like a normal download: a shared cache is read by
	// other users (root's dnf, a VM).
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		return "", err
	}
	return file, nil
}

func sumFile(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
