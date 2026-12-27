package panes

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// object is a value in a page, as the browser describes it.
type object struct {
	ID          string          `json:"objectId"`
	Type        string          `json:"type"`
	Subtype     string          `json:"subtype"`
	Class       string          `json:"className"`
	Value       json.RawMessage `json:"value"`
	Description string          `json:"description"`
	Preview     *preview        `json:"preview"`
}

// preview is some of what is in an object.
type preview struct {
	Subtype     string `json:"subtype"`
	Description string `json:"description"`
	Overflow    bool   `json:"overflow"` // Whether there is more.
	Properties  []struct {
		Name    string   `json:"name"`
		Type    string   `json:"type"`
		Subtype string   `json:"subtype"`
		Value   string   `json:"value"`
		Inside  *preview `json:"valuePreview"` // For what console.table is given.
	} `json:"properties"`
	Entries []struct {
		Key   *preview `json:"key"`
		Value *preview `json:"value"`
	} `json:"entries"`
	Type string `json:"type"`
}

// words writes a value as a console does. Text has quotes only if it is asked for or in something.
func (o object) words(quoted bool) string {
	switch {
	case o.Type == "string":
		var text string
		_ = json.Unmarshal(o.Value, &text)
		if quoted {
			return strconv.Quote(text)
		}
		return text
	case o.Type == "undefined":
		return "undefined"
	case o.Subtype == "null":
		return "null"
	case slices.Contains([]string{"error", "node", "date", "regexp"}, o.Subtype):
		return o.Description
	case o.Preview != nil && (len(o.Preview.Properties) > 0 || len(o.Preview.Entries) > 0 || o.Subtype == "array"):
		return o.Preview.words()
	case o.Description != "":
		return o.Description
	}
	return string(o.Value) // True or false.
}

func (p *preview) words() string {
	if p == nil {
		return ""
	}
	if len(p.Properties) == 0 && len(p.Entries) == 0 && p.Subtype != "array" {
		if p.Type == "string" {
			return strconv.Quote(p.Description)
		}
		return p.Description
	}
	if p.Subtype == "promise" && len(p.Properties) == 2 { // Its state, and then what it came to.
		state, result := p.Properties[0].Value, p.Properties[1].Value
		if state == "pending" {
			return "Promise {pending}"
		}
		return "Promise {" + state + ": " + result + "}"
	}
	var parts []string
	for _, entry := range p.Entries {
		if entry.Key != nil {
			parts = append(parts, entry.Key.words()+" => "+entry.Value.words())
		} else {
			parts = append(parts, entry.Value.words())
		}
	}
	for i, property := range p.Properties {
		if len(p.Entries) > 0 && property.Name == "size" {
			continue // Its description says so.
		}
		value := property.Value
		switch property.Type {
		case "string":
			value = strconv.Quote(value)
		case "function":
			value = "ƒ"
		}
		if property.Inside != nil {
			value = property.Inside.words()
		}
		if p.Subtype != "array" || property.Name != strconv.Itoa(i) {
			value = property.Name + ": " + value
		}
		parts = append(parts, value)
	}
	if p.Overflow {
		parts = append(parts, "…")
	}
	inside := strings.Join(parts, ", ")
	switch {
	case p.Subtype == "array":
		return "[" + inside + "]"
	case p.Description == "" || p.Description == "Object":
		return "{" + inside + "}"
	}
	return p.Description + " {" + inside + "}"
}

// sentence joins what was given to the console. The first may be text with places for the others.
func sentence(given []object) string {
	if len(given) == 0 {
		return ""
	}
	var parts []string
	rest := given
	if given[0].Type == "string" {
		text := given[0].words(false)
		rest = given[1:]
		var out strings.Builder
		for {
			at := strings.IndexByte(text, '%')
			if at < 0 || at+1 == len(text) {
				break
			}
			mark := text[at+1]
			switch {
			case mark == '%':
				out.WriteString(text[:at] + "%")
			case strings.IndexByte("sdifoOc", mark) >= 0 && len(rest) > 0:
				out.WriteString(text[:at])
				if mark != 'c' { // That one is CSS for the words after it.
					out.WriteString(rest[0].words(false))
				}
				rest = rest[1:]
			default:
				out.WriteString(text[:at+2])
			}
			text = text[at+2:]
		}
		parts = append(parts, out.String()+text)
	}
	for _, value := range rest {
		parts = append(parts, value.words(false))
	}
	return strings.Join(parts, " ")
}

// fault is something a script threw and nothing caught.
type fault struct {
	spot
	Text      string  `json:"text"`
	Exception *object `json:"exception"`
	Trace     *stack  `json:"stackTrace"`
}

// words says what was thrown. Where it was is told apart from that, so the calls that led there
// are left out.
func (f fault) words() string {
	if f.Exception == nil {
		return f.Text
	}
	text, _, _ := strings.Cut(f.Exception.words(false), "\n    at ")
	return strings.TrimSpace(f.Text + " " + text)
}
