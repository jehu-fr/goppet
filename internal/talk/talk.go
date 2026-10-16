// Package talk implements microphone voice-activity detection with a hangover,
// independent of any audio backend or rendering code so it can be tested
// anywhere.
package talk

import "time"

// Detector decides whether the character is "talking" from a smoothed input
// level. Crossing the threshold starts talking immediately; once the level
// drops back below it, talking lingers for the configured hangover so brief
// pauses between words do not make the mouth flicker. A hangover of 0 closes
// the instant the level drops.
type Detector struct {
	threshold float64
	hangover  time.Duration

	talking   bool
	hangTimer time.Duration
}

// New returns a Detector. A negative hangover is treated as 0.
func New(threshold float64, hangover time.Duration) *Detector {
	if hangover < 0 {
		hangover = 0
	}
	return &Detector{threshold: threshold, hangover: hangover}
}

// Update advances the detector by dt using the current smoothed level.
func (d *Detector) Update(level float64, dt time.Duration) {
	if level > d.threshold {
		d.talking = true
		d.hangTimer = 0
		return
	}
	if !d.talking {
		return
	}
	d.hangTimer += dt
	if d.hangTimer >= d.hangover {
		d.talking = false
		d.hangTimer = 0
	}
}

// Talking reports whether the character is currently talking.
func (d *Detector) Talking() bool { return d.talking }
