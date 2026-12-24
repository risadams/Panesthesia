package panes

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/risadams/panesthesia/internal/fixtures"
)

const filledIn = `(() => {
	const all = {}
	for (const field of [...document.querySelectorAll('#search [name], #order [name]'), document.querySelector('x-field').shadowRoot.querySelector('input')]) {
		if (field.type === 'radio') all[field.name] = field.checked ? field.value : all[field.name] ?? ''
		else all[field.name] = field.type === 'checkbox' ? String(field.checked) : field.value
	}
	return { all, valid: document.querySelector('#order').checkValidity(), sent, heard, state: window.state ?? '' }
})()`

type inForm struct {
	All   map[string]string `json:"all"`
	Valid bool              `json:"valid"`
	Sent  []string          `json:"sent"`
	Heard []string          `json:"heard"`
	State string            `json:"state"`
}

func inFormOf(ctx context.Context, t *testing.T, s *Service, id int) (got inForm) {
	t.Helper()
	if err := json.Unmarshal([]byte(ask(ctx, t, s, id, filledIn)), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func openForms(ctx context.Context, t *testing.T, s *Service, site string) {
	t.Helper()
	if _, err := s.Open(ctx, site+fixtures.Forms); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, fixtures.Forms)
	}
}

func TestAFormIsFilledInEveryPane(t *testing.T) {
	ctx, s, site := running(t)
	for _, leader := range []int{1, 5} {
		openForms(ctx, t, s, site)
		filled, err := s.Fill(ctx, leader, "right")
		if err != nil {
			t.Fatal(err)
		}
		if filled.Panes != len(reference) || filled.Files != 1 || !slices.Equal(filled.Refused, []string{"Invented code"}) {
			t.Errorf("from pane %d it came to %+v", leader, filled)
		}
		for _, pane := range reference {
			got := inFormOf(ctx, t, s, pane.ID)
			for name, want := range map[string]string{
				"q": "", "firstName": "Ada", "last_name": "Sample", "mail": "ada.sample@example.com", "phone": "2025550143", "postcode": "SW1A 1AA",
				"site": "https://example.com/", "loaves": "3", "pickup": "2030-01-01", "birthday": "1990-05-17", "at": "12:00",
				"country": "fr", "region": "New York", "kind": "rye", "terms": "true", "within": "Springfield",
				"fixed": "as it was", "off": "as it was", "hidden": "as it was", "trap": "", "picture": "",
				"wide": map[bool]string{true: "Sample"}[pane.Width > 500],
			} {
				if got.All[name] != want {
					t.Errorf("pane %d has %q in %s, not %q", pane.ID, got.All[name], name, want)
				}
			}
			if !strings.HasPrefix(got.All["message"], "This is a sample message") || len(got.Sent) > 0 || got.State != "Ada" {
				t.Errorf("pane %d: message %q, sent %v, state %q", pane.ID, got.All["message"], got.Sent, got.State)
			}
			if twice := got.All["confirm"]; len(twice) < 8 || got.All["password"] != twice {
				t.Errorf("pane %d has two passwords that differ, or are too short", pane.ID)
			}
			for _, kind := range []string{"input mail", "change mail", "blur mail", "input terms", "change country", "input within"} {
				if !slices.Contains(got.Heard, kind) {
					t.Errorf("pane %d never heard %q", pane.ID, kind)
				}
			}
		}
	}

	if _, err := s.Fill(ctx, 5, "empty"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		for name, value := range inFormOf(ctx, t, s, pane.ID).All {
			if value != "" && value != "false" && value != "as it was" {
				t.Errorf("pane %d still has %q in %s", pane.ID, value, name)
			}
		}
	}
}

func TestAFormIsFilledInAwkwardlyAndWrongly(t *testing.T) {
	ctx, s, site := running(t)
	openForms(ctx, t, s, site)
	if _, err := s.Fill(ctx, 5, "awkward"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"last_name": "O'Connor-Ñan", "phone": "2025550143", "loaves": "12", "pickup": "2030-12-31", "at": "16:00", "country": "uk", "birthday": "1900-01-01"}
	for _, pane := range reference {
		got := inFormOf(ctx, t, s, pane.ID)
		for name, value := range want {
			if got.All[name] != value {
				t.Errorf("pane %d has %q in %s, not %q", pane.ID, got.All[name], name, value)
			}
		}
		if n := utf8.RuneCountInString(got.All["message"]); n < 2500 || !strings.Contains(got.All["message"], "<b>") || strings.ContainsRune(got.All["message"], utf8.RuneError) {
			t.Errorf("pane %d has a message of %d letters", pane.ID, n)
		}
	}

	filled, err := s.Fill(ctx, 1, "wrong")
	if err != nil || len(filled.Refused) > 0 {
		t.Errorf("%+v, %v", filled, err)
	}
	const complaints = `[...document.querySelectorAll('#order [name]')].filter(field => !field.validity.valid).map(field => field.name).join()`
	for _, pane := range reference {
		got := inFormOf(ctx, t, s, pane.ID)
		for name, value := range map[string]string{"firstName": "", "mail": "ada.sample@", "loaves": "13", "pickup": "2031-01-01", "password": "a", "confirm": "b", "country": "", "terms": "false", "kind": "", "within": ""} {
			if got.All[name] != value {
				t.Errorf("pane %d has %q in %s, not %q", pane.ID, got.All[name], name, value)
			}
		}
		if was := ask(ctx, t, s, pane.ID, complaints); !strings.Contains(was, "firstName,last_name,mail,phone,postcode,site,loaves,pickup,at,") || got.Valid || len(got.Sent) > 0 {
			t.Errorf("pane %d complains of %s", pane.ID, was)
		}
	}
}

func TestWhichFormIsFilledIn(t *testing.T) {
	ctx, s, site := running(t)
	openForms(ctx, t, s, site)
	s.Together([]int{1, 5}) // The others are on their own.
	ask(ctx, t, s, 5, "document.querySelector('[name=q]').focus()")
	filled, err := s.Fill(ctx, 5, "right")
	if err != nil || filled.Fields != 1 || filled.Panes != 2 {
		t.Errorf("%+v, %v", filled, err)
	}
	for _, pane := range reference {
		got := inFormOf(ctx, t, s, pane.ID).All
		if want := map[int]string{1: "sample", 5: "sample"}[pane.ID]; got["q"] != want || got["mail"] != "" {
			t.Errorf("pane %d has %q and %q", pane.ID, got["q"], got["mail"])
		}
	}

	// Fields that are in no form are one.
	for _, id := range []int{1, 5} {
		ask(ctx, t, s, id, `document.body.innerHTML = '<input name="email"><div><input name="city"></div>'; 0`)
	}
	if filled, err = s.Fill(ctx, 5, "right"); err != nil || filled.Fields != 2 || filled.Panes != 2 {
		t.Errorf("%+v, %v", filled, err)
	}
	if got := ask(ctx, t, s, 1, "[...document.querySelectorAll('input')].map(field => field.value).join()"); got != `"ada.sample@example.com,Springfield"` {
		t.Errorf("without a form: %s", got)
	}
	ask(ctx, t, s, 5, "document.body.innerHTML = ''; 0")
	if _, err = s.Fill(ctx, 5, "right"); err == nil || err.Error() != errNoForm.Error() {
		t.Errorf("without fields: %v", err)
	}
	if _, err = s.Fill(ctx, 5, "backwards"); err == nil {
		t.Error("it was filled in backwards")
	}
}
