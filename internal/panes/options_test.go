package panes

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/risadams/panesthesia/internal/chromium"
)

func TestOptionsAreChosen(t *testing.T) {
	folder := t.TempDir()
	s := NewService(nil, folder, Tell{})
	fresh := Options{Start: "left", Devices: []Device{}}
	if got := s.Options(); !reflect.DeepEqual(got, fresh) {
		t.Errorf("a new app has %+v", got)
	}
	want := Options{Start: "panes", Browser: "Edge", Devices: []Device{{"Till", 1024, 600, true}, {"Sign", 1080, 1920, false}}}
	asked := want
	asked.Set, asked.Devices = "Phones", slices.Clone(want.Devices)
	asked.Devices[0].Name = "  Till "
	if got, err := s.Choose(asked); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
	for problem, wrong := range map[string]Options{
		"can't start":           {Start: "sideways"},
		"only be Chrome":        {Start: "left", Browser: "Netscape"},
		"no set with that name": {Start: "set", Set: "Tablets"},
		"a size needs a name":   {Start: "left", Devices: []Device{{" ", 500, 500, false}}},
		"called till already":   {Start: "left", Devices: []Device{{"Till", 500, 500, false}, {"till", 600, 500, false}}},
		"pixels each way":       {Start: "left", Devices: []Device{{"Dot", 5, 5, false}}},
		"at most":               {Start: "left", Devices: make([]Device, mostDevices+1)},
	} {
		if got, err := s.Choose(wrong); err == nil || !strings.Contains(err.Error(), problem) || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, %v", problem, got, err)
		}
	}
	if got := NewService(nil, folder, Tell{}).Options(); !reflect.DeepEqual(got, want) {
		t.Errorf("the next launch has %+v", got)
	}
	for _, written := range []string{`{"start":"sid`, `{"start":"sideways"}`, `[]`, ``} {
		if err := os.WriteFile(filepath.Join(folder, "options.json"), []byte(written), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := NewService(nil, folder, Tell{}).Options(); !reflect.DeepEqual(got, fresh) {
			t.Errorf("%s gives %+v", written, got)
		}
	}
}

func TestWhatALaunchBeginsWith(t *testing.T) {
	folder := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("panes.json", `{"panes":[{"width":500,"height":600}],"address":"http://localhost/left","folder":"C:\\site"}`)
	write("sets.json", `{"sets":[{"name":"Phones","panes":[{"width":390,"height":844},{"width":430,"height":932}],"address":"http://localhost/set"},{"name":"Bare","panes":[{"width":700,"height":800}]}]}`)
	launch := func(options string) *Service {
		write("options.json", options)
		return NewService(nil, folder, Tell{})
	}
	for _, want := range []struct {
		options                  string
		widths                   []int
		address, folder, missing string
	}{
		{`{"start":"left"}`, []int{500}, "http://localhost/left", `C:\site`, ""},
		{`{"start":"panes"}`, []int{500}, "", "", ""},
		{`{"start":"set","set":"phones"}`, []int{390, 430}, "http://localhost/set", "", ""},
		{`{"start":"set","set":"Bare"}`, []int{700}, "", "", ""},
		{`{"start":"set","set":"Gone"}`, []int{500}, "http://localhost/left", `C:\site`, "Gone"},
	} {
		s := launch(want.options)
		var widths []int
		for _, pane := range s.panes {
			widths = append(widths, pane.Width)
		}
		if !slices.Equal(widths, want.widths) || s.last != len(widths) || s.kept.address != want.address || s.kept.folder != want.folder || s.kept.missing != want.missing {
			t.Errorf("%s gives %v, %q, %q, %q", want.options, widths, s.kept.address, s.kept.folder, s.kept.missing)
		}
	}
	if _, err := func() (string, error) {
		s := launch(`{"start":"set","set":"Gone"}`)
		s.kept.address, s.kept.folder = "", ""
		return s.Resume(t.Context())
	}(); err == nil || !strings.Contains(err.Error(), "the set Gone") {
		t.Errorf("of a set that is gone, it says %v", err)
	}

	// The set may have another name by then, or be gone.
	s := launch(`{"start":"set","set":"Phones"}`)
	if _, err := s.RenameSet("phones", "Handsets"); err != nil || s.Options().Set != "Handsets" {
		t.Errorf("it starts with %+v, %v", s.Options(), err)
	}
	if _, err := s.RemoveSet("Bare"); err != nil || s.Options().Start != "set" {
		t.Errorf("it starts with %+v, %v", s.Options(), err)
	}
	if _, err := s.RemoveSet("Handsets"); err != nil || s.Options().Start != "left" || s.Options().Set != "" {
		t.Errorf("it starts with %+v, %v", s.Options(), err)
	}
}

func TestTheBrowserThatWasChosenIsUsed(t *testing.T) {
	s := NewService(chromium.Find, t.TempDir(), Tell{})
	for _, name := range s.Browsers() {
		if _, err := s.Choose(Options{Start: "left", Browser: name}); err != nil {
			t.Fatal(err)
		}
		installed, profile, err := s.browserToUse()
		if err != nil || installed.Name != name || strings.HasSuffix(profile, "-edge") != (name == "Edge") {
			t.Errorf("for %s: %+v in %s, %v", name, installed, profile, err)
		}
	}
}
