package panes

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// Described is what a page says about itself to those that read more than its tags. All of it is the
// page's words.
type Described struct {
	Blocks   []Block  `json:"blocks"`
	Manifest Manifest `json:"manifest"`
}

// Block is one piece of structured data, as JSON. Microdata is written as JSON-LD would have it.
type Block struct {
	From string `json:"from"` // "JSON-LD" or "Microdata".
	Text string `json:"text"`
	Cut  bool   `json:"cut"` // Whether there was more of it than is read.
}

// Manifest is what makes a site one that can be installed.
type Manifest struct {
	Address string   `json:"address"` // Empty if the page names none.
	Problem string   `json:"problem"` // "status" if it can't be had, or "unreadable" if it isn't JSON.
	Faults  []string `json:"faults"`  // What the browser says is wrong in it.
	Name    string   `json:"name"`
	Short   string   `json:"short"`
	Start   string   `json:"start"`
	Display string   `json:"display"`
	Theme   string   `json:"theme"`
	Back    string   `json:"back"`
	Icons   []Icon   `json:"icons"`
	// What the browser says keeps the page from being installed, by its own names for that. It may have the least
	// size of an icon after a colon.
	Kept  []string `json:"kept"`
	Touch Icon     `json:"touch"` // The icon that the page has for a phone from Apple. Its address is empty if there is none.
}

// Icon is one that a manifest names, and what is there.
type Icon struct {
	Address string `json:"address"` // As it is written.
	Sizes   string `json:"sizes"`
	Purpose string `json:"purpose"`
	Problem string `json:"problem"` // "status", "large" or "unreadable".
	Status  int    `json:"status"`
	Width   int    `json:"width"` // Zero for a drawing, which has any size.
	Height  int    `json:"height"`
	Drawn   []byte `json:"drawn"` // A PNG of it that the browser made, no larger than it is shown. Nothing the site sent is in it but the colours.
}

const mostIcons = 20

// Described returns the structured data of a pane's page, and its manifest with the icons that it names.
// The icons are fetched as a stranger would, without the site's cookies.
func (s *Service) Described(ctx context.Context, id int) (Described, error) {
	got := Described{Blocks: []Block{}, Manifest: Manifest{Faults: []string{}, Icons: []Icon{}, Kept: []string{}}}
	page, err := s.page(id)
	if err != nil {
		return got, err
	}
	s.mu.Lock()
	stranger := s.clipboard
	s.mu.Unlock()
	if stranger == nil {
		return got, errNotRunning
	}
	ctx, cancel := context.WithTimeout(ctx, fetching)
	defer cancel()
	if err := page.inWorld(ctx, "structured", &got.Blocks); err != nil {
		return got, err
	}
	got.Manifest, err = page.manifest(ctx)
	if err != nil {
		return got, err
	}
	var all sync.WaitGroup
	if err := page.inWorld(ctx, "touchIcon", &got.Manifest.Touch); err != nil {
		return got, err
	}
	if got.Manifest.Touch.Address != "" {
		all.Go(func() { s.fetchIcon(ctx, stranger, got.Manifest.Address, &got.Manifest.Touch) })
	}
	for i := range got.Manifest.Icons {
		all.Go(func() { s.fetchIcon(ctx, stranger, got.Manifest.Address, &got.Manifest.Icons[i]) })
	}
	all.Wait()
	return got, nil
}

