package mic

import (
	"math"
	"sync"

	"github.com/gen2brain/malgo"
)

type Microphone struct {
	ctx          *malgo.AllocatedContext
	deviceConfig malgo.DeviceConfig
	stopFunc     func()
	volume       float64
	mu           sync.Mutex
	running      bool
}

func New() (*Microphone, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, func(message string) {
		// Log errors if needed
	})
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

func (m *Microphone) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return nil
	}

	// Callback to process audio samples
	onRecvFrames := func(pOutputSample, pInputSample []byte, framecount uint32) {
		// Calculate RMS (Root Mean Square) for volume
		// Input is S16 (16-bit signed integer)
		// We react to input (capture)

		// Convert bytes to int16 samples
		// Since we have 1 channel and S16, each sample is 2 bytes
		sampleCount := int(framecount)

		var sumSquares float64

		// Helper to read int16 from byte slice (assuming little endian usually for PC)
		// but we can just cast generally. Malgo provides raw bytes.
		// A cleaner way in Go with `unsafe` or `binary` package, but doing simple iteration here.
		// Note: pInputSample can be nil if not capturing, but we are capturing.

		if pInputSample == nil {
			return
		}

		// Iterate 2 bytes at a time
		for i := 0; i < len(pInputSample); i += 2 {
			if i+1 >= len(pInputSample) {
				break
			}
			val := int16(pInputSample[i]) | int16(pInputSample[i+1])<<8
			normalized := float64(val) / 32768.0 // Normalize to -1.0 to 1.0
			sumSquares += normalized * normalized
		}

		rms := math.Sqrt(sumSquares / float64(sampleCount))

		m.mu.Lock()
		m.volume = rms
		m.mu.Unlock()
	}

	deviceCallbacks := malgo.DeviceCallbacks{
		Data: onRecvFrames,
	}

	device, err := malgo.InitDevice(m.ctx.Context, m.deviceConfig, deviceCallbacks)
	if err != nil {
		return err
	}

	if err := device.Start(); err != nil {
		device.Uninit()
		return err
	}

	m.stopFunc = func() {
		device.Uninit()
	}
	m.running = true
	return nil
}

func (m *Microphone) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running && m.stopFunc != nil {
		m.stopFunc()
		m.running = false
	}
	if m.ctx != nil {
		m.ctx.Free()
	}
}

func (m *Microphone) GetVolume() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.volume
}
