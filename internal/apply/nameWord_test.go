package apply

import "testing"

func TestNameWord(t *testing.T) {
	for id, want := range map[string]string{
		"org.kiwix.desktop":             "kiwix",
		"com.github.PintaProject.Pinta": "Pinta",
		"com.example.App":               "example",
		"@scope/tool":                   "tool",
		"ripgrep":                       "ripgrep",
		"npm:prettier":                  "prettier",
		"desktop":                       "",
	} {
		if got := nameWord(id); got != want {
			t.Errorf("nameWord(%q) = %q, want %q", id, got, want)
		}
	}
}
