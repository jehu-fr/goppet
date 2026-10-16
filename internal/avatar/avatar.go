// Package avatar loads the expression images for a pack and draws the current
// expression, scaled to fit the window and centered (plus an optional offset
// supplied by animations).
package avatar

import (
	"fmt"
	"image"
	_ "image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"goppet/internal/config"
	"goppet/internal/pack"
)

// Avatar holds the loaded expression images and the currently displayed one.
type Avatar struct {
	cfg     config.Config
	images  map[string]*ebiten.Image
	current string
}

// New loads all expression images referenced by the pack.
func New(p *pack.Pack) (*Avatar, error) {
	a := &Avatar{
		cfg:    p.Config,
		images: make(map[string]*ebiten.Image, len(p.Config.Expressions)),
	}

	for _, e := range p.Config.Expressions {
		img, _, err := ebitenutil.NewImageFromFileSystem(p.FS, e.Image)
		if err != nil {
			return nil, fmt.Errorf("avatar: load expression %q (%s): %w", e.Name, e.Image, err)
		}
		a.images[e.Name] = img
	}

	// Start on the idle expression if present, otherwise the first one.
	if name := a.cfg.ExpressionFor(true, false); name != "" {
		a.current = name
	} else {
		a.current = a.cfg.Expressions[0].Name
	}
	return a, nil
}

// SetExpression switches the displayed expression. Unknown names are ignored.
func (a *Avatar) SetExpression(name string) {
	if _, ok := a.images[name]; ok {
		a.current = name
	}
}

// Current returns the name of the displayed expression.
func (a *Avatar) Current() string { return a.current }

// Draw renders the current expression onto screen, scaled to fit and centered,
// shifted by the given pixel offset (used by animations such as floating).
func (a *Avatar) Draw(screen *ebiten.Image, offsetX, offsetY float64) {
	img := a.images[a.current]
	if img == nil {
		return
	}

	sw, sh := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	iw, ih := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	if iw == 0 || ih == 0 {
		return
	}

	scale := math.Min(sw/iw, sh/ih)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate((sw-iw*scale)/2+offsetX, (sh-ih*scale)/2+offsetY)

	screen.DrawImage(img, op)
}

// Bounds returns the pixel dimensions of the current expression image.
func (a *Avatar) Bounds() image.Rectangle {
	if img := a.images[a.current]; img != nil {
		return img.Bounds()
	}
	return image.Rectangle{}
}
