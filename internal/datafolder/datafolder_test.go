package datafolder

import (
	"path/filepath"
	"testing"

	"github.com/risadams/panesthesia/internal/about"
)

func TestTheFolderIsNamedForTheApp(t *testing.T) {
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(path) || filepath.Base(path) != about.Identifier {
		t.Errorf("got %s", path)
	}
}
