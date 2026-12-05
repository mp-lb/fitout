package brewfile

import (
	"testing"

	"github.com/mp-lb/fitout/internal/manifest"
)

func TestRender(t *testing.T) {
	got := Render([]string{"ripgrep"}, []manifest.Method{
		{Cask: "obs"},
		{Flatpak: "com.obsproject.Studio"},
		{Flatpak: "org.ladybird.Ladybird", Remote: "ladybird", RemoteURL: "https://flatpak.ladybird.org/repo/"},
	})
	want := `brew "ripgrep"
cask "obs"
flatpak "com.obsproject.Studio"
flatpak "org.ladybird.Ladybird", remote: "ladybird", url: "https://flatpak.ladybird.org/repo/"
`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
