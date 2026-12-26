package panes

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"math"
	"slices"
	"sort"
	"sync"
	"time"
)

// Flashing is what flashed in a pane while it was watched (WCAG 2.3.1).
type Flashing struct {
	Problem string  `json:"problem"` // Why it couldn't be watched, as a Shape has it, or "unseen" if it is out of sight.
	Seconds float64 `json:"seconds"` // For how long it was watched,
	Rate    float64 `json:"rate"`    // and how many pictures there were in a second of what moved. None if nothing did.
	Flashes []Flash `json:"flashes"` // The worst first.
}

// Flash is one part of a page that flashes.
type Flash struct {
	Layer int     `json:"layer"` // Of the smallest element that holds it, or zero.
	Name  string  `json:"name"`
	Text  string  `json:"text"`
	Box   Box     `json:"box"`   // In the pane's pixels.
	Often float64 `json:"often"` // How many times in its worst second. Dark and light again are one.
	Red   bool    `json:"red"`   // Whether it goes to a strong red and back, which is worse than any other colour.
	// Whether it is more than three times in a second, over so much of what is looked at that it counts.
	Bad bool `json:"bad"`
}

const (
	watchedFor = 5 * time.Second
	// A flash is a change of a tenth of how light white is, and back, where the darker of them isn't very
	// light itself.
	flashes, pale = 0.1, 0.8
	// These are of what the eye sees at once: a quarter of 341 by 256 pixels, anywhere on a page.
	viewWide, viewTall = 341, 256
	viewShare          = 0.25
	often              = 6 // How many changes there may be in a second: three there and back.
	grain              = 8 // How many of a picture's pixels are taken together, each way.
)

// pictured is a picture of the browser's stream, and when it was drawn, in seconds.
type pictured struct {
	at   float64
	data []byte
}

// watcher collects the pictures of a pane while it is watched.
type watcher struct {
	mu  sync.Mutex
	all []pictured
}

func (w *watcher) take(at float64, data []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.all = append(w.all, pictured{at, data})
}

// Flashes watches a pane for a few seconds, and says what flashes in it.
func (s *Service) Flashes(ctx context.Context, id int) (Flashing, error) {
	found := Flashing{Flashes: []Flash{}}
	page, err := s.page(id)
	if err != nil {
		return found, err
	}
	page.mu.Lock()
	streaming, pane := page.streaming, page.pane
	page.mu.Unlock()
	if !streaming || page.asleep.Load() {
		found.Problem = "unseen"
		return found, nil
	}
	if page.where.crashed.Load() {
		found.Problem = "crashed"
		return found, nil
	}
	seen := &watcher{}
	page.watcher.Store(seen)
	page.pacer.rouse()
	began := time.Now()
	select {
	case <-ctx.Done():
	case <-time.After(watchedFor):
	}
	page.watcher.CompareAndSwap(seen, nil)
	if ctx.Err() != nil {
		return found, ctx.Err()
	}
	found.Seconds = math.Round(time.Since(began).Seconds())
	seen.mu.Lock()
	all := seen.all
	seen.mu.Unlock()
	found.Rate = rate(all)
	looks, size := glances(all)
	found.Flashes = flashing(looks, size.X/grain, float64(pane.Width)*grain/float64(max(1, size.X)))
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	for i := range found.Flashes {
		one := &found.Flashes[i]
		_ = page.inWorld(ctx, "holding", one, one.Box) // Without it there is still where it is.
	}
	return found, nil
}

// rate returns how many pictures came in a second while anything moved.
func rate(all []pictured) float64 {
	var gaps []float64
	for i := 1; i < len(all); i++ {
		if gap := all[i].at - all[i-1].at; gap > 0 && gap < 0.5 {
			gaps = append(gaps, gap)
		}
	}
	if len(gaps) == 0 {
		return 0
	}
	sort.Float64s(gaps)
	return math.Round(1 / gaps[len(gaps)/2])
}

// lit is how light and how red each part of a picture is, row by row.
type lit struct {
	at    float64
	parts []shade
}

type shade struct {
	light float64 // From 0 to 1, as WCAG measures it.
	u, v  float64 // Its colour, in CIE 1976 UCS.
	red   bool    // Whether it is mostly red light.
}

// glances looks at the pictures, and says how large they are. Those of another size than the first are left out.
func glances(all []pictured) ([]lit, image.Point) {
	looks := make([]lit, len(all))
	sizes := make([]image.Point, len(all))
	var each sync.WaitGroup
	next := make(chan int)
	for range 4 {
		each.Go(func() {
			for i := range next {
				picture, err := jpeg.Decode(bytes.NewReader(all[i].data))
				if err != nil {
					continue
				}
				if of, is := picture.(*image.YCbCr); is {
					looks[i], sizes[i] = lit{all[i].at, shades(of)}, of.Bounds().Size()
				}
			}
		})
	}
	for i := range all {
		next <- i
	}
	close(next)
	each.Wait()
	first := slices.IndexFunc(looks, func(one lit) bool { return one.parts != nil })
	if first < 0 {
		return nil, image.Point{}
	}
	size := sizes[first]
	kept := looks[:0]
	for i, one := range looks {
		if one.parts != nil && sizes[i] == size {
			kept = append(kept, one)
		}
	}
	return kept, size
}

var straight = func() (table [256]float64) {
	for i := range table {
		part := float64(i) / 255
		if part <= 0.04045 {
			table[i] = part / 12.92
		} else {
			table[i] = math.Pow((part+0.055)/1.055, 2.4)
		}
	}
	return table
}()

