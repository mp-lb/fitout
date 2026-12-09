package kinds

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mp-lb/fitout/internal/paths"
)

func TestOwnsOfExpandsParamsAndHome(t *testing.T) {
	k := &Script{Def: Def{Owns: Owns{
		Safe: []string{"~/.cache/{tool}", "/var/lib/{missing}"},
		Data: []string{"~/.config/x"},
	}}}
	got := OwnsOf(k, map[string]string{"tool": "go"}, Owns{})
	want := Owns{
		Safe: []string{filepath.Join(paths.Home(), ".cache/go")},
		Data: []string{filepath.Join(paths.Home(), ".config/x")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestIsOneWay(t *testing.T) {
	if IsOneWay(&Script{}) || !IsOneWay(&Script{Def: Def{OneWay: true}}) {
		t.Fatal("IsOneWay doesn't follow kind.yaml")
	}
}
