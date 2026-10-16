//go:build !windows && !cgo

package mic

// This stub keeps the package buildable on platforms where no capture backend
// is available (e.g. a cgo-disabled Linux build). It reports silence.

// Microphone is a no-op capture device.
type Microphone struct{}

// New returns a silent microphone.
func New() (*Microphone, error) { return &Microphone{}, nil }

// Start does nothing.
func (m *Microphone) Start() error { return nil }

// Level always returns 0.
func (m *Microphone) Level() float64 { return 0 }

// Close does nothing.
func (m *Microphone) Close() error { return nil }
