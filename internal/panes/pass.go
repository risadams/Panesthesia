package panes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
)

// Passed is what came of opening a file of sets.
type Passed struct {
	Sets  []Set    `json:"sets"`  // Every set there is now.
	Added []string `json:"added"` // The names of those from the file, as they are here.
}

// largestSets is more than a hundred sets of fifty panes take.
const largestSets = 4 << 20

var errNoSets = errors.New("there is no set of panes in that file")

// PassSet saves a set to a file for someone else, where the user says. It says whether it did. The
// addresses that are saved with the set stay here, and so do the names of sign-ins.
func (s *Service) PassSet(name string) (bool, error) {
	all, err := s.Sets()
	if err != nil {
		return false, err
	}
	at := indexOf(all, name)
	if at < 0 {
		return false, errNoSet
	}
	set := toPass(all[at])
	to, err := s.tell.Save(nameForFile(set.Name, "Set") + ".json")
	if err != nil || to == "" {
		return false, err
	}
	text, err := json.MarshalIndent(keptSets{[]Set{set}}, "", "  ")
	if err != nil {
		return false, err
	}
	return true, os.WriteFile(to, append(text, '\n'), 0o644) //nolint:gosec // It is for others to read.
}

// TakeSets asks for a file, and adds the sets in it to those there are. What makes no sense in it is
// left out, and so is what toPass leaves out: nobody here chose to open those addresses. A set whose name is taken gets
// another. Nothing is added if no file was chosen.
func (s *Service) TakeSets() (Passed, error) {
	from, err := s.tell.ChooseFile()
	if err != nil || from == "" {
		return Passed{}, err
	}
	written, err := readSome(from, largestSets)
	if err != nil {
		return Passed{}, err
	}
	var were keptSets
	if json.Unmarshal(written, &were) != nil {
		return Passed{}, errNoSets
	}
	come := sound(were.Sets)
	if len(come) == 0 {
		return Passed{}, errNoSets
	}
	passed := Passed{Added: []string{}}
	passed.Sets, err = s.changeSets(func(all []Set) ([]Set, error) {
		if len(all)+len(come) > mostSets {
			return nil, fmt.Errorf("there can be %d sets at most, and %d are in that file. Remove some first", mostSets, len(come))
		}
		for _, set := range come {
			set = toPass(set)
			set.Name = freeName(all, set.Name)
			all = append(all, set)
			passed.Added = append(passed.Added, set.Name)
		}
		return all, nil
	})
	return passed, err
}

// toPass returns a set as it goes to someone else or comes from them: without the address it is saved with, and
// without the sites that its panes keep to and what their sign-ins are called.
func toPass(set Set) Set {
	set.Address = ""
	set.Panes = slices.Clone(set.Panes)
	for i := range set.Panes {
		set.Panes[i].Own, set.Panes[i].Stays, set.Panes[i].Session = "", false, ""
	}
	return set
}

// readSome reads a file that isn't larger than it should be.
func readSome(path string, most int64) ([]byte, error) {
	file, err := os.Open(path) //nolint:gosec // The user chose it.
	if err != nil {
		return nil, err
	}
	defer file.Close() //nolint:errcheck // It was only read.
	written, err := io.ReadAll(io.LimitReader(file, most+1))
	if err == nil && int64(len(written)) > most {
		err = errors.New("that file is too large to be a set of panes")
	}
	return written, err
}

// freeName returns the name, or if a set has it, that with the first number that makes it another.
func freeName(all []Set, name string) string {
	free := name
	for again := 2; indexOf(all, free) >= 0; again++ {
		number := fmt.Sprintf(" %d", again)
		runes := []rune(name)
		free = strings.TrimSpace(string(runes[:min(len(runes), longName-len(number))])) + number
	}
	return free
}

// nameForFile makes a name that every system takes for a file's, or another if nothing is left of it.
func nameForFile(from, other string) string {
	name := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" .-_", r) {
			return r
		}
		return '-'
	}, from)
	if name = strings.Trim(name, " .-"); name == "" {
		return other
	}
	return name
}
