package panes

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Outcome is what a script would come to in a pane.
type Outcome struct {
	Pane  int    `json:"pane"`
	Value *Value `json:"value"`
	// Why there is no value: "may change" if the browser can't be sure that it changes nothing,
	// "wrong" with what is wrong in Text, or "unfinished" if it can't be read yet.
	Says string `json:"says"`
	Text string `json:"text"`
}

// Name is something that could be typed next.
type Name struct {
	Name   string  `json:"name"`
	Panes  []int   `json:"panes"`  // Those that have it, if some don't.
	Values []Named `json:"values"` // What it is in each, for the first few.
}

// Named is what a name is in one pane.
type Named struct {
	Pane  int   `json:"pane"`
	Value Value `json:"value"`
}

const (
	tryingFor = 400 * time.Millisecond // For what is only tried while someone types. The browser stops it then.
	// A slow computer stops it later. What is asked before it has stopped would wait behind it and
	// have no answer, so this waits for the browser, unless the page itself is stuck.
	waitingFor = 4 * time.Second
	mostNames  = 40
	valuedToo  = 14
	aheadGroup = "ahead" // What holds objects while they are looked at. Each lets go of its own.
	namesGroup = "names"
)

// harmless has the browser stop a script before it changes anything.
func harmless(group string) map[string]any {
	return map[string]any{"throwOnSideEffect": true, "disableBreaks": true, "silent": true, "timeout": tryingFor.Milliseconds(), "objectGroup": group}
}

var declares = regexp.MustCompile(`(?m)^\s*(const|let|class)\s`)

// Ahead works out what a script comes to in every pane that is awake, if that changes nothing there.
func (s *Service) Ahead(ctx context.Context, script string) []Outcome {
	ctx, cancel := context.WithTimeout(ctx, waitingFor)
	defer cancel()
	block := declares.MatchString(script) // What it declares would stay, unless it is in a block.
	return eachAwake(s, func(id int, p *page) (Outcome, bool) {
		answer := Outcome{Pane: id}
		defer func() { _ = p.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": aheadGroup}) }()
		var made evaluated
		var err error
		if block {
			how := harmless(aheadGroup)
			how["generatePreview"], how["includeCommandLineAPI"], how["expression"] = true, true, "{"+script+"\n;}"
			made, err = try(ctx, p.Page, how)
		} else {
			made, err = workOut(ctx, p.Page, script, harmless(aheadGroup))
		}
		switch {
		case err != nil, made.misspelt(): // It may also have taken too long, such as a loop that isn't written yet.
			answer.Says = "unfinished"
			if err != nil {
				answer.Text = err.Error()
			}
		case made.Fault != nil && made.Fault.Exception != nil && made.Fault.Exception.Class == "EvalError":
			answer.Says = "may change"
		case made.Fault != nil:
			answer.Says, answer.Text = "wrong", made.Fault.words()
		default:
			value := made.Result.value(p.Page)
			answer.Value = &value
		}
		return answer, true
	})
}

// eachAwake does something in every pane that is awake at once, and returns what it came to in the
// order of the panes.
func eachAwake[T any](s *Service, do func(int, *page) (T, bool)) []T {
	pages := s.awake()
	got := map[int]T{}
	var mu sync.Mutex
	var all sync.WaitGroup
	for id, page := range pages {
		if page.where.crashed.Load() || page.stopped.Load() {
			continue
		}
		all.Go(func() {
			if one, ok := do(id, page); ok {
				mu.Lock()
				got[id] = one
				mu.Unlock()
			}
		})
	}
	all.Wait()
	list := []T{}
	for _, id := range s.ids() {
		if one, ok := got[id]; ok {
			list = append(list, one)
		}
	}
	return list
}

// listing lists the names that an object has, and those it has from what it is made of, with whether
// each is its own. It reads none of them.
const listing = `function (part, begins) {
  const found = [], seen = new Set()
  for (let of = this, own = 1; of; of = Object.getPrototypeOf(of), own = 0) {
    const list = own && (Array.isArray(of) || ArrayBuffer.isView(of)) // It can have millions, and numbers aren't names.
    for (const name of list ? ['length'] : Object.getOwnPropertyNames(of)) {
      const at = name.toLowerCase().indexOf(part)
      if (at < 0 || (begins && at > 0) || seen.has(name)) continue
      seen.add(name)
      found.push([name, own])
      if (found.length > 5000) return found
    }
  }
  return found
}`

var wholeName = regexp.MustCompile(`^[\p{L}_$][\p{L}\p{N}_$]*$`)

type holder struct {
	page   *page
	object string // Empty for what no object has: the page's own names.
	names  map[string]bool
}

// Names returns what can follow a value, or what a page has if that is empty, for someone who has
// typed the start of it. What only some panes have is among them.
func (s *Service) Names(ctx context.Context, of, part string) []Name {
	all := []Name{}
	if of == "" && part == "" {
		return all
	}
	ctx, cancel := context.WithTimeout(ctx, waitingFor)
	defer cancel()
	low := strings.ToLower(part)
	holders := eachAwake(s, func(_ int, p *page) (holder, bool) { return p.names(ctx, of, low) })
	defer func() {
		for _, one := range holders {
			_ = one.page.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": namesGroup})
		}
	}()
	own := map[string]bool{}
	for _, one := range holders {
		for name, its := range one.names {
			own[name] = own[name] || its
		}
	}
	rank := func(name string) int {
		at := 0
		if !strings.HasPrefix(name, part) {
			at += 4
		}
		if !strings.HasPrefix(strings.ToLower(name), low) {
			at += 8
		}
		if !own[name] {
			at += 2
		}
		if strings.HasPrefix(name, "_") || name == "constructor" {
			at++
		}
		return at
	}
	names := slices.SortedFunc(maps.Keys(own), func(a, b string) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(strings.ToLower(a), strings.ToLower(b)), cmp.Compare(a, b))
	})
	names = names[:min(len(names), mostNames)]
	for _, name := range names {
		one := Name{Name: name, Panes: []int{}, Values: []Named{}}
		for _, holder := range holders {
			if _, has := holder.names[name]; has {
				one.Panes = append(one.Panes, holder.page.id)
			}
		}
		if len(one.Panes) == len(holders) {
			one.Panes = []int{}
		}
		all = append(all, one)
	}
	var mu sync.Mutex
	var every sync.WaitGroup
	for i := range all[:min(len(all), valuedToo)] {
		for _, holder := range holders {
			if _, has := holder.names[all[i].Name]; !has {
				continue
			}
			every.Go(func() {
				if value, ok := holder.look(ctx, all[i].Name); ok {
					mu.Lock()
					all[i].Values = append(all[i].Values, Named{holder.page.id, value})
					mu.Unlock()
				}
			})
		}
	}
	every.Wait()
	for _, one := range all {
		slices.SortFunc(one.Values, func(a, b Named) int { return cmp.Compare(a.Pane, b.Pane) })
	}
	return all
}

