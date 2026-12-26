package panes

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Heard is what the browser tells a screen reader about the element that is picked.
type Heard struct {
	Problem string `json:"problem"` // As a Shape has it.
	// Why it is told nothing, if it isn't, by the browser's name for that: "ariaHiddenElement". It is
	// "uninteresting" for what only holds other things.
	Left   string   `json:"left"`
	Role   string   `json:"role"`
	Name   string   `json:"name"`
	From   string   `json:"from"`  // Where the name is from: "contents", "aria-label", "label", "alt" and such.
	About  string   `json:"about"` // Its description.
	Value  string   `json:"value"`
	States []string `json:"states"` // "expanded", "not expanded", "level 2".
}

// axValue is one of the values the browser gives, which may be a word, a number, or true or false.
type axValue struct {
	Value   any `json:"value"`
	Sources []struct {
		Type       string   `json:"type"`
		Attribute  string   `json:"attribute"`
		Native     string   `json:"nativeSource"`
		Superseded bool     `json:"superseded"`
		Invalid    bool     `json:"invalid"`
		Value      *axValue `json:"value"`
	} `json:"sources"`
}

func (v *axValue) text() string {
	if v == nil || v.Value == nil {
		return ""
	}
	text := []rune(strings.Join(strings.Fields(fmt.Sprint(v.Value)), " "))
	const most = 300
	return string(text[:min(most, len(text))])
}

// states are those that are worth saying, in this order.
var states = []string{"level", "checked", "pressed", "selected", "expanded", "hasPopup", "disabled", "readonly", "required", "invalid", "multiselectable", "valuetext", "live", "modal"}

// Heard returns what a screen reader is told about the picked element in a pane. It is the browser's own
// answer, and what is made of it is up to each of them.
func (s *Service) Heard(ctx context.Context, id int) (Heard, error) {
	page, err := s.page(id)
	if err != nil {
		return Heard{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	heard, err := page.heard(ctx)
	if err != nil {
		heard = Heard{Problem: trouble(err)}
	}
	if heard.States == nil {
		heard.States = []string{}
	}
	return heard, nil
}

func (p *page) heard(ctx context.Context) (Heard, error) {
	object, err := p.holdPicked(ctx)
	if err != nil {
		return Heard{}, err
	}
	defer p.letGo(object)
	var tree struct {
		Nodes []struct {
			Ignored bool `json:"ignored"`
			Reasons []struct {
				Name string `json:"name"`
			} `json:"ignoredReasons"`
			Role        *axValue `json:"role"`
			Name        *axValue `json:"name"`
			Description *axValue `json:"description"`
			Value       *axValue `json:"value"`
			Properties  []struct {
				Name  string  `json:"name"`
				Value axValue `json:"value"`
			} `json:"properties"`
		} `json:"nodes"`
	}
	if err := p.Call(ctx, "Accessibility.getPartialAXTree", map[string]any{"objectId": object, "fetchRelatives": false}, &tree); err != nil {
		return Heard{}, err
	}
	if len(tree.Nodes) == 0 {
		return Heard{Left: "notRendered"}, nil
	}
	node := tree.Nodes[0]
	if node.Ignored {
		left := "uninteresting"
		if len(node.Reasons) > 0 {
			left = node.Reasons[0].Name
		}
		return Heard{Left: left}, nil
	}
	heard := Heard{Role: node.Role.text(), Name: node.Name.text(), About: node.Description.text(), Value: node.Value.text()}
	if node.Name != nil {
		for _, source := range node.Name.Sources {
			if source.Superseded || source.Invalid || source.Value == nil {
				continue
			}
			heard.From = source.Type
			if source.Attribute != "" {
				heard.From = source.Attribute
			} else if source.Native != "" {
				heard.From = source.Native
			}
			break
		}
	}
	has := map[string]string{}
	for _, one := range node.Properties {
		has[one.Name] = one.Value.text()
	}
	for _, name := range states {
		if said := stateOf(name, has[name]); said != "" {
			heard.States = append(heard.States, said)
		}
	}
	return heard, nil
}

// stateOf says one of the states in words, or nothing if there is nothing to say of it.
func stateOf(name, value string) string {
	words := map[string]string{"hasPopup": "opens", "readonly": "can't be changed", "invalid": "wrong", "multiselectable": "takes several", "valuetext": "said as", "live": "said when it changes,"}[name]
	if words == "" {
		words = name
	}
	switch value {
	case "":
		return ""
	case "true":
		return words
	case "mixed":
		return "partly " + words
	case "false":
		if slices.Contains([]string{"checked", "pressed", "selected", "expanded"}, name) {
			return "not " + words
		}
		return ""
	}
	return words + " " + value
}

// holdPicked has the browser keep hold of the element that is picked, and returns its name for it. letGo
// ends it, for whoever has that name alone: others may be asking about the same element.
func (p *page) holdPicked(ctx context.Context) (string, error) {
	p.worldMu.Lock()
	world := p.world
	p.worldMu.Unlock()
	if world == "" {
		return "", errNoWorld
	}
	var held struct {
		Result struct {
			Object string `json:"objectId"`
		} `json:"result"`
	}
	if err := p.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression": "panesthesia.thePicked()", "uniqueContextId": world,
	}, &held); err != nil {
		return "", err
	}
	if held.Result.Object == "" {
		return "", errUnpicked
	}
	return held.Result.Object, nil
}

func (p *page) letGo(object string) {
	_ = p.Send("Runtime.releaseObject", map[string]any{"objectId": object})
}
