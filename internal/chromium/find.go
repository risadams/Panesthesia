package chromium

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

// ErrNoBrowser means there is no Chrome and no Edge where either is usually installed.
var ErrNoBrowser = errors.New("no Chrome or Edge was found on this computer")

// Installed is a browser on this computer.
type Installed struct {
	Name string // What people call it: "Chrome" or "Edge".
	Path string // Its program file.
}

// Find returns the browser to use: Chrome, or Edge when there is no Chrome.
func Find() (Installed, error) {
	return firstOf(candidates())
}

// All returns one of each browser that is on this computer, in the order that Find prefers them.
func All() []Installed {
	return allOf(candidates())
}

func allOf(candidates []Installed) []Installed {
	var found []Installed
	for _, candidate := range candidates {
		if slices.ContainsFunc(found, func(other Installed) bool { return other.Name == candidate.Name }) {
			continue
		}
		if installed, err := firstOf([]Installed{candidate}); err == nil {
			found = append(found, installed)
		}
	}
	return found
}

// At returns the browser whose program file is at path, for someone who has named their own.
func At(path string) (Installed, error) {
	if !isProgram(path) {
		return Installed{}, fmt.Errorf("there is no program at %s", path)
	}
	return Installed{Name: filepath.Base(path), Path: path}, nil
}

// firstOf returns the first candidate that is there. One given as a bare name is looked up on
// the PATH.
func firstOf(candidates []Installed) (Installed, error) {
	for _, candidate := range candidates {
		if filepath.Base(candidate.Path) == candidate.Path {
			if path, err := exec.LookPath(candidate.Path); err == nil {
				return Installed{candidate.Name, path}, nil
			}
			continue
		}
		if isProgram(candidate.Path) {
			return candidate, nil
		}
	}
	return Installed{}, ErrNoBrowser
}

func isProgram(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
