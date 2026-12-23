package chromium

import (
	"os"
	"path/filepath"
)

// candidates lists where Chrome and Edge install themselves, for the whole computer and for
// one person, in the order they are preferred.
func candidates() []Installed {
	roots := []string{"/"}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, home)
	}
	var found []Installed
	for _, browser := range []struct{ name, file string }{
		{"Chrome", "Applications/Google Chrome.app/Contents/MacOS/Google Chrome"},
		{"Edge", "Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"},
	} {
		for _, root := range roots {
			found = append(found, Installed{browser.name, filepath.Join(root, browser.file)})
		}
	}
	return found
}
