package main

import (
	"embed"
	"flag"
	"fmt"
	"image/color"
	"io/fs"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	mic "goppet/internal/audio"
	"goppet/internal/avatar"
	"goppet/internal/control"
	"goppet/internal/input"
	"goppet/internal/pack"
)

//go:embed pack
var embeddedPack embed.FS

var (
	flagPack  = flag.String("pack", "", "path to a pack directory (overrides the embedded pack)")
	flagDebug = flag.Bool("debug", false, "show a debug overlay")
)

type game struct {
	mic         mic.Source
	ctrl        *control.Controller
	kb          *input.Keyboard
	debug       bool
	transparent bool
	background  color.Color
	last        time.Time
}

func (g *game) Update() error {
	now := time.Now()
	dt := now.Sub(g.last)
	if g.last.IsZero() || dt <= 0 || dt > time.Second {
		dt = time.Second / 60
	}
	g.last = now

	for _, ev := range g.kb.Poll() {
		if ev.Release {
			g.ctrl.ClearOverride()
		} else {
			g.ctrl.Trigger(ev.Target, ev.Hold)
		}
	}

	g.ctrl.Update(dt, g.mic.Level())
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	if g.transparent {
		screen.Clear()
	} else {
		screen.Fill(g.background)
	}
	g.ctrl.Draw(screen)
	if g.debug {
		ebitenutil.DebugPrint(screen, fmt.Sprintf(
			"fps:        %.0f\nlevel:      %.4f\nexpression: %s\ntalking:    %v\nmouth:      %v\nblinking:   %v",
			ebiten.ActualFPS(), g.ctrl.Level(), g.ctrl.Expression(), g.ctrl.Talking(), g.ctrl.MouthOpen(), g.ctrl.Blinking(),
		))
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func main() {
	flag.Parse()
	log.SetFlags(0)

	p, err := loadPack(*flagPack)
	if err != nil {
		log.Fatal(err)
	}

	source := openMicrophone()
	defer source.Close()

	av, err := avatar.New(p)
	if err != nil {
		log.Fatal(err)
	}
	ctrl := control.New(p.Config, av)

	if p.Config.Control.HTTP.Enabled {
		srv, err := ctrl.StartHTTP(p.Config.Control.HTTP)
		if err != nil {
			log.Printf("http trigger API disabled: %v", err)
		} else {
			defer srv.Close()
			log.Printf("http trigger API listening on %s", p.Config.Control.HTTP.Addr)
		}
	}

	configureWindow(p)

	g := &game{
		mic:         source,
		ctrl:        ctrl,
		kb:          input.NewKeyboard(input.BindingsFromConfig(p.Config.Triggers)),
		debug:       *flagDebug,
		transparent: p.Config.Window.Transparent,
		background:  parseColor(p.Config.Window.Background),
	}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

func loadPack(dir string) (*pack.Pack, error) {
	fsys, err := packFS(dir)
	if err != nil {
		return nil, err
	}
	return pack.Open(fsys)
}

func packFS(dir string) (fs.FS, error) {
	if dir != "" {
		return os.DirFS(dir), nil
	}
	return fs.Sub(embeddedPack, "pack")
}

func openMicrophone() mic.Source {
	m, err := mic.New()
	if err != nil {
		log.Printf("microphone unavailable: %v (continuing without audio input)", err)
		return silentSource{}
	}
	if err := m.Start(); err != nil {
		log.Printf("microphone failed to start: %v (continuing without audio input)", err)
		return m
	}
	return m
}

func configureWindow(p *pack.Pack) {
	w := p.Config.Window
	ebiten.SetWindowSize(w.Width, w.Height)
	ebiten.SetWindowTitle(w.Title)
	if w.Resizable {
		ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	}
	ebiten.SetWindowFloating(w.AlwaysOnTop)
	if w.Transparent {
		ebiten.SetScreenTransparent(true)
	}
	ebiten.SetTPS(60)
}

// silentSource is used when no microphone backend is available.
type silentSource struct{}

func (silentSource) Level() float64 { return 0 }
func (silentSource) Close() error   { return nil }

// parseColor parses "#rrggbb" / "#rgb" / "#rrggbbaa" (with or without the
// leading '#'). Unparseable values fall back to opaque black.
func parseColor(s string) color.RGBA {
	fallback := color.RGBA{A: 0xff}
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if s == "" {
		return fallback
	}
	if len(s) == 3 {
		// Expand shorthand (#abc -> #aabbcc).
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 && len(s) != 8 {
		log.Printf("invalid background color; using black")
		return fallback
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		log.Printf("invalid background color %q; using black", s)
		return fallback
	}
	if len(s) == 6 {
		return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
	}
	return color.RGBA{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}
}
