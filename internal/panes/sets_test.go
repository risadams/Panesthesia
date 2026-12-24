package panes

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func namesOf(all []Set) string {
	names := []string{}
	for _, set := range all {
		names = append(names, set.Name)
	}
	return strings.Join(names, ", ")
}

func TestSetsAreKeptByName(t *testing.T) {
	s := NewService(nil, t.TempDir(), Tell{})
	if all, err := s.Sets(); err != nil || all == nil || len(all) != 0 {
		t.Fatalf("at first there are %v, %v", all, err)
	}
	for _, name := range []string{"shop", "  Blog \t posts "} {
		if _, err := s.SaveSet(name, name == "shop", true); err != nil {
			t.Fatal(err)
		}
	}
	s.panes = []Pane{{ID: 9, Width: 500, Height: 600, Touch: true}}
	all, err := s.SaveSet("SHOP", false, false) // The same, however it is written.
	if err != nil || namesOf(all) != "Blog posts, SHOP" {
		t.Fatalf("%s, %v", namesOf(all), err)
	}
	want := Set{Name: "SHOP", Panes: []Pane{{ID: 1, Width: 500, Height: 600, Touch: true}}}
	if !reflect.DeepEqual(all[1], want) {
		t.Errorf("got %+v", all[1])
	}
	if _, err := s.RenameSet("shop", "blog POSTS"); err == nil || !strings.Contains(err.Error(), "Blog posts") {
		t.Errorf("two have one name: %v", err)
	}
	if all, err = s.RenameSet("shop", "A shop"); err != nil || namesOf(all) != "A shop, Blog posts" {
		t.Errorf("%s, %v", namesOf(all), err)
	}
	if again, err := NewService(nil, filepath.Dir(s.sets.path), Tell{}).Sets(); err != nil || !reflect.DeepEqual(again, all) {
		t.Errorf("the next launch has %+v, %v", again, err)
	}
	if all, err = s.RemoveSet("a SHOP"); err != nil || namesOf(all) != "Blog posts" {
		t.Errorf("%s, %v", namesOf(all), err)
	}
	for _, name := range []string{"", "  ", strings.Repeat("x", 61), "a\u202eb"} {
		if _, err := s.SaveSet(name, false, false); err == nil {
			t.Errorf("%q is a name", name)
		}
	}
	s.panes = nil
	if _, err := s.SaveSet("none", false, false); err == nil {
		t.Error("nothing was saved as a set")
	}

	// What can't be read isn't lost by saving another.
	if err := os.WriteFile(s.sets.path, []byte(`{"sets":[{`), 0o600); err != nil {
		t.Fatal(err)
	}
	s.panes = slices.Clone(reference)
	if _, err := s.SaveSet("more", false, false); err == nil {
		t.Error("a file that can't be read was written over")
	}
	if left, _ := os.ReadFile(s.sets.path); string(left) != `{"sets":[{` {
		t.Errorf("the file is now %s", left)
	}
	// What makes no sense in it is left out.
	if err := os.WriteFile(s.sets.path, []byte(`{"sets":[{"name":"ok","address":"file:///x","panes":[{"width":500,"height":600},{"width":1}]},{"name":"empty"},{"name":"OK","panes":[{"width":500,"height":600}]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if all, err := s.Sets(); err != nil || !reflect.DeepEqual(all, []Set{{Name: "ok", Panes: []Pane{{ID: 1, Width: 500, Height: 600}}}}) {
		t.Errorf("got %+v, %v", all, err)
	}
}

func TestUsingASet(t *testing.T) {
	ctx, s, site := running(t)
	s.sets.path = filepath.Join(t.TempDir(), "sets.json")
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if _, err := s.SaveSet("all", true, true); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{2, 3, 4, 6} {
		if err := s.Remove(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SaveSet("two", false, false); err != nil {
		t.Fatal(err)
	}
	sizes := func(panes []Pane) []Pane {
		panes = slices.Clone(panes)
		for i := range panes {
			panes[i].ID = i + 1
		}
		return panes
	}
	if _, err := s.Open(ctx, site+"/layout"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if err := s.Focus(ctx, 5, 700, 700); err != nil {
		t.Fatal(err)
	}

	// With more panes than there are, and its own page.
	panes, err := s.UseSet(ctx, "ALL")
	if err != nil || !slices.Equal(sizes(panes), reference) {
		t.Fatalf("%v, %v", panes, err)
	}
	s.Settle(ctx)
	for _, pane := range panes {
		ready(ctx, t, s, pane.ID, "/text")
	}

	// With fewer, and no page of its own, so that the pages stay as they are.
	ask(ctx, t, s, panes[0].ID, "window.stayed = true")
	fewer, err := s.UseSet(ctx, "two")
	if err != nil || !slices.Equal(sizes(fewer), []Pane{{ID: 1, Width: reference[0].Width, Height: reference[0].Height, Touch: reference[0].Touch, Agent: reference[0].Agent}, func() Pane { pane := reference[4]; pane.ID = 2; return pane }()}) {
		t.Fatalf("%v, %v", fewer, err)
	}
	if got := ask(ctx, t, s, fewer[0].ID, "String(window.stayed) + location.pathname"); got != `"true/text"` {
		t.Errorf("the first pane is at %s", got)
	}
	if _, err := s.UseSet(ctx, "three"); err == nil {
		t.Error("there is no set called three")
	}
}
