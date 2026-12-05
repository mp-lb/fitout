package brewfile

import (
	"testing"

	"github.com/mp-lb/fitout/internal/manifest"
)

func TestRender(t *testing.T) {
	got := Render([]string{"ripgrep"}, []manifest.Method{{Cask: "obs"}, {Brew: "wget"}})
	want := "brew \"ripgrep\"\ncask \"obs\"\nbrew \"wget\"\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
