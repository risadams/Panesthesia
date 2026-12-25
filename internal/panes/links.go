package panes

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

// Leading is where the links of a pane's page go.
type Leading struct {
	Pane    int    `json:"pane"`
	Problem string `json:"problem"` // Why it couldn't be looked at, if it couldn't, as a Shape has it.
	Links   []Link `json:"links"`
	Left    int    `json:"left"` // How many there was no room for.
}

// Link is one place that links go to.
type Link struct {
	Address string `json:"address"`
	// "part" if it is for a part of this page that isn't there, and "address" if it is no address.
	// Neither can be followed. Empty is one that can.
	Problem string `json:"problem"`
	Layers  []int  `json:"layers"` // The numbers of its elements.
	Name    string `json:"name"`   // As an Element's, of the first.
	Text    string `json:"text"`
}

// Followed is what came of following a link.
type Followed struct {
	Status int `json:"status"` // What the server answered, or nothing.
	// Why there is no answer: "nowhere" if there is no site of that name, "certificate", "slow", or
	// "unreachable" for anything else.
	Problem string `json:"problem"`
}

const follows = 20 * time.Second

// Links returns where the links go, in every pane that is awake. Nothing is fetched for it.
func (s *Service) Links(ctx context.Context) []Leading {
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	all := map[int]Leading{}
	var mu sync.Mutex
	var each sync.WaitGroup
	for id, page := range s.awake() {
		each.Go(func() {
			got := Leading{Links: []Link{}}
			if err := page.inWorld(ctx, "links", &got); err != nil {
				got.Problem = trouble(err)
			}
			got.Pane = id
			mu.Lock()
			defer mu.Unlock()
			all[id] = got
		})
	}
	each.Wait()
	found := []Leading{}
	for _, id := range s.ids() {
		if got, there := all[id]; there {
			found = append(found, got)
		}
	}
	return found
}

// Follow has the browser ask for the page a link goes to, as a stranger would: without the cookies
// of any site, so that it can't sign anyone out or do anything in their name. Only the answer is
// waited for, and not what is in it.
func (s *Service) Follow(ctx context.Context, address string) (Followed, error) {
	if web(address) == nil {
		return Followed{}, errNotWeb
	}
	s.mu.Lock()
	stranger := s.clipboard
	s.mu.Unlock()
	if stranger == nil {
		return Followed{}, errNotRunning
	}
	limited, cancel := context.WithTimeout(ctx, follows)
	defer cancel()
	if _, status, own := s.served.ask(limited, address, 0); own && status != 0 {
		return Followed{Status: status}, nil
	}
	got, err := stranger.request(limited, address, true)
	switch {
	case ctx.Err() != nil:
		return Followed{}, ctx.Err()
	case errors.Is(err, context.DeadlineExceeded):
		return Followed{Problem: "slow"}, nil
	case err != nil:
		return Followed{}, err
	}
	stranger.enough(got)
	if got.Status != 0 {
		return Followed{Status: got.Status}, nil
	}
	problem := "unreachable"
	switch {
	case strings.Contains(got.Error, "NAME_NOT_RESOLVED"):
		problem = "nowhere"
	// It is ended by itself only over a certificate (doubt).
	case strings.Contains(got.Error, "CERT"), strings.Contains(got.Error, "SSL"), strings.Contains(got.Error, "ERR_ABORTED"):
		problem = "certificate"
	case strings.Contains(got.Error, "TIMED_OUT"):
		problem = "slow"
	}
	return Followed{Problem: problem}, nil
}
