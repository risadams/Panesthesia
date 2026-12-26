package panes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // What the pictures are.
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Earlier is a page as it was, with a picture of the whole of it for each size it was kept at. The
// pictures are in the app's own folder until they are removed.
type Earlier struct {
	ID      string `json:"id"`
	At      int64  `json:"at"` // In milliseconds, as a page's clock has it.
	Address string `json:"address"`
	Sizes   []Size `json:"sizes"`
	Bytes   int64  `json:"bytes"` // How much room it takes.
}

// Size is that of a pane.
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Compared is how a pane's page differs from how it was. The window gets both pictures from /frames?was=
// and /frames?now= with their numbers.
type Compared struct {
	Was       uint64  `json:"was"`
	Now       uint64  `json:"now"`
	WasSize   Size    `json:"wasSize"`
	NowSize   Size    `json:"nowSize"`
	Boxes     []Box   `json:"boxes"` // The parts that differ, from the top, in the pictures' pixels.
	More      bool    `json:"more"`  // Whether there are more than are told.
	Part      float64 `json:"part"`  // How much of the page differs, from 0 to 1.
	Elsewhere bool    `json:"elsewhere"`
}

// earliers is where they are kept.
type earliers struct {
	folder string
	mu     sync.Mutex // Held while the folder is changed.
}

var (
	errGoneEarlier = errors.New("what was kept is gone")
	errOtherSize   = errors.New("no pane of this size was kept then")
	errNoneKept    = errors.New("no pane has a page to keep")
)

const described = "page.json"

// KeepEarlier keeps a picture of the whole page in every pane that is awake, to compare it with later.
func (s *Service) KeepEarlier(ctx context.Context) (Earlier, error) {
	panes, places := s.Each()
	now := time.Now()
	made := Earlier{ID: strconv.FormatInt(now.UnixNano(), 10), At: now.UnixMilli(), Sizes: []Size{}}
	pictures := map[Size][]byte{}
	var failed error
	for _, pane := range panes {
		size := Size{pane.Width, pane.Height}
		if _, has := pictures[size]; has || s.Sleeps(pane.ID) || web(places[pane.ID].Address) == nil {
			continue
		}
		page, err := s.page(pane.ID)
		if err != nil {
			continue
		}
		data, _, err := page.whole(ctx)
		if err != nil {
			failed = err
			continue
		}
		if made.Address == "" {
			made.Address = places[pane.ID].Address
		}
		pictures[size] = data
		made.Sizes = append(made.Sizes, size)
		made.Bytes += int64(len(data))
	}
	if len(pictures) == 0 {
		if failed == nil {
			failed = errNoneKept
		}
		return Earlier{}, failed
	}
	s.earliers.mu.Lock()
	defer s.earliers.mu.Unlock()
	folder := filepath.Join(s.earliers.folder, made.ID)
	err := os.MkdirAll(folder, 0o700)
	for size, data := range pictures {
		if err == nil {
			err = os.WriteFile(filepath.Join(folder, size.file()), data, 0o600)
		}
	}
	// This comes last, so that one that was cut short is never listed.
	if err == nil {
		err = writeWhole(filepath.Join(folder, described), made)
	}
	if err != nil {
		_ = os.RemoveAll(folder)
		return Earlier{}, err
	}
	return made, nil
}

func (s Size) file() string { return fmt.Sprintf("%dx%d.png", s.Width, s.Height) }

// Earliers returns what is kept, the newest first.
func (s *Service) Earliers() ([]Earlier, error) {
	s.earliers.mu.Lock()
	defer s.earliers.mu.Unlock()
	folders, err := os.ReadDir(s.earliers.folder)
	if errors.Is(err, os.ErrNotExist) {
		return []Earlier{}, nil
	}
	if err != nil {
		return nil, err
	}
	all := []Earlier{}
	for _, folder := range folders {
		if one, err := s.earliers.read(folder.Name()); err == nil {
			all = append(all, one)
		}
	}
	slices.SortFunc(all, func(a, b Earlier) int { return int(b.At - a.At) })
	return all, nil
}

func (e *earliers) read(id string) (Earlier, error) {
	folder, err := e.of(id)
	if err != nil {
		return Earlier{}, err
	}
	text, err := os.ReadFile(filepath.Join(folder, described)) //nolint:gosec // The folder is the app's own.
	var one Earlier
	if err != nil || json.Unmarshal(text, &one) != nil || one.ID != id {
		return Earlier{}, errGoneEarlier
	}
	return one, nil
}

// of returns the folder of one that is kept. Its name is a number, and never a way out of the app's own
// folder.
func (e *earliers) of(id string) (string, error) {
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		return "", errGoneEarlier
	}
	return filepath.Join(e.folder, id), nil
}

// RemoveEarlier removes the pictures of one that is kept, or of all of them if none is named.
func (s *Service) RemoveEarlier(id string) error {
	s.earliers.mu.Lock()
	defer s.earliers.mu.Unlock()
	if id == "" {
		return os.RemoveAll(s.earliers.folder)
	}
	folder, err := s.earliers.of(id)
	if err != nil {
		return err
	}
	return os.RemoveAll(folder)
}