// manifest has the browser fetch a page's manifest, as it does to install one, and reads it.
func (p *page) manifest(ctx context.Context) (Manifest, error) {
	made := Manifest{Faults: []string{}, Icons: []Icon{}, Kept: []string{}}
	var answer struct {
		Address string `json:"url"`
		Data    string `json:"data"`
		Errors  []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := p.Call(ctx, "Page.getAppManifest", nil, &answer); err != nil {
		return made, err
	}
	made.Address = answer.Address
	if made.Address == "" {
		return made, nil
	}
	for _, fault := range answer.Errors {
		made.Faults = append(made.Faults, fault.Message)
	}
	var kept struct {
		By []struct {
			ID        string `json:"errorId"`
			Arguments []struct {
				Value string `json:"value"`
			} `json:"errorArguments"`
		} `json:"installabilityErrors"`
	}
	if err := p.Call(ctx, "Page.getInstallabilityErrors", nil, &kept); err != nil {
		return made, err
	}
	for _, by := range kept.By {
		if by.ID == "in-incognito" { // That is Panesthesia's doing: the pane has a sign-in of its own.
			continue
		}
		said := by.ID
		if len(by.Arguments) > 0 {
			said += ":" + by.Arguments[0].Value
		}
		made.Kept = append(made.Kept, said)
	}
	// Of one that it can't read, the browser gives only the faults.
	if strings.TrimSpace(answer.Data) == "" {
		made.Problem = "status"
		if len(made.Faults) > 0 {
			made.Problem = "unreadable"
		}
		return made, nil
	}
	var parts map[string]json.RawMessage
	if json.Unmarshal([]byte(strings.TrimPrefix(answer.Data, "\ufeff")), &parts) != nil {
		made.Problem = "unreadable"
		return made, nil
	}
	// Each is read by itself, so that one of the wrong kind doesn't take the others with it.
	for name, into := range map[string]*string{
		"name": &made.Name, "short_name": &made.Short, "start_url": &made.Start, "display": &made.Display, "theme_color": &made.Theme, "background_color": &made.Back,
	} {
		_ = json.Unmarshal(parts[name], into)
	}
	var icons []json.RawMessage
	_ = json.Unmarshal(parts["icons"], &icons)
	for _, written := range icons[:min(len(icons), mostIcons)] {
		var icon struct{ Src, Sizes, Purpose string }
		if json.Unmarshal(written, &icon) == nil {
			made.Icons = append(made.Icons, Icon{Address: icon.Src, Sizes: icon.Sizes, Purpose: icon.Purpose})
		}
	}
	return made, nil
}

// fetchIcon finds out how large an icon is. Its address is written as seen from the manifest.
func (s *Service) fetchIcon(ctx context.Context, stranger *clipboard, manifest string, icon *Icon) {
	from, err := url.Parse(manifest)
	if err != nil {
		icon.Problem = "status"
		return
	}
	at, err := from.Parse(icon.Address)
	if err != nil || icon.Address == "" || web(at.String()) == nil {
		icon.Problem = "status"
		return
	}
	data, status, err := s.fetch(ctx, stranger, at.String(), mostPicture)
	icon.Status = status
	switch {
	case errors.Is(err, errTooLarge):
		icon.Problem = "large"
	case err != nil || status != http.StatusOK:
		icon.Problem = "status"
	default:
		if err = stranger.drawIcon(ctx, data, strings.HasSuffix(strings.ToLower(at.Path), ".svg"), icon); err != nil {
			icon.Problem = "unreadable"
		}
	}
}

// drawIcon makes a small PNG of an icon, and says how large it was unless it is a drawing.
func (c *clipboard) drawIcon(ctx context.Context, data []byte, drawing bool, icon *Icon) error {
	var answer struct {
		Result struct {
			Value struct {
				Drawn  []byte `json:"drawn"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"value"`
		} `json:"result"`
		Fault *struct{} `json:"exceptionDetails"`
	}
	err := c.page.Call(ctx, "Runtime.evaluate", map[string]any{
		"awaitPromise": true, "returnByValue": true,
		"expression": fmt.Sprintf(`(async (written, drawing) => {
			const SIDE = 192
			let picture
			if (drawing) {
				picture = new Image() // A drawing in one runs no script and fetches nothing.
				picture.src = 'data:image/svg+xml;base64,' + written
				await picture.decode()
			} else picture = await createImageBitmap(new Blob([Uint8Array.fromBase64(written)]))
			const { width, height } = picture
			const scale = Math.min(SIDE / (width || SIDE), SIDE / (height || SIDE))
			const across = (width || SIDE) * scale, down = (height || SIDE) * scale
			const canvas = new OffscreenCanvas(SIDE, SIDE)
			canvas.getContext('2d').drawImage(picture, (SIDE - across) / 2, (SIDE - down) / 2, across, down)
			const made = await canvas.convertToBlob({ type: 'image/png' })
			return { width: drawing ? 0 : width, height: drawing ? 0 : height, drawn: new Uint8Array(await made.arrayBuffer()).toBase64() }
		})('%s', %t)`, base64.StdEncoding.EncodeToString(data), drawing),
	}, &answer)
	got := answer.Result.Value
	if err == nil && (answer.Fault != nil || len(got.Drawn) == 0) {
		err = errors.New("the browser can't read the icon")
	}
	icon.Drawn, icon.Width, icon.Height = got.Drawn, got.Width, got.Height
	return err
}
