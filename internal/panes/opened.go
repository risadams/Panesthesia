package panes

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Opened is what is in a value of the console, in one pane.
type Opened struct {
	Pane    int     `json:"pane"`
	Held    int     `json:"held"`
	Fields  []Field `json:"fields"`
	Left    int     `json:"left"`    // How many more there are than Fields has.
	Problem string  `json:"problem"` // Why it can't be opened, if it can't.
}

const (
	mostFields = 200
	opening    = 5 * time.Second
)

var errLetGo = errors.New("the page doesn't have it any more")

func (c *console) kept(id int) (keptValue, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	one, ok := c.held[id]
	if !ok {
		return one, errLetGo
	}
	return one, nil
}

// carry holds a value that was in another, for as long as that one's line stays.
func (c *console) carry(from keptValue, value Value) Value {
	if value.object == "" {
		return value
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.held == nil || !slices.ContainsFunc(c.lines, func(line spoken) bool { return line.ID == from.line }) {
		return value
	}
	value.Held = c.hold(from.pane, from.line, value)
	return value
}

// Inside opens values of the console: the same one in each pane that said it.
func (s *Service) Inside(ctx context.Context, held []int) []Opened {
	ctx, cancel := context.WithTimeout(ctx, opening)
	defer cancel()
	all := make([]Opened, len(held))
	var every sync.WaitGroup
	for i, id := range held {
		every.Go(func() {
			all[i] = Opened{Held: id, Fields: []Field{}}
			from, err := s.console.kept(id)
			if err == nil {
				all[i].Pane = from.pane
				err = s.unfold(ctx, from, &all[i])
			}
			if err != nil {
				all[i].Problem = err.Error()
			}
		})
	}
	every.Wait()
	return all
}

// anatomy is what the window shows in an element: its attributes, its own words and its children.
const anatomy = `function (most) {
  const told = {}
  for (const { name, value } of this.attributes ?? []) told[name] = value
  const inside = [...this.childNodes].filter((one) => one.nodeType !== 3 || one.data.trim())
  if (inside.length === 1 && inside[0].nodeType === 3) told['its text'] = inside[0].data
  else if (inside.length) told['its children'] = inside.slice(0, most)
  return told
}`

// prints goes through all that is in an object, as far as that is a reasonable amount, and boils
// each field down to a few letters. It reads no getter.
const prints = `function () {
  const left = [20000] // In a list, because the browser counts writing to a variable from another function as a change.
  const boil = (text) => {
    let [a, b] = [0xdeadbeef, 0x41c6ce57]
    for (let i = 0; i < text.length; i++) {
      a = Math.imul(a ^ text.charCodeAt(i), 2654435761)
      b = Math.imul(b ^ text.charCodeAt(i), 1597334677)
    }
    return (a >>> 0).toString(36) + (b >>> 0).toString(36)
  }
  const go = (one, above) => {
    if (one === null || (typeof one !== 'object' && typeof one !== 'function')) return typeof one + boil(String(one))
    if (above.includes(one)) return 'up' + (above.length - above.indexOf(one))
    if (typeof one === 'function') return 'function' + boil(Function.prototype.toString.call(one))
    if (--left[0] < 0 || above.length > 12) throw 0
    if (one instanceof Element) return one.localName + boil([...one.attributes].map((at) => at.name + '=' + at.value).join()) + go([...one.childNodes].map((kid) => (kid.nodeType === 1 ? kid : kid.data)), [])
    const under = [...above, one]
    if (one instanceof Date) return 'date' + Number(one)
    if (one instanceof RegExp) throw 0 // The browser counts reading what one looks for as a change.
    let all = Object.prototype.toString.call(one)
    if (one instanceof Map) all += [...one].map(([key, value]) => go(key, under) + go(value, under)).join()
    if (one instanceof Set) all += [...one].map((value) => go(value, under)).join()
    for (const name of Object.keys(one)) all += name + ':' + field(one, name, under)
    return boil(all)
  }
  const field = (one, name, under) => {
    const how = Object.getOwnPropertyDescriptor(one, name)
    return how && 'value' in how ? go(how.value, under) : 'getter'
  }
  const told = {}
  const tell = (name, how) => {
    try {
      told[name] = how()
    } catch {} // It can't be told.
  }
  if (this instanceof Map || this instanceof Set) tell('[[Entries]]', () => go([...this], []))
  for (const name of Object.getOwnPropertyNames(this).slice(0, 300)) tell(name, () => field(this, name, []))
  return told
}`

type property struct {
	Name       string  `json:"name"`
	Value      *object `json:"value"`
	Get        *object `json:"get"`
	Enumerable bool    `json:"enumerable"`
}

func (s *Service) unfold(ctx context.Context, from keptValue, into *Opened) error {
	object, length := from.object, 0
	switch from.kind {
	case "element":
		made, err := callOn(ctx, from.of, object, anatomy, mostFields)
		if err != nil {
			return err
		}
		object = made.Result.ID
	case "array": // One can have millions, and the browser would send them all.
		made, err := callOn(ctx, from.of, object, "function () { return this.length }")
		if err != nil {
			return err
		}
		if _ = json.Unmarshal(made.Result.Value, &length); length > mostFields {
			if made, err = callOn(ctx, from.of, object, "function (most) { return Array.prototype.slice.call(this, 0, most) }", mostFields); err != nil {
				return err
			}
			object, into.Left = made.Result.ID, length-mostFields
		}
	}
	var got struct {
		Own      []property `json:"result"`
		Private  []property `json:"privateProperties"`
		Internal []property `json:"internalProperties"`
		Fault    *fault     `json:"exceptionDetails"`
	}
	if err := from.of.Call(ctx, "Runtime.getProperties", map[string]any{"objectId": object, "ownProperties": true, "generatePreview": true}, &got); err != nil {
		return gone(err)
	}
	if got.Fault != nil {
		return errors.New(got.Fault.words())
	}
	told := map[string]string{}
	if from.kind != "function" { // What can't be told isn't marked.
		if made, err := callWith(ctx, from.of, object, prints, map[string]any{"returnByValue": true, "throwOnSideEffect": true}); err == nil {
			_ = json.Unmarshal(made.Result.Value, &told)
		}
	}
	var last []Field
	for _, one := range got.Internal {
		switch {
		case one.Value == nil || strings.HasPrefix(one.Name, "[[Scopes") || strings.HasPrefix(one.Name, "[[FunctionLocation"):
		case one.Name == "[[Prototype]]":
			if from.kind != "element" && one.Value.Subtype != "null" {
				last = append(last, Field{Name: one.Name, Value: s.console.carry(from, one.Value.value(from.of)), Quiet: true})
			}
		default:
			into.Fields = append(into.Fields, Field{Name: one.Name, Value: s.console.carry(from, one.Value.value(from.of)), Print: told[one.Name]})
		}
	}
	for _, one := range append(got.Own, got.Private...) {
		field := Field{Name: one.Name, Quiet: !one.Enumerable && !strings.HasPrefix(one.Name, "#"), Print: told[one.Name]}
		switch {
		case one.Value != nil:
			field.Value = s.console.carry(from, one.Value.value(from.of))
		case one.Get != nil && one.Get.Type == "function":
			field.Value = Value{Kind: "getter", Inside: []Field{}}
		default: // It can only be set.
			continue
		}
		if from.kind == "element" {
			field.Quiet = false
		}
		into.Fields = append(into.Fields, field)
	}
	if left := len(into.Fields) - mostFields - 10; left > 0 {
		into.Fields, into.Left = into.Fields[:len(into.Fields)-left], into.Left+left
	}
	into.Fields = append(into.Fields, last...)
	return nil
}

// gone is a refusal of the browser in words for a person. It refuses what it has let go of.
func gone(err error) error {
	var refusal *chromium.Error
	if errors.As(err, &refusal) {
		return errLetGo
	}
	return err
}

// callOn calls a function with an object of a page as its this.
func callOn(ctx context.Context, of *chromium.Page, object, function string, given ...any) (evaluated, error) {
	return callWith(ctx, of, object, function, map[string]any{"objectGroup": "console"}, given...)
}

func callWith(ctx context.Context, of *chromium.Page, object, function string, how map[string]any, given ...any) (evaluated, error) {
	arguments := []map[string]any{}
	for _, one := range given {
		arguments = append(arguments, map[string]any{"value": one})
	}
	how["objectId"], how["functionDeclaration"], how["arguments"], how["silent"] = object, function, arguments, true
	var made evaluated
	if err := of.Call(ctx, "Runtime.callFunctionOn", how, &made); err != nil {
		return made, gone(err)
	}
	if made.Fault != nil {
		return made, errors.New(made.Fault.words())
	}
	return made, nil
}

// ReadField works out a field of a value that is only worked out when it is read. The page's own code does that.
func (s *Service) ReadField(ctx context.Context, held int, name string) (Value, error) {
	ctx, cancel := context.WithTimeout(ctx, opening)
	defer cancel()
	from, err := s.console.kept(held)
	if err != nil {
		return Value{}, err
	}
	made, err := callWith(ctx, from.of, from.object, "function (name) { return this[name] }", map[string]any{"objectGroup": "console", "generatePreview": true}, name)
	if made.Fault != nil {
		return made.Fault.value(), nil
	}
	if err != nil {
		return Value{}, err
	}
	return s.console.carry(from, made.Result.value(from.of)), nil
}

// InWords returns a value as text to copy: as JSON if it can be, and an element as HTML.
func (s *Service) InWords(ctx context.Context, held int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, opening)
	defer cancel()
	from, err := s.console.kept(held)
	if err != nil {
		return "", err
	}
	made, err := callWith(ctx, from.of, from.object, `function () {
  if (typeof this === 'function') return String(this)
  if (typeof this.outerHTML === 'string') return this.outerHTML
  if (this instanceof Error) return this.stack ?? String(this)
  const plain = (one) => (one instanceof Map ? [...one] : one instanceof Set ? [...one] : one)
  return JSON.stringify(plain(this), (_, value) => (typeof value === 'bigint' ? String(value) : plain(value)), 2)
}`, map[string]any{"returnByValue": true})
	if err != nil {
		return "", err
	}
	return unquoted(made.Result.Value), nil
}

