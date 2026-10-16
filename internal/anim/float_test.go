package anim

import (
	"math"
	"testing"
	"time"

	"goppet/internal/config"
)

func TestFloatOffset(t *testing.T) {
	f := NewFloat(config.FloatConfig{Enabled: true, Amplitude: 10, Speed: 0.25})

	if _, y := f.Offset(); math.Abs(y) > 1e-9 {
		t.Errorf("offset at t=0 = %v, want 0", y)
	}

	// speed 0.25 => period 4s; after 1s the sine is at its peak.
	f.Update(time.Second)
	if _, y := f.Offset(); math.Abs(y-10) > 1e-6 {
		t.Errorf("offset at t=1s = %v, want 10", y)
	}
}

func TestFloatDisabled(t *testing.T) {
	f := NewFloat(config.FloatConfig{Enabled: false, Amplitude: 10, Speed: 1})
	f.Update(time.Second)
	if x, y := f.Offset(); x != 0 || y != 0 {
		t.Errorf("disabled offset = (%v, %v), want (0, 0)", x, y)
	}
}
