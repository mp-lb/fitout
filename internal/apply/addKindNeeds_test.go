package apply

import (
	"strings"
	"testing"

	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/manifest"
)

type needsKind struct {
	kinds.Kind
	needs []string
}

func (k needsKind) Name() string    { return "mise-tool" }
func (k needsKind) Needs() []string { return k.needs }

func TestAddKindNeeds(t *testing.T) {
	ofKind := map[string][]string{"mise": {"mise"}, "mise-tool": {"gh", "node"}}

	l := &manifest.Layer{ID: "gh", Needs: []string{"node"}}
	if err := addKindNeeds(l, needsKind{needs: []string{"mise"}}, ofKind); err != nil {
		t.Fatal(err)
	}
	if strings.Join(l.Needs, ",") != "node,mise" {
		t.Fatalf("needs = %v, want node,mise", l.Needs)
	}
	// Adding again changes nothing.
	_ = addKindNeeds(l, needsKind{needs: []string{"mise"}}, ofKind)
	if len(l.Needs) != 2 {
		t.Fatalf("needs = %v, want no duplicates", l.Needs)
	}

	err := addKindNeeds(&manifest.Layer{ID: "x"}, needsKind{needs: []string{"npm-prefix"}}, ofKind)
	if err == nil || !strings.Contains(err.Error(), "needs a layer of kind npm-prefix") {
		t.Fatalf("err = %v, want a missing-kind error", err)
	}
}