// PointLogged is Point for an element that a page put in its console.
func (s *Service) PointLogged(ctx context.Context, held int, pick bool) (Element, error) {
	from, err := s.console.kept(held)
	if err != nil {
		return Element{}, err
	}
	leader, err := s.page(from.pane)
	if err != nil {
		return Element{}, err
	}
	if from.of != leader.Page {
		return Element{Shapes: []Shape{{Pane: from.pane, Problem: "frame"}}}, nil
	}
	if err := leader.bring(ctx, from.object); err != nil {
		return Element{}, err
	}
	return s.point(ctx, leader, pick, "pointLogged", pick)
}

// bring takes an element from the page's own scripts to where page.js runs.
func (p *page) bring(ctx context.Context, element string) error {
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	p.worldMu.Lock()
	place := p.worldNumber
	p.worldMu.Unlock()
	var node struct {
		Node struct {
			ID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if err := p.Call(ctx, "DOM.describeNode", map[string]any{"objectId": element}, &node); err != nil {
		return gone(err)
	}
	var there struct {
		Object object `json:"object"`
	}
	if err := p.Call(ctx, "DOM.resolveNode", map[string]any{"backendNodeId": node.Node.ID, "executionContextId": place}, &there); err != nil {
		return gone(err)
	}
	defer p.letGo(there.Object.ID)
	_, err := callOn(ctx, p.Page, there.Object.ID, "function () { panesthesia.hold(this) }")
	return err
}
