package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// Set is panes that were given a name, to be had again.
type Set struct {
	Name    string `json:"name"`
	Panes   []Pane `json:"panes"`          // Numbered from 1, whatever they were.
	Row     bool   `json:"row"`            // Whether they are in one row.
	Free    bool   `json:"free,omitempty"` // Whether each is where it was put, which its Spot says.
	Address string `json:"address"`        // What was open in them, if that was to be saved as well.
}

// sets is the file that holds them. It is read each time, so that what someone writes in it counts.
type sets struct {
	path string
	mu   sync.Mutex // Held from reading it until it is written.
}

type keptSets struct {
	Sets []Set `json:"sets"`
}

const (
	mostSets  = 100
	mostPanes = 50
	longName  = 60
)

var errNoSet = errors.New("there is no set with that name")

func (k *sets) read() ([]Set, error) {
	written, err := os.ReadFile(k.path)
	if errors.Is(err, fs.ErrNotExist) {
		return []Set{}, nil
	}
	if err != nil {
		return nil, err
	}
	var were keptSets
	if err := json.Unmarshal(written, &were); err != nil {
		// Writing it anew would lose whatever is in it.
		return nil, fmt.Errorf("the saved sets can't be read. Mend or remove %s, then try again", k.path)
	}
	return sound(were.Sets), nil
}

// sound returns those of the sets that make sense, with what makes none left out of them.
func sound(were []Set) []Set {
	found := []Set{}
	for _, set := range were {
		panes := []Pane{}
		for _, pane := range set.Panes {
			if pane.check() == nil && len(panes) < mostPanes {
				pane.ID = len(panes) + 1
				panes = append(panes, pane)
			}
		}
		if set.Address != "" {
			if full, err := address(set.Address); err != nil || full != set.Address {
				set.Address = ""
			}
		}
		if name, err := setName(set.Name); err == nil && name == set.Name && len(panes) > 0 && indexOf(found, name) < 0 {
			set.Panes = panes
			found = append(found, set)
		}
	}
	return found
}

func setName(typed string) (string, error) {
	name := strings.Join(strings.Fields(typed), " ")
	if name == "" {
		return "", errors.New("a set needs a name")
	}
	if len([]rune(name)) > longName {
		return "", fmt.Errorf("a name can have %d letters at most", longName)
	}
	if strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return "", errors.New("that name has something in it that doesn't show")
	}
	return name, nil
}

// indexOf finds a set, whichever way its name is written.
func indexOf(all []Set, name string) int {
	return slices.IndexFunc(all, func(set Set) bool { return strings.EqualFold(set.Name, name) })
}

// Sets returns the sets that were saved, by name.
func (s *Service) Sets() ([]Set, error) {
	s.sets.mu.Lock()
	defer s.sets.mu.Unlock()
	return s.sets.read()
}

// SaveSet gives the panes a name, as they are now, and returns every set. One that has the name
// already is replaced. The layout is "row" or "free", or empty if they are wrapped. The address of the page
// that is open is only saved with them if that is wanted.
func (s *Service) SaveSet(name, layout string, page bool) ([]Set, error) {
	name, err := setName(name)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	set := Set{Name: name, Panes: slices.Clone(s.panes), Row: layout == "row", Free: layout == "free"}
	s.mu.Unlock()
	if len(set.Panes) == 0 {
		return nil, errors.New("there are no panes to save")
	}
	if len(set.Panes) > mostPanes {
		return nil, fmt.Errorf("a set can have %d panes at most", mostPanes)
	}
	for i := range set.Panes {
		set.Panes[i].ID = i + 1
	}
	if page {
		if at := s.common(); web(at) != nil {
			set.Address = at
		}
	}
	return s.changeSets(func(all []Set) ([]Set, error) {
		if at := indexOf(all, name); at >= 0 {
			all[at] = set
			return all, nil
		}
		if len(all) >= mostSets {
			return nil, fmt.Errorf("there can be %d sets at most. Remove one first", mostSets)
		}
		return append(all, set), nil
	})
}

// RenameSet gives a set another name, and returns every set.
func (s *Service) RenameSet(from, to string) ([]Set, error) {
	to, err := setName(to)
	if err != nil {
		return nil, err
	}
	all, err := s.changeSets(func(all []Set) ([]Set, error) {
		at := indexOf(all, from)
		if at < 0 {
			return nil, errNoSet
		}
		if other := indexOf(all, to); other >= 0 && other != at {
			return nil, fmt.Errorf("there is a set called %s already", all[other].Name)
		}
		all[at].Name = to
		return all, nil
	})
	if err == nil {
		s.setIsNow(from, to)
	}
	return all, err
}

// RemoveSet forgets a set, and returns those that are left. The panes stay as they are.
func (s *Service) RemoveSet(name string) ([]Set, error) {
	all, err := s.changeSets(func(all []Set) ([]Set, error) {
		return slices.DeleteFunc(all, func(set Set) bool { return strings.EqualFold(set.Name, name) }), nil
	})
	if err == nil {
		s.setIsNow(name, "")
	}
	return all, err
}

func (s *Service) changeSets(how func([]Set) ([]Set, error)) ([]Set, error) {
	s.sets.mu.Lock()
	defer s.sets.mu.Unlock()
	all, err := s.sets.read()
	if err == nil {
		all, err = how(all)
	}
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(all, func(one, other Set) int {
		return strings.Compare(strings.ToLower(one.Name), strings.ToLower(other.Name))
	})
	if err := writeWhole(s.sets.path, keptSets{all}); err != nil {
		return nil, err
	}
	return all, nil
}

// UseSet has the panes be those of a set, and opens its page if it has one. It returns the panes. Those
// that are there already are changed rather than closed, so that their pages stay as they are.
func (s *Service) UseSet(ctx context.Context, name string) ([]Pane, error) {
	all, err := s.Sets()
	if err != nil {
		return nil, err
	}
	at := indexOf(all, name)
	if at < 0 {
		return nil, errNoSet
	}
	set := all[at]
	if err := s.Focus(ctx, 0, 0, 0); err != nil { // Every pane has to be awake for it.
		return nil, err
	}
	s.mu.Lock()
	before := slices.Clone(s.panes)
	s.mu.Unlock()
	for i, pane := range set.Panes {
		if i < len(before) {
			pane.ID = before[i].ID
			err = s.Change(ctx, pane)
		} else {
			_, err = s.Add(ctx, pane)
		}
		if err != nil {
			break
		}
	}
	if err == nil && len(before) > len(set.Panes) {
		for _, pane := range before[len(set.Panes):] {
			err = errors.Join(err, s.Remove(ctx, pane.ID))
		}
	}
	if err == nil && set.Address != "" {
		_, err = s.Open(ctx, set.Address)
	}
	s.mu.Lock()
	now := slices.Clone(s.panes)
	s.mu.Unlock()
	return now, err
}
