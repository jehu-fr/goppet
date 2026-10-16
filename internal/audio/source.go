// Package mic captures the microphone input level.
//
// The concrete backend is chosen per platform:
//   - Windows: a pure-Go WinMM "waveIn" implementation (no cgo, so the whole
//     player cross-compiles with CGO_ENABLED=0).
//   - Other platforms with cgo: gen2brain/malgo.
//   - Everything else: a silent stub, so all platforms still build.
package mic

// Source provides a normalized microphone input level.
type Source interface {
	// Level returns the current input level, roughly in [0, 1].
	Level() float64
	// Close releases the capture device.
	Close() error
}