func shades(of *image.YCbCr) []shade {
	bounds := of.Bounds()
	wide, tall := bounds.Dx()/grain, bounds.Dy()/grain
	all := make([]shade, 0, wide*tall)
	for row := range tall {
		for column := range wide {
			var r, g, b float64
			const step = 2
			for y := 0; y < grain; y += step {
				for x := 0; x < grain; x += step {
					red, green, blue, _ := of.YCbCrAt(bounds.Min.X+column*grain+x, bounds.Min.Y+row*grain+y).RGBA()
					r += straight[red>>8]
					g += straight[green>>8]
					b += straight[blue>>8]
				}
			}
			const count = (grain / step) * (grain / step)
			all = append(all, shadeOf(r/count, g/count, b/count))
		}
	}
	return all
}

func shadeOf(r, g, b float64) shade {
	x := 0.4124*r + 0.3576*g + 0.1805*b
	y := 0.2126*r + 0.7152*g + 0.0722*b
	z := 0.0193*r + 0.1192*g + 0.9505*b
	one := shade{light: y}
	if sum := x + 15*y + 3*z; sum > 0.01 {
		one.u, one.v = 4*x/sum, 9*y/sum
		one.red = r/(r+g+b) >= 0.8
	}
	return one
}

// changes counts how often one part of the pictures goes from dark to light or back, and to a strong red
// or back, in its worst second.
func changes(looks []lit, part int) (light, red int) {
	var lights, reds []float64
	low, high := looks[0].parts[part].light, looks[0].parts[part].light
	last := looks[0].parts[part]
	way := 0
	for _, look := range looks[1:] {
		now := look.parts[part]
		low, high = min(low, now.light), max(high, now.light)
		if way != -1 && high-now.light >= flashes && now.light < pale {
			way = -1
			low = now.light
			lights = append(lights, look.at)
		} else if way != 1 && now.light-low >= flashes && low < pale {
			way = 1
			high = now.light
			lights = append(lights, look.at)
		}
		if now.red != last.red && math.Hypot(now.u-last.u, now.v-last.v) > 0.2 {
			reds = append(reds, look.at)
			last = now
		}
	}
	return worst(lights), worst(reds)
}

// worst returns how many of these are within one second at most.
func worst(times []float64) int {
	most, from := 0, 0
	for to := range times {
		for times[to]-times[from] > 0.98 { // Pictures don't come on time to the hundredth.
			from++
		}
		most = max(most, to-from+1)
	}
	return most
}

// flashing finds the parts of a pane that flash. A picture has wide parts in a row, and each is so many of
// the pane's pixels each way.
func flashing(looks []lit, wide int, size float64) []Flash {
	if len(looks) < 2 || wide == 0 {
		return []Flash{}
	}
	parts := len(looks[0].parts)
	tall := parts / wide
	counts, reds := make([]int, parts), make([]bool, parts)
	for part := range parts {
		light, red := changes(looks, part)
		counts[part], reds[part] = max(light, red), red >= 4
	}
	bad := tooMany(counts, wide, tall, size)

	// What flashes side by side is one.
	all := []Flash{}
	been := make([]bool, parts)
	for start := range parts {
		if been[start] || counts[start] < 4 {
			continue
		}
		been[start] = true
		one := Flash{}
		left, top, right, bottom := wide, tall, 0, 0
		for queue := []int{start}; len(queue) > 0; queue = queue[1:] {
			at := queue[0]
			x, y := at%wide, at/wide
			left, top, right, bottom = min(left, x), min(top, y), max(right, x+1), max(bottom, y+1)
			one.Often = max(one.Often, float64(counts[at])/2)
			one.Red = one.Red || reds[at]
			one.Bad = one.Bad || bad[at]
			for ny := max(0, y-1); ny <= min(tall-1, y+1); ny++ {
				for nx := max(0, x-1); nx <= min(wide-1, x+1); nx++ {
					if beside := ny*wide + nx; !been[beside] && counts[beside] >= 4 {
						been[beside] = true
						queue = append(queue, beside)
					}
				}
			}
		}
		one.Box = Box{float64(left) * size, float64(top) * size, float64(right-left) * size, float64(bottom-top) * size}
		all = append(all, one)
	}
	slices.SortStableFunc(all, func(a, b Flash) int {
		switch {
		case a.Bad != b.Bad && a.Bad:
			return -1
		case a.Bad != b.Bad:
			return 1
		}
		return int(2 * (b.Often - a.Often))
	})
	const some = 20
	return all[:min(some, len(all))]
}

// tooMany returns the parts that change too often, together with enough others that the eye sees at once.
func tooMany(counts []int, wide, tall int, size float64) []bool {
	// How many there are above and to the left of each corner.
	sums := make([]int, (wide+1)*(tall+1))
	for y := range tall {
		for x := range wide {
			own := 0
			if counts[y*wide+x] > often {
				own = 1
			}
			sums[(y+1)*(wide+1)+x+1] = own + sums[y*(wide+1)+x+1] + sums[(y+1)*(wide+1)+x] - sums[y*(wide+1)+x]
		}
	}
	bad := make([]bool, len(counts))
	across, down := max(1, int(viewWide/size)), max(1, int(viewTall/size))
	enough := int(math.Ceil(viewWide * viewTall * viewShare / (size * size)))
	for y := 0; y == 0 || y+down <= tall; y++ {
		for x := 0; x == 0 || x+across <= wide; x++ {
			right, bottom := min(wide, x+across), min(tall, y+down)
			held := sums[bottom*(wide+1)+right] - sums[y*(wide+1)+right] - sums[bottom*(wide+1)+x] + sums[y*(wide+1)+x]
			if held < enough {
				continue
			}
			for row := y; row < bottom; row++ {
				for column := x; column < right; column++ {
					if at := row*wide + column; counts[at] > often {
						bad[at] = true
					}
				}
			}
		}
	}
	return bad
}
