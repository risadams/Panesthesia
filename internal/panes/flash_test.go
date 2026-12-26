package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHowOftenItFlashes(t *testing.T) {
	const wide, tall, size = 80, 60, 8 // 640 by 480.
	white, grey, black, red := shadeOf(1, 1, 1), shadeOf(0.9, 0.9, 0.9), shadeOf(0, 0, 0), shadeOf(0.2, 0, 0)
	dark := shadeOf(0.0425, 0.0425, 0.0425) // As light as that red.
	// So many times a second, over a box of so many parts each way, between two shades.
	of := func(times float64, across, down int, one, other shade) []Flash {
		var looks []lit
		for i := range 180 {
			at := float64(i) / 60
			parts := make([]shade, wide*tall)
			for n := range parts {
				parts[n] = one
				if n%wide < across && n/wide < down && int(at*times*2)%2 == 1 {
					parts[n] = other
				}
			}
			looks = append(looks, lit{at, parts})
		}
		return flashing(looks, wide, size)
	}
	for _, one := range []struct {
		name string
		got  []Flash
		want string
	}{
		{"five times a second, large", of(5, 40, 30, white, black), "[{5 false true 320 240}]"},
		{"three times a second, large", of(3, 40, 30, white, black), "[{3 false false 320 240}]"},
		{"five times a second, small", of(5, 10, 10, white, black), "[{5 false false 80 80}]"},
		{"once a second", of(1, 40, 30, white, black), "[]"},
		{"between two that are light", of(5, 40, 30, white, grey), "[]"},
		{"to a red that is no lighter", of(5, 40, 30, dark, red), "[{5 true true 320 240}]"},
	} {
		got := []string{}
		for _, flash := range one.got {
			got = append(got, fmt.Sprintf("{%v %v %v %v %v}", flash.Often, flash.Red, flash.Bad, flash.Box.Width, flash.Box.Height))
		}
		if fmt.Sprint(got) != one.want {
			t.Errorf("%s: %v, not %s", one.name, got, one.want)
		}
	}
}

func TestWhatFlashesInAPane(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><style>
			body { margin: 0; background: #fff; height: 100vh } div { position: absolute; background: #000 }
			@keyframes quick { 50% { background: #fff } } @keyframes slow { 50% { background: #fff } } @keyframes fade { 50% { background: #111 } }
			#quick { left: 40px; top: 40px; width: 300px; height: 300px; animation: quick 0.2s steps(1) infinite }
			#slow { left: 40px; top: 400px; width: 300px; height: 100px; animation: slow 2s steps(1) infinite }
			#faint { left: 40px; top: 550px; width: 300px; height: 100px; animation: fade 0.2s steps(1) infinite }</style>
			<div id="quick">Sale</div><div id="slow"></div><div id="faint"></div>`))
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	if found, err := s.Flashes(ctx, 1); err != nil || found.Problem != "unseen" {
		t.Errorf("out of sight it is %+v, %v", found, err)
	}
	if err := s.Show(ctx, 1, 390, 844, 1); err != nil {
		t.Fatal(err)
	}
	found, err := s.Flashes(ctx, 1)
	if err != nil || found.Problem != "" || found.Seconds != 5 {
		t.Fatalf("%+v, %v", found, err)
	}
	if len(found.Flashes) != 1 {
		t.Fatalf("%+v flash", found.Flashes)
	}
	one := found.Flashes[0]
	if one.Name != "div#quick" || !one.Bad || one.Often < 4 || one.Often > 5.5 || one.Box.Width < 280 || one.Box.Width > 320 || one.Text != "Sale" {
		t.Errorf("what flashes is %+v, at %v pictures a second", one, found.Rate)
	}
}
