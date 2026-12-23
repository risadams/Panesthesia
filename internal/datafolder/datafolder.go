// Package datafolder says where Panesthesia keeps its files on this computer.
package datafolder

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/risadams/panesthesia/internal/about"
)

// Path returns the app's own folder. It may not exist yet.
//
// On Windows it is under the local application data, not the roaming kind that some networks
// copy between computers: a browser profile is large, and is of no use anywhere else.
func Path() (string, error) {
	base, err := base()
	if err != nil {
		return "", fmt.Errorf("finding the data folder: %w", err)
	}
	return filepath.Join(base, about.Identifier), nil
}

func base() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return os.UserCacheDir() // %LocalAppData%.
	case "darwin":
		return os.UserConfigDir() // ~/Library/Application Support.
	}
	if folder := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(folder) {
		return folder, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".local", "share"), err
}
