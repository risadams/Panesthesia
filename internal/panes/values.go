package panes

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Value is something from a page, in enough parts for the window to draw it. All of its words are
// the page's, so they are only ever text.
type Value struct {
	// "words" for text that is said as it is, "string", "number", "boolean", "undefined", "null",
	// "symbol", "function", "array", "object", "map", "set", "promise", "date", "regexp", "error",
	// "element", "table", or "getter" for what is only worked out when it is read.
	Kind   string  `json:"kind"`
	Text   string  `json:"text"`
	Style  string  `json:"style"`  // CSS that the page wants for its words.
	Inside []Field `json:"inside"` // Some of what is in it.
	More   bool    `json:"more"`   // Whether there is more than that.
	Held   int     `json:"held"`   // What Inside takes to open it, or 0 if there is nothing to open.

	object string
	of     *chromium.Page
}

// Field is something in a value.
type Field struct {
	Name  string `json:"name"`
	Key   *Value `json:"key"` // The key of an entry of a map.
	Value Value  `json:"value"`
	Quiet bool   `json:"quiet"` // Whether the object itself leaves it out when its fields are gone through.
	// Print is the same in two panes if all that is in it is, however deep. It is empty if that isn't known.
	Print string `json:"print"`
}

// Call is one of the calls that led to a line.
type Call struct {
	Name    string `json:"name"`
	Where   string `json:"where"`
	Address string `json:"address"`
	Library bool   `json:"library"` // Whether it is in a file that somebody else wrote, as far as its address says.
}

func kindOf(kind, subtype string) string {
	switch {
	case kind == "bigint":
		return "number"
	case kind == "accessor":
		return "getter"
	case kind != "object":
		return kind
	}
	switch subtype {
	case "":
		return "object"
	case "node":
		return "element"
	case "typedarray":
		return "array"
	case "null", "array", "map", "set", "promise", "date", "regexp", "error":
		return subtype
	}
	return "object"
}

// short cuts what would be too long to show.
func short(text string) string {
	if len(text) <= mostSaid {
		return text
	}
	if all := []rune(text); len(all) > mostSaid {
		return string(all[:mostSaid]) + "…"
	}
	return text
}

// value is an object as the window draws it. It can be opened if it was held for that.
func (o object) value(of *chromium.Page) Value {
	made := Value{Kind: kindOf(o.Type, o.Subtype), Inside: []Field{}}
	switch made.Kind {
	case "string":
		made.Text = short(o.words(false))
		return made
	case "undefined", "null", "boolean", "number", "symbol":
		made.Text = o.words(false)
		return made
	}
	made.Text, made.object, made.of = short(o.Description), o.ID, of
	switch made.Kind {
	case "error":
		made.Text, _, _ = strings.Cut(made.Text, "\n    at ")
	case "function":
		made.Text = signature(o.Description)
	case "element", "date", "regexp": // What the browser picks out of these says little.
	default:
		if o.Preview != nil {
			made.Inside, made.More = o.Preview.fields(), o.Preview.Overflow
		}
	}
	return made
}

func (p *preview) value() Value {
	if p == nil {
		return Value{Kind: "undefined", Text: "undefined", Inside: []Field{}}
	}
	made := Value{Kind: kindOf(p.Type, p.Subtype), Text: p.Description, Inside: []Field{}, More: p.Overflow}
	if made.Kind != "element" && made.Kind != "error" {
		made.Inside = p.fields()
	}
	return made
}

func (p *preview) fields() []Field {
	all := []Field{}
	for _, entry := range p.Entries {
		field := Field{Value: entry.Value.value()}
		if entry.Key != nil {
			key := entry.Key.value()
			field.Key = &key
		}
		all = append(all, field)
	}
	for _, property := range p.Properties {
		if len(p.Entries) > 0 && property.Name == "size" {
			continue
		}
		field := Field{Name: property.Name, Value: Value{Kind: kindOf(property.Type, property.Subtype), Text: property.Value, Inside: []Field{}}}
		if property.Inside != nil {
			field.Value = property.Inside.value()
		}
		all = append(all, field)
	}
	return all
}

// signature is how a function is called, without what it does.
func signature(source string) string {
	source = strings.TrimSpace(source)
	if strings.HasPrefix(source, "class") {
		name, _, _ := strings.Cut(source, "{")
		return strings.TrimSpace(short(name))
	}
	source = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(source, "async "), "function"))
	deep := 0
	for i, letter := range source {
		switch letter {
		case '(':
			deep++
		case ')':
			if deep--; deep == 0 {
				return short(strings.Join(strings.Fields(source[:i+1]), " "))
			}
		}
		if deep == 0 && letter == '=' { // An arrow with one name and no brackets.
			return "(" + strings.TrimSpace(source[:i]) + ")"
		}
	}
	return "()"
}

