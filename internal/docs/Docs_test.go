package docs

import (
	"os"
	"strings"
	"testing"
)

func TestEveryTopicRenders(t *testing.T) {
	for _, topic := range append([]string{""}, Topics...) {
		text, err := Page(topic)
		if err != nil || strings.TrimSpace(text) == "" {
			t.Fatalf("topic %q: %v", topic, err)
		}
	}
	if _, err := Page("nope"); err == nil {
		t.Fatal("unknown topic should fail")
	}
}

func TestKindsListsEveryRegistryKind(t *testing.T) {
	text, err := Kinds()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("../../kinds")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() && !strings.Contains(text, "## "+e.Name()+"\n") {
			t.Errorf("kind %s missing from fitout docs kinds", e.Name())
		}
	}
}