func (p *page) names(ctx context.Context, of, part string) (holder, bool) {
	from := holder{page: p, names: map[string]bool{}}
	how := harmless(namesGroup)
	how["expression"], how["includeCommandLineAPI"] = cmp.Or(of, "globalThis"), true
	at, err := try(ctx, p.Page, how)
	if err != nil || at.Fault != nil {
		return from, of != "" && err == nil // A pane where it can't be had is one without its names.
	}
	object := at.Result.ID
	if object == "" { // Text or a number has the names of what makes it.
		maker := map[string]string{"string": "String", "number": "Number", "boolean": "Boolean", "bigint": "BigInt", "symbol": "Symbol"}[at.Result.Type]
		if maker == "" {
			return from, true
		}
		how["expression"] = maker + ".prototype"
		if at, err = try(ctx, p.Page, how); err != nil || at.Result.ID == "" {
			return from, true
		}
		object = at.Result.ID
		const length = "length" // Each text has its own, so it isn't among those of what makes them.
		if maker == "String" && strings.Contains(length, part) {
			from.names[length] = true
		}
	}
	list := map[string]any{"objectGroup": namesGroup, "returnByValue": true, "throwOnSideEffect": of != ""} // The browser won't list a window's names otherwise.
	made, err := callWith(ctx, p.Page, object, listing, list, part, of == "" && len(part) < 3)
	if err != nil {
		return from, true
	}
	var found [][2]json.RawMessage
	_ = json.Unmarshal(made.Result.Value, &found)
	for _, one := range found {
		if name := unquoted(one[0]); wholeName.MatchString(name) {
			from.names[name] = string(one[1]) == "1"
		}
	}
	if of == "" {
		var lexical struct {
			Names []string `json:"names"`
		}
		_ = p.Call(ctx, "Runtime.globalLexicalScopeNames", map[string]any{}, &lexical)
		for _, name := range lexical.Names {
			if at := strings.Index(strings.ToLower(name), part); at == 0 || at > 0 && len(part) >= 3 {
				from.names[name] = true
			}
		}
		return from, true
	}
	if at.Result.ID != "" && at.Result.Type != "string" {
		from.object = object
	}
	return from, true
}

// look works out what a name is, if that changes nothing.
func (h holder) look(ctx context.Context, name string) (Value, bool) {
	var made evaluated
	var err error
	if h.object == "" {
		how := harmless(namesGroup)
		how["expression"] = name
		made, err = try(ctx, h.page.Page, how)
	} else {
		made, err = callWith(ctx, h.page.Page, h.object, "function (name) { return this[name] }", map[string]any{"objectGroup": namesGroup, "throwOnSideEffect": true}, name)
	}
	if err != nil || made.Fault != nil {
		return Value{}, false
	}
	return made.Result.value(h.page.Page), true
}

func try(ctx context.Context, of *chromium.Page, how map[string]any) (evaluated, error) {
	var made evaluated
	err := of.Call(ctx, "Runtime.evaluate", how, &made)
	return made, err
}
