package selection

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestResolveSplitsChosenAndUnseen(t *testing.T) {
	saved := &Selection{Chosen: []string{"a", "gone"}, Declined: []string{"b"}}
	chosen, unseen := Resolve([]string{"a", "b", "c"}, saved)
	if !reflect.DeepEqual(chosen, []string{"a"}) || !reflect.DeepEqual(unseen, []string{"c"}) {
		t.Fatalf("chosen=%v unseen=%v", chosen, unseen)
	}
}

func TestRecordMovesAnswersAndRoundTrips(t *testing.T) {
	s := &Selection{Chosen: []string{"a"}, Declined: []string{"b"}}
	s.Record([]string{"a", "b", "c"}, []string{"b", "c"})
	path := filepath.Join(t.TempDir(), "selection.yaml")
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, ok, err := Load(path)
	if err != nil || !ok {
		t.Fatalf("load: ok=%v err=%v", ok, err)
	}
	if !reflect.DeepEqual(loaded.Chosen, []string{"b", "c"}) || !reflect.DeepEqual(loaded.Declined, []string{"a"}) {
		t.Fatalf("got %+v", loaded)
	}
}

func TestLoadMissingFile(t *testing.T) {
	s, ok, err := Load(filepath.Join(t.TempDir(), "none.yaml"))
	if err != nil || ok || s == nil {
		t.Fatalf("s=%v ok=%v err=%v", s, ok, err)
	}
}
