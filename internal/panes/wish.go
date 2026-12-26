package panes

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
)

// Scheme begins a link that this app opens, once an installer has said so to the system.
const Scheme = "panesthesia"

// Wish is a page that something outside the window wants open: a command line, or a link.
type Wish struct {
	ID      int    `json:"id"`      // None is 0.
	Address string `json:"address"` // Or a folder.
	Ask     bool   `json:"ask"`     // Whether it only opens if the user says so.
}

// wishes holds the latest one until it is granted or not.
type wishes struct {
	mu    sync.Mutex
	last  int
	now   Wish
	wrong error // Why it can't be opened, which is told in place of opening it.
}

const longestLink = 8000

var errLink = errors.New("that link doesn't say which page to open")

// Wants takes the arguments of a command line, given in a folder, or a link from the system. The
// window is told, and asks for it once it is ready to.
//
//wails:ignore
func (s *Service) Wants(arguments []string, in string) {
	wish, wrong := wishOf(arguments, in)
	if wish.Address == "" && wrong == nil {
		return
	}
	s.wishes.mu.Lock()
	s.wishes.last++
	wish.ID = s.wishes.last
	s.wishes.now, s.wishes.wrong = wish, wrong
	s.wishes.mu.Unlock()
	s.tell.Wished()
}

// wishOf says what the arguments ask for. Anyone can make a link, so whatever comes with one is
// ignored: a browser may have been talked into adding it.
func wishOf(arguments []string, in string) (Wish, error) {
	for _, argument := range arguments {
		if len(argument) > len(Scheme) && strings.EqualFold(argument[:len(Scheme)+1], Scheme+":") {
			to, err := linked(argument)
			if err != nil {
				return Wish{}, err
			}
			return Wish{Address: to.String(), Ask: !here(to.Hostname())}, nil
		}
	}
	for _, argument := range arguments {
		if argument == "" || strings.HasPrefix(argument, "-") {
			continue
		}
		return Wish{Address: found(argument, in)}, nil
	}
	return Wish{}, nil
}

// linked returns the web address in a link such as panesthesia://open?url=http%3A%2F%2Flocalhost%3A5173.
func linked(link string) (*url.URL, error) {
	if len(link) > longestLink {
		return nil, errLink
	}
	parsed, err := url.Parse(link)
	if err != nil || parsed.Host != "open" || strings.Trim(parsed.Path, "/") != "" {
		return nil, errLink
	}
	given, err := url.ParseQuery(parsed.RawQuery)
	if err != nil || len(given["url"]) != 1 {
		return nil, errLink
	}
	full, err := address(given["url"][0])
	if err != nil {
		return nil, errLink
	}
	to := web(full)
	if to == nil || strings.ContainsFunc(to.Host, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return nil, errLink
	}
	to.User = nil // It would only be there to look like another site, or to sign someone in.
	return to, nil
}

// here says whether a host can only be this computer.
func here(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	ip := net.ParseIP(host)
	return host == "localhost" || strings.HasSuffix(host, ".localhost") || ip != nil && ip.IsLoopback()
}

// found returns the whole path of an argument that is a folder or a file in the one that the command
// was given in, or the argument.
func found(argument, in string) string {
	if strings.Contains(argument, "://") {
		return argument
	}
	path := argument
	if !filepath.IsAbs(path) {
		path = filepath.Join(in, path)
	}
	// One that begins with a dot can only be meant as a path, and is told to be missing if it is.
	if _, err := os.Stat(path); filepath.IsAbs(path) && (err == nil || strings.HasPrefix(argument, ".")) {
		return path
	}
	return argument
}

// Wished returns what is waiting to be opened, or none.
func (s *Service) Wished() Wish {
	s.wishes.mu.Lock()
	defer s.wishes.mu.Unlock()
	return s.wishes.now
}

// Grant opens what was wished for, or forgets it, and returns its address in full. It returns nothing
// if there is a newer one, or it was answered already.
func (s *Service) Grant(ctx context.Context, id int, yes bool) (string, error) {
	s.wishes.mu.Lock()
	wish, wrong := s.wishes.now, s.wishes.wrong
	if id == 0 || wish.ID != id {
		s.wishes.mu.Unlock()
		return "", nil
	}
	s.wishes.now, s.wishes.wrong = Wish{}, nil
	s.wishes.mu.Unlock()
	if wrong != nil || !yes {
		return "", wrong
	}
	return s.Open(ctx, wish.Address)
}
