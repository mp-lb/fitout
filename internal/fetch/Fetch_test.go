package fetch

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFetchDownloadsOnceAndChecks(t *testing.T) {
	body := "release bytes"
	sum := sha256.Sum256([]byte(body))
	want := hex.EncodeToString(sum[:])
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	cache := t.TempDir()

	for i := 0; i < 2; i++ {
		p, err := Fetch(srv.URL+"/app-1.2.rpm", want, cache)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(p, "app-1.2.rpm") {
			t.Fatalf("name: %s", p)
		}
		if data, _ := os.ReadFile(p); string(data) != body {
			t.Fatalf("content: %q", data)
		}
	}
	if hits != 1 {
		t.Fatalf("downloaded %d times, want 1", hits)
	}
	if _, err := Fetch(srv.URL+"/other.rpm", strings.Repeat("0", 64), cache); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("want a checksum mismatch, got %v", err)
	}
	if _, err := Fetch(srv.URL+"/plain.bin", "", cache); err != nil {
		t.Fatal(err)
	}
	if _, err := Fetch(srv.URL+"/plain.bin", "", cache); err != nil || hits != 3 {
		t.Fatalf("by URL should cache too: hits %d, %v", hits, err)
	}
}
