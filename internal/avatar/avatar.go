package avatar

import (
	"image"
	_ "image/png"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// State represents the combination of eyes and mouth
type State int

const (
	StateClosedEyesClosedMouth State = iota
	StateOpenEyesClosedMouth
	StateClosedEyesOpenMouth
	StateOpenEyesOpenMouth
)

type Avatar struct {
	images       map[State]*ebiten.Image
	currentState State

	// Blink logic
	blinkTimer    int
	blinkInterval int
	isBlinking    bool
	blinkDuration int // How long eyes stay closed

	// Talking logic
	isTalking bool
	threshold float64
}

func New(placeholderDir string) (*Avatar, error) {
	a := &Avatar{
		images:        make(map[State]*ebiten.Image),
		blinkDuration: 10,   // frames (at 60TPS, ~160ms)
		threshold:     0.02, // Adjust sensitivity
	}
	a.resetBlinkTimer()

	// Load images
	// Mapping filenames based on user's placeholder directory content
	// "Kass boca abierta ojos abiertos .png" -> Open Mouth, Open Eyes
	// "Kass boca abierta ojos cerrados .png" -> Open Mouth, Closed Eyes
	// "Kass boca cerrada ojos abiertos .png" -> Closed Mouth, Open Eyes
	// "Kass boca cerrada ojos cerrados.png" -> Closed Mouth, Closed Eyes
	// Also supporting the other naming convention found in the dir just in case

	files := map[State][]string{
		StateOpenEyesOpenMouth:     {"Kass boca abierta ojos abiertos .png", "openmouth_openeyes.png"},
		StateClosedEyesOpenMouth:   {"Kass boca abierta ojos cerrados .png", "openmouth_closedeyes.png"},
		StateOpenEyesClosedMouth:   {"Kass boca cerrada ojos abiertos .png", "closedmouth_openeyes.png"},
		StateClosedEyesClosedMouth: {"Kass boca cerrada ojos cerrados.png", "closedmouth_closedeyes.png"},
	}

	for state, potentialNames := range files {
		var img *ebiten.Image

		loaded := false
		for _, name := range potentialNames {
			fullPath := filepath.Join(placeholderDir, name)
			// Check if exists
			if _, err := os.Stat(fullPath); err == nil {
				img, _, err = ebitenutil.NewImageFromFile(fullPath)
				if err != nil {
					log.Printf("Failed to load image %s: %v", name, err)
					continue
				}
				loaded = true
				break
			}
		}
		if !loaded {
			// Create a fallback placeholder image if not found
			img = ebiten.NewImage(200, 200)
			img.Fill(image.Black) // Placeholder color
			log.Printf("Warning: Could not load image for state %d", state)
		}
		a.images[state] = img
	}

	return a, nil
}

func (a *Avatar) resetBlinkTimer() {
	// Random interval between 2 and 6 seconds (assuming 60 TPS)
	a.blinkInterval = 120 + rand.Intn(240)
	a.blinkTimer = 0
	a.isBlinking = false
}

func (a *Avatar) Update(micLevel float64) error {
	// Talking logic
	a.isTalking = micLevel > a.threshold

	// Blink logic
	a.blinkTimer++
	if !a.isBlinking {
		if a.blinkTimer >= a.blinkInterval {
			a.isBlinking = true
			a.blinkTimer = 0
		}
	} else {
		if a.blinkTimer >= a.blinkDuration {
			a.resetBlinkTimer()
		}
	}

	// Determine State
	// 4 Combinations:
	// Talking (Open Mouth) + Blinking (Closed Eyes)
	// Talking (Open Mouth) + Not Blinking (Open Eyes)
	// Silent (Closed Mouth) + Blinking (Closed Eyes)
	// Silent (Closed Mouth) + Not Blinking (Open Eyes)

	if a.isTalking {
		if a.isBlinking {
			a.currentState = StateClosedEyesOpenMouth
		} else {
			a.currentState = StateOpenEyesOpenMouth
		}
	} else {
		if a.isBlinking {
			a.currentState = StateClosedEyesClosedMouth
		} else {
			a.currentState = StateOpenEyesClosedMouth
		}
	}

	return nil
}

func (a *Avatar) Draw(screen *ebiten.Image) {
	img := a.images[a.currentState]
	if img == nil {
		return
	}

	// Calculate scale to fit the window while maintaining aspect ratio
	sw, sh := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	iw, ih := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())

	scale := math.Min(sw/iw, sh/ih)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)

	// Center the image
	// The scaled image dimensions
	siw, sih := iw*scale, ih*scale
	op.GeoM.Translate((sw-siw)/2, (sh-sih)/2)

	screen.DrawImage(img, op)
}
