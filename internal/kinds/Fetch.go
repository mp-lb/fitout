package kinds

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"go.yaml.in/yaml/v3"
)

// Fetch downloads a custom kind from a pinned folder URL into cache and
// returns the local folder. A pinned URL never changes, so a cached copy is
// reused.
func Fetch(url, cache string) (string, error) {
	sum := sha256.Sum256([]byte(url))
	dir := filepath.Join(cache, "kinds", hex.EncodeToString(sum[:8]))
	if exists(filepath.Join(dir, "up.sh")) && exists(filepath.Join(dir, "down.sh")) {
		return dir, nil
	}
	tmp := dir + ".partial"
	_ = os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	files := append([]string{}, ScriptFiles...)
	for i := 0; i < len(files); i++ {
		f := files[i]
		required := f != "kind.yaml" && f != "status.sh"
		data, status, err := get(client, url+f)
		if err != nil {
			return "", fmt.Errorf("fetch %s%s: %w", url, f, err)
		}
		if status == http.StatusNotFound && !required {
			continue
		}
		if status != http.StatusOK {
			return "", fmt.Errorf("fetch %s%s: HTTP %d", url, f, status)
		}
		if err := os.WriteFile(filepath.Join(tmp, f), data, 0o755); err != nil {
			return "", err
		}
		if f == "kind.yaml" {
			var def Def
			if err := yaml.Unmarshal(data, &def); err != nil {
				return "", fmt.Errorf("%skind.yaml: %w", url, err)
			}
			for _, extra := range def.Files {
				if err := checkFileName(extra); err != nil {
					return "", fmt.Errorf("%skind.yaml: files: %w", url, err)
				}
				files = append(files, extra)
			}
		}
	}
	_ = os.RemoveAll(dir)
	return dir, os.Rename(tmp, dir)
}

func get(client *http.Client, url string) ([]byte, int, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return data, resp.StatusCode, err
}
