package chromium

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func program(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTheFirstBrowserThatIsThereIsUsed(t *testing.T) {
	edge := program(t, "edge")
	got, err := firstOf([]Installed{
		{"Chrome", filepath.Join(t.TempDir(), "chrome")},
		{"Chrome", "a-command-nobody-has"},
		{"Edge", edge},
		{"Edge", program(t, "another")},
	})
	if err != nil || got != (Installed{"Edge", edge}) {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestNoBrowserSaysSo(t *testing.T) {
	if _, err := firstOf([]Installed{{"Chrome", filepath.Join(t.TempDir(), "chrome")}}); !errors.Is(err, ErrNoBrowser) {
		t.Errorf("got %v, want ErrNoBrowser", err)
	}
}

func TestANamedBrowserHasToBeAProgram(t *testing.T) {
	path := program(t, "mine")
	if got, err := At(path); err != nil || got.Path != path {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := At(t.TempDir()); err == nil {
		t.Error("a folder was taken for a browser")
	}
}
