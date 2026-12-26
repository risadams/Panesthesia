package panes

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestASetIsPassedOnAsAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "given.json")
	named := ""
	mine := NewService(nil, t.TempDir(), Tell{Save: func(name string) (string, error) { named = name; return file, nil }})
	set := Set{Name: "Shop: a/b", Row: true, Address: "https://shop.example/secret", Panes: []Pane{{ID: 1, Width: 500, Height: 600, Touch: true}, {ID: 2, Width: 900, Height: 700, Language: "ar", Own: "staging.shop.example", Stays: true, Session: "Anna"}}}
	if err := writeWhole(mine.sets.path, keptSets{[]Set{set}}); err != nil {
		t.Fatal(err)
	}
	if did, err := mine.PassSet("shop: A/B"); err != nil || !did {
		t.Fatalf("%v, %v", did, err)
	}
	if named != "Shop- a-b.json" {
		t.Errorf("the file is offered as %q", named)
	}
	written, _ := os.ReadFile(file)
	for _, own := range []string{"shop.example", "stays", "Anna"} {
		if strings.Contains(string(written), own) {
			t.Errorf("%s is in the file: %s", own, written)
		}
	}
	if _, err := mine.PassSet("none"); err == nil {
		t.Error("a set that isn't there was saved")
	}

	yours := NewService(nil, t.TempDir(), Tell{ChooseFile: func() (string, error) { return file, nil }})
	set = toPass(set)
	for _, name := range []string{"Shop: a/b", "Shop: a/b 2"} { // The second time its name is taken.
		set.Name = name
		got, err := yours.TakeSets()
		if err != nil || !reflect.DeepEqual(got.Added, []string{name}) || !reflect.DeepEqual(got.Sets[len(got.Sets)-1], set) {
			t.Fatalf("%+v, %v", got, err)
		}
	}
	if kept, err := yours.Sets(); err != nil || len(kept) != 2 {
		t.Errorf("%+v, %v", kept, err)
	}
}

func TestAFileFromElsewhereIsChecked(t *testing.T) {
	file := filepath.Join(t.TempDir(), "given.json")
	s := NewService(nil, t.TempDir(), Tell{ChooseFile: func() (string, error) { return file, nil }})
	take := func(text string) (Passed, error) {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return s.TakeSets()
	}
	for _, text := range []string{
		"", "no", "[]", "{}", `{"sets":[]}`, `{"sets":[{"name":"empty"}]}`, `{"sets":3}`,
		`{"sets":[{"name":"wide","panes":[{"width":99999,"height":600}]}]}`,
		`{"sets":[{"name":"a\u202eb","panes":[{"width":500,"height":600}]}]}`,
		strings.Repeat(" ", largestSets) + `{"sets":[{"name":"far in","panes":[{"width":500,"height":600}]}]}`,
	} {
		if got, err := take(text); err == nil {
			t.Errorf("%.60q gave %+v", text, got)
		}
	}
	if kept, err := s.Sets(); err != nil || len(kept) != 0 {
		t.Errorf("%+v, %v", kept, err)
	}
	got, err := take(`{"sets":[{"name":"ok","address":"https://elsewhere.example/","panes":[{"id":7,"width":500,"height":600,"own":"elsewhere.example","stays":true,"session":"Bert"},{"width":1,"height":1}]}]}`)
	if err != nil || !reflect.DeepEqual(got.Sets, []Set{{Name: "ok", Panes: []Pane{{ID: 1, Width: 500, Height: 600}}}}) {
		t.Errorf("%+v, %v", got, err)
	}
	many := make([]Set, mostSets)
	for i := range many {
		many[i] = Set{Name: strings.Repeat("x", i/50+1) + string(rune('a'+i%26)) + string(rune('a'+i/26)), Panes: []Pane{{Width: 500, Height: 600}}}
	}
	if err := writeWhole(file, keptSets{many}); err != nil {
		t.Fatal(err)
	}
	if got, err := s.TakeSets(); err == nil || len(got.Added) > 0 {
		t.Errorf("%d were added, %v", len(got.Added), err)
	}
	s.tell.ChooseFile = func() (string, error) { return "", nil }
	if got, err := s.TakeSets(); err != nil || len(got.Added) > 0 {
		t.Errorf("without a file there are %+v, %v", got, err)
	}
}

func TestANameThatIsTakenGetsANumber(t *testing.T) {
	long := strings.Repeat("x", longName-3) + " yz"
	all := []Set{{Name: "a"}, {Name: "A 2"}, {Name: long}}
	for name, want := range map[string]string{"b": "b", "A": "A 3", long: strings.Repeat("x", longName-3) + " 2"} {
		got := freeName(all, name)
		if again, err := setName(got); got != want || err != nil || again != got {
			t.Errorf("%q is %q, %v", name, got, err)
		}
	}
}
