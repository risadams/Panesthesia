package chromium

import (
	"os"
	"path/filepath"
)

// candidates lists where Chrome and Edge install themselves, for the whole computer and for
// one person, in the order they are preferred.
func candidates() []Installed {
	var found []Installed
	for _, browser := range []struct{ name, file string }{
		{"Chrome", `Google\Chrome\Application\chrome.exe`},
		{"Edge", `Microsoft\Edge\Application\msedge.exe`},
	} {
		for _, folder := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
			if root := os.Getenv(folder); root != "" {
				found = append(found, Installed{browser.name, filepath.Join(root, browser.file)})
			}
		}
	}
	return found
}
