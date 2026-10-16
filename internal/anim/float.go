// Package anim provides idle animation behaviors. Animations are intentionally
// small and composable so more can be layered in later (scripted reactions,
// breathing, etc.).
package anim

import (
	"math"
	"time"

	"goppet/internal/config"
)

// Float moves an element up and down with a sine wave.
type Float struct {
	enabled   bool
	amplitude float64
	speed     float64
	t         float64
}

// NewFloat creates a float animation from configuration.
func NewFloat(cfg config.FloatConfig) *Float {
	return &Float{
		enabled:   cfg.Enabled,
		amplitude: cfg.Amplitude,
		speed:     cfg.Speed,
	}
}

// Enabled reports whether the animation is active.
func (f *Float) Enabled() bool { return f.enabled }

// Update advances the animation by dt.
func (f *Float) Update(dt time.Duration) {
	if !f.enabled {
		return
	}
	f.t += dt.Seconds()
}

// Offset returns the current pixel offset (always horizontal-zero).
func (f *Float) Offset() (float64, float64) {
	if !f.enabled {
		return 0, 0
	}
	y := math.Sin(f.t*f.speed*2*math.Pi) * f.amplitude
	return 0, y
}
