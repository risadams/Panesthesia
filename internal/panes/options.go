package panes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Options is what someone has chosen for the app.
type Options struct {
	Start   string   `json:"start"`   // What opens: "left" is all of it as it was, "panes" is those without a page, and "set" is a set.
	Set     string   `json:"set"`     // The set's name, if it is one.
	Browser string   `json:"browser"` // "Chrome" or "Edge". Empty is whichever there is, Chrome first.
	Devices []Device `json:"devices"` // Sizes to add a pane of, beside those that everyone has.
}

// Device is a size that someone has given a name.
type Device struct {
	Name   string `json:"name"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Touch  bool   `json:"touch"`
}

const mostDevices = 50

// chosen is the file that holds the options.
type chosen struct {
	path string
	mu   sync.Mutex // Held from reading them until they are written.
	now  Options
}

// check mends what can be mended, and says what can't.
func (o *Options) check() error {
	if !slices.Contains([]string{"left", "panes", "set"}, o.Start) {
		return errors.New("the app can't start with that")
	}
	if o.Start != "set" {
		o.Set = ""
	} else if o.Set == "" {
		return errNoSet
	}
	if !slices.Contains([]string{"", "Chrome", "Edge"}, o.Browser) {
		return errors.New("the panes can only be Chrome or Edge")
	}
	if len(o.Devices) > mostDevices {
		return fmt.Errorf("there can be %d sizes of your own at most", mostDevices)
	}
	devices := []Device{}
	for _, device := range o.Devices {
		name, err := setName(device.Name)
		if err != nil {
			return errors.New(strings.Replace(err.Error(), "a set needs", "a size needs", 1))
		}
		device.Name = name
		if err := (Pane{Width: device.Width, Height: device.Height}).check(); err != nil {
			return err
		}
		if slices.ContainsFunc(devices, func(other Device) bool { return strings.EqualFold(other.Name, name) }) {
			return fmt.Errorf("there is a size called %s already", name)
		}
		devices = append(devices, device)
	}
	o.Devices = devices
	return nil
}

// read has the options be those in the file. Without one that makes sense they are as in a new app.
func (c *chosen) read() {
	c.now = Options{Start: "left", Devices: []Device{}}
	written, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	were := c.now
	if json.Unmarshal(written, &were) == nil && were.check() == nil {
		c.now = were
	}
}

// Options returns what was chosen.
func (s *Service) Options() Options {
	s.options.mu.Lock()
	defer s.options.mu.Unlock()
	now := s.options.now
	now.Devices = slices.Clone(now.Devices)
	return now
}

// Choose has the options be others, and returns them as they are then. How the app starts and which
// browser it uses count from the next launch.
func (s *Service) Choose(wanted Options) (Options, error) {
	if err := wanted.check(); err != nil {
		return s.Options(), err
	}
	if wanted.Start == "set" {
		all, err := s.Sets()
		if err != nil {
			return s.Options(), err
		}
		at := indexOf(all, wanted.Set)
		if at < 0 {
			return s.Options(), errNoSet
		}
		wanted.Set = all[at].Name
	}
	s.options.mu.Lock()
	err := writeWhole(s.options.path, wanted)
	if err == nil {
		s.options.now = wanted
	}
	s.options.mu.Unlock()
	if err != nil {
		return s.Options(), err
	}
	s.keep() // Whether the address is kept is one of them.
	return s.Options(), nil
}

// Browsers returns the names of the browsers that the panes could be.
func (s *Service) Browsers() []string {
	names := []string{}
	for _, installed := range chromium.All() {
		names = append(names, installed.Name)
	}
	return names
}

// browserToUse returns the one that was chosen, or if that isn't there any more, whichever is. Each
// has a profile of its own, because neither can read what the other has written in one.
func (s *Service) browserToUse() (installed chromium.Installed, profile string, err error) {
	installed, err = s.find()
	if wanted := s.Options().Browser; wanted != "" {
		all := chromium.All()
		if at := slices.IndexFunc(all, func(one chromium.Installed) bool { return one.Name == wanted }); at >= 0 {
			installed, err = all[at], nil
		}
	}
	profile = s.profile
	if installed.Name == "Edge" {
		profile += "-edge"
	}
	return installed, profile, err
}

// begin has the panes be those that a launch begins with.
func (s *Service) begin() {
	s.options.read()
	var were bool
	if s.panes, were = s.kept.read(); !were {
		s.panes = slices.Clone(reference)
	}
	switch now := s.options.now; now.Start {
	case "panes":
		s.kept.address, s.kept.folder = "", ""
	case "set":
		all, err := s.sets.read()
		at := indexOf(all, now.Set)
		if err != nil || at < 0 {
			s.kept.missing = now.Set
			break
		}
		s.panes, s.kept.address, s.kept.folder = all[at].Panes, all[at].Address, ""
	}
	s.last = len(s.panes)
}

// setIsNow has the app go on starting with a set that has another name now, or as it was left if
// that is empty because the set is gone.
func (s *Service) setIsNow(from, to string) {
	now := s.Options()
	if now.Start != "set" || !strings.EqualFold(now.Set, from) {
		return
	}
	now.Set = to
	if to == "" {
		now.Start = "left"
	}
	_, _ = s.Choose(now) // If it can't be written, the next launch says that the set isn't there.
}