func words(text, style string) Value {
	return Value{Kind: "words", Text: text, Style: style, Inside: []Field{}}
}

// inParts is what sentence makes of what was given to the console, in parts.
func inParts(given []object, of *chromium.Page) []Value {
	all := []Value{}
	rest := given
	if len(given) > 0 && given[0].Type == "string" {
		text, style := given[0].words(false), ""
		rest = given[1:]
		var plain strings.Builder
		finish := func() {
			if plain.Len() > 0 {
				all = append(all, words(short(plain.String()), style))
				plain.Reset()
			}
		}
		for {
			at := strings.IndexByte(text, '%')
			if at < 0 || at+1 == len(text) {
				break
			}
			mark := text[at+1]
			switch {
			case mark == '%':
				plain.WriteString(text[:at] + "%")
			case strings.IndexByte("sdifoOc", mark) >= 0 && len(rest) > 0:
				plain.WriteString(text[:at])
				switch {
				case mark == 'c':
					finish()
					style = rest[0].words(false)
				case (mark == 'o' || mark == 'O') && rest[0].Type == "object":
					finish()
					all = append(all, rest[0].value(of))
				default:
					plain.WriteString(rest[0].words(false))
				}
				rest = rest[1:]
			default:
				plain.WriteString(text[:at+2])
			}
			text = text[at+2:]
		}
		plain.WriteString(text)
		finish()
	}
	for i, one := range rest {
		if i > 0 || len(rest) < len(given) {
			all = append(all, words(" ", ""))
		}
		if one.Type == "string" {
			all = append(all, words(short(one.words(false)), ""))
		} else {
			all = append(all, one.value(of))
		}
	}
	return all
}

// table is what console.table was given, as rows with the columns that it asked for. It is false for
// what can't be one, which is then said as anything else is.
func table(given []object, of *chromium.Page) (Value, bool) {
	if len(given) == 0 || given[0].Preview == nil {
		return Value{}, false
	}
	made := given[0].value(of)
	if len(made.Inside) == 0 {
		return Value{}, false
	}
	made.Kind = "table"
	for i, row := range made.Inside {
		if row.Key != nil { // A map: its keys are the names of the rows.
			made.Inside[i].Name = row.Key.Text
		} else if row.Name == "" {
			made.Inside[i].Name = strconv.Itoa(i)
		}
	}
	if len(given) > 1 && given[1].Preview != nil {
		wanted := map[string]bool{}
		for _, column := range given[1].Preview.Properties {
			wanted[column.Value] = true
		}
		for i, row := range made.Inside {
			kept := []Field{}
			for _, cell := range row.Value.Inside {
				if wanted[cell.Name] {
					kept = append(kept, cell)
				}
			}
			made.Inside[i].Value.Inside = kept
		}
	}
	return made, true
}

// outline is what two lines have in common if the same call said them of things that differ. It is
// empty if there is nothing in the line that could.
func outline(given []Value) string {
	var out strings.Builder
	open := false
	for _, value := range given {
		out.WriteString(value.Kind + "\x00")
		switch value.Kind {
		case "table", "array", "map", "set":
			open = true
		case "object", "promise", "element", "function":
			open = true
			out.WriteString(value.Text)
		default:
			out.WriteString(value.Text)
		}
		out.WriteString("\x00")
	}
	if !open {
		return ""
	}
	return out.String()
}

var (
	library = regexp.MustCompile(`/node_modules/|/vendor/|/\.vite/deps/|[.-]min\.m?js(\W|$)`)
	callAt  = regexp.MustCompile(`^\s+at (?:(.*?) \()?(\S+?):(\d+):(\d+)\)?$`)
)

const mostCalls = 50

func (s *stack) calls() []Call {
	all := []Call{}
	if s == nil {
		return all
	}
	for _, frame := range s.Frames {
		if len(all) == mostCalls {
			break
		}
		where, address := frame.place()
		all = append(all, Call{Name: frame.Name, Where: where, Address: address, Library: library.MatchString(address)})
	}
	return all
}

// callsOf reads the calls that an error wrote down when it was made.
func callsOf(given []object) []Call {
	all := []Call{}
	for _, one := range given {
		if one.Subtype != "error" {
			continue
		}
		for _, line := range strings.Split(one.Description, "\n") {
			if found := callAt.FindStringSubmatch(line); found != nil && len(all) < mostCalls {
				all = append(all, Call{Name: found[1], Where: fileName(found[2], "") + ":" + found[3], Address: found[2] + ":" + found[3], Library: library.MatchString(found[2])})
			}
		}
		if len(all) > 0 {
			break
		}
	}
	return all
}

// fault says what a value that couldn't be had came to.
func (f *fault) value() Value {
	return Value{Kind: "error", Text: short(f.words()), Inside: []Field{}}
}

func unquoted(value json.RawMessage) string {
	var out string
	_ = json.Unmarshal(value, &out)
	return out
}
