//go:build !windows && cgo

package mic

import (
	"math"
	"sync"

	"github.com/gen2brain/malgo"
)

// This is the optional development backend for non-Windows platforms. It uses
// malgo (cgo), so it is only compiled when cgo is available. The shipped
// Windows build uses the pure-Go backend in mic_windows.go instead.

// Microphone captures audio through malgo.
type Microphone struct {
	ctx          *malgo.AllocatedContext
	deviceConfig malgo.DeviceConfig
	stopFunc     func()
	volume       float64
	mu           sync.Mutex
	running      bool
}

// New initializes the malgo context.
func New() (*Microphone, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, func(message string) {})
	if err != nil {
		return nil, err
	}

	deviceConfig := malgo.DefaultDeviceConfig(malgo.Duplex)
	deviceConfig.Capture.Format = malgo.FormatS16
	deviceConfig.Capture.Channels = 1
	deviceConfig.Playback.Format = malgo.FormatS16
	deviceConfig.Playback.Channels = 1
	deviceConfig.SampleRate = 44100
	deviceConfig.Alsa.NoMMap = 1

	return &Microphone{
		ctx:          ctx,
		deviceConfig: deviceConfig,
	}, nil
}

// Start begins capturing audio.
func (m *Microphone) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return nil
	}

	onRecvFrames := func(pOutputSample, pInputSample []byte, framecount uint32) {
		if pInputSample == nil {
			return
		}

		sampleCount := int(framecount)
		var sumSquares float64
		for i := 0; i+1 < len(pInputSample); i += 2 {
			val := int16(pInputSample[i]) | int16(pInputSample[i+1])<<8
			normalized := float64(val) / 32768.0
			sumSquares += normalized * normalized
		}

		rms := math.Sqrt(sumSquares / float64(sampleCount))

		m.mu.Lock()
		m.volume = rms
		m.mu.Unlock()
	}

	device, err := malgo.InitDevice(m.ctx.Context, m.deviceConfig, malgo.DeviceCallbacks{Data: onRecvFrames})
	if err != nil {
		return err
	}

	if err := device.Start(); err != nil {
		device.Uninit()
		return err
	}

	m.stopFunc = func() { device.Uninit() }
	m.running = true
	return nil
}

// Level returns the latest RMS level in [0, 1].
func (m *Microphone) Level() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.volume
}

// Close stops capture and frees the context.
func (m *Microphone) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running && m.stopFunc != nil {
		m.stopFunc()
		m.running = false
	}
	if m.ctx != nil {
		m.ctx.Free()
		m.ctx = nil
	}
	return nil
}