// Compare takes a picture of the whole page in a pane, and says what differs from one that is kept.
func (s *Service) Compare(ctx context.Context, id string, pane int) (Compared, error) {
	page, err := s.page(pane)
	if err != nil {
		return Compared{}, err
	}
	s.earliers.mu.Lock()
	kept, err := s.earliers.read(id)
	s.earliers.mu.Unlock()
	if err != nil {
		return Compared{}, err
	}
	panes, places := s.Each()
	at := slices.IndexFunc(panes, func(one Pane) bool { return one.ID == pane })
	if at < 0 {
		return Compared{}, fmt.Errorf("there is no pane %d", pane)
	}
	size := Size{panes[at].Width, panes[at].Height}
	if !slices.Contains(kept.Sizes, size) {
		return Compared{}, errOtherSize
	}
	folder, err := s.earliers.of(id)
	if err != nil {
		return Compared{}, err
	}
	was, err := os.ReadFile(filepath.Join(folder, size.file())) //nolint:gosec // As above.
	if err != nil {
		return Compared{}, errGoneEarlier
	}
	now, _, err := page.whole(ctx)
	if err != nil {
		return Compared{}, err
	}
	compared, err := differences(was, now)
	if err != nil {
		return Compared{}, err
	}
	compared.Was, compared.Now = s.was.put(was), s.now.put(now)
	compared.Elsewhere = places[pane].Address != kept.Address
	return compared, nil
}

const (
	block     = 8   // What is compared at once, in pixels each way.
	near      = 3   // Blocks no further apart than this are one part.
	unseen    = 10  // How far a colour may be off, of 255, before anyone could see it.
	mostParts = 200 // More than these is a page that is another altogether.
)

// differences finds what differs between two pictures.
func differences(was, now []byte) (Compared, error) {
	before, err := pixelsOf(was)
	if err != nil {
		return Compared{}, err
	}
	after, err := pixelsOf(now)
	if err != nil {
		return Compared{}, err
	}
	all := before.Rect.Union(after.Rect)
	both := before.Rect.Intersect(after.Rect)
	across, down := (all.Dx()+block-1)/block, (all.Dy()+block-1)/block
	differs := make([]bool, across*down)
	count := 0
	for y := range down {
		for x := range across {
			part := image.Rect(x*block, y*block, (x+1)*block, (y+1)*block).Intersect(all)
			if !part.In(both) || !same(before, after, part) {
				differs[y*across+x] = true
				count++
			}
		}
	}
	made := Compared{
		WasSize: Size{before.Rect.Dx(), before.Rect.Dy()}, NowSize: Size{after.Rect.Dx(), after.Rect.Dy()},
		Boxes: []Box{}, Part: float64(count) / float64(max(len(differs), 1)),
	}
	for _, part := range together(differs, across) {
		if len(made.Boxes) == mostParts {
			made.More = true
			break
		}
		part = image.Rect(part.Min.X*block, part.Min.Y*block, part.Max.X*block, part.Max.Y*block).Intersect(all)
		made.Boxes = append(made.Boxes, Box{X: float64(part.Min.X), Y: float64(part.Min.Y), Width: float64(part.Dx()), Height: float64(part.Dy())})
	}
	return made, nil
}

func pixelsOf(file []byte) (*image.RGBA, error) {
	picture, _, err := image.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, fmt.Errorf("reading a picture: %w", err)
	}
	if pixels, is := picture.(*image.RGBA); is && pixels.Rect.Min == (image.Point{}) {
		return pixels, nil
	}
	pixels := image.NewRGBA(image.Rect(0, 0, picture.Bounds().Dx(), picture.Bounds().Dy()))
	draw.Draw(pixels, pixels.Rect, picture, picture.Bounds().Min, draw.Src)
	return pixels, nil
}

func same(before, after *image.RGBA, part image.Rectangle) bool {
	for y := part.Min.Y; y < part.Max.Y; y++ {
		from, to := before.PixOffset(part.Min.X, y), after.PixOffset(part.Min.X, y)
		one, other := before.Pix[from:from+4*part.Dx()], after.Pix[to:to+4*part.Dx()]
		if bytes.Equal(one, other) {
			continue
		}
		for i := range one {
			if off := int(one[i]) - int(other[i]); off > unseen || off < -unseen {
				return false
			}
		}
	}
	return true
}

// together makes parts of the blocks that are near each other, from the top of the page down.
func together(blocks []bool, across int) []image.Rectangle {
	if across == 0 {
		return nil
	}
	down := len(blocks) / across
	var parts []image.Rectangle
	for first, on := range blocks {
		if !on {
			continue
		}
		blocks[first] = false
		part := image.Rect(first%across, first/across, first%across+1, first/across+1)
		for open := []int{first}; len(open) > 0; {
			at := open[len(open)-1]
			open = open[:len(open)-1]
			x, y := at%across, at/across
			part = part.Union(image.Rect(x, y, x+1, y+1))
			for ny := max(0, y-near); ny <= min(down-1, y+near); ny++ {
				for nx := max(0, x-near); nx <= min(across-1, x+near); nx++ {
					if next := ny*across + nx; blocks[next] {
						blocks[next] = false
						open = append(open, next)
					}
				}
			}
		}
		parts = append(parts, part)
	}
	return parts
}
