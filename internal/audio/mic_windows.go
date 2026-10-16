//go:build windows

package mic

import (
	"fmt"
	"math"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// This file implements microphone capture using the legacy WinMM "waveIn" API.
// It is deliberately dependency-free (pure Go) so the player can be
// cross-compiled to Windows from Linux/macOS without a C toolchain.
//
// waveIn is old, but it is present on every Windows version and is more than
// adequate for detecting a voice level. If per-device selection or low-latency
// capture is ever needed, this can be swapped for a WASAPI backend behind the
// same Source interface.

const (
	waveMapper       = 0xFFFFFFFF
	callbackFunction = 0x00030000
	waveFormatPCM    = 1
	wimData          = 0x03C0
	mmSysErrNoError  = 0
	sampleRate       = 44100
	captureChannels  = 1
	captureBits      = 16
	bufferSamples    = 1024
	bufferCount      = 4
)

// waveFormatEx mirrors the Win32 WAVEFORMATEX structure.
type waveFormatEx struct {
	FormatTag      uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	BitsPerSample  uint16
	Size           uint16
}

// waveHdr mirrors the Win32 WAVEHDR structure.
type waveHdr struct {
	Data          unsafe.Pointer
	BufferLength  uint32
	BytesRecorded uint32
	User          uintptr
	Flags         uint32
	Loops         uint32
	Next          uintptr
	Reserved      uintptr
}

var (
	winmm                     = syscall.NewLazyDLL("winmm.dll")
	procWaveInOpen            = winmm.NewProc("waveInOpen")
	procWaveInPrepareHeader   = winmm.NewProc("waveInPrepareHeader")
	procWaveInUnprepareHeader = winmm.NewProc("waveInUnprepareHeader")
	procWaveInAddBuffer       = winmm.NewProc("waveInAddBuffer")
	procWaveInStart           = winmm.NewProc("waveInStart")
	procWaveInStop            = winmm.NewProc("waveInStop")
	procWaveInReset           = winmm.NewProc("waveInReset")
	procWaveInClose           = winmm.NewProc("waveInClose")

	// active is the microphone the waveIn callback should feed. There is only
	// ever one capture device in this application. It is accessed from the
	// Go thread and the WinMM callback thread, so it is atomic.
	active atomic.Pointer[Microphone]
)

// Microphone is a WinMM waveIn capture device.
type Microphone struct {
	hwi     uintptr
	headers []*waveHdr
	buffers [][]byte
	level   uint64 // math.Float64bits of the latest RMS level
	closed  atomic.Bool
}

// New returns an unopened microphone. Call Start to begin capture.
func New() (*Microphone, error) {
	return &Microphone{}, nil
}

// Start opens the default capture device and begins streaming.
func (m *Microphone) Start() error {
	blockAlign := captureChannels * captureBits / 8
	bufBytes := bufferSamples * blockAlign

	wfx := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       captureChannels,
		SamplesPerSec:  sampleRate,
		AvgBytesPerSec: uint32(sampleRate * blockAlign),
		BlockAlign:     uint16(blockAlign),
		BitsPerSample:  captureBits,
	}

	active.Store(m)

	var hwi uintptr
	r, _, _ := procWaveInOpen.Call(
		uintptr(unsafe.Pointer(&hwi)),
		uintptr(waveMapper),
		uintptr(unsafe.Pointer(&wfx)),
		syscall.NewCallback(waveInProc),
		0,
		uintptr(callbackFunction),
	)
	if r != mmSysErrNoError {
		active.Store(nil)
		return fmt.Errorf("mic: waveInOpen failed with code %d", r)
	}
	m.hwi = hwi

	for i := 0; i < bufferCount; i++ {
		buf := make([]byte, bufBytes)
		hdr := &waveHdr{
			Data:         unsafe.Pointer(&buf[0]),
			BufferLength: uint32(bufBytes),
		}

		if r, _, _ = procWaveInPrepareHeader.Call(hwi, uintptr(unsafe.Pointer(hdr)), unsafe.Sizeof(*hdr)); r != mmSysErrNoError {
			m.cleanup()
			return fmt.Errorf("mic: waveInPrepareHeader failed with code %d", r)
		}
		if r, _, _ = procWaveInAddBuffer.Call(hwi, uintptr(unsafe.Pointer(hdr)), unsafe.Sizeof(*hdr)); r != mmSysErrNoError {
			m.cleanup()
			return fmt.Errorf("mic: waveInAddBuffer failed with code %d", r)
		}

		m.headers = append(m.headers, hdr)
		m.buffers = append(m.buffers, buf)
	}

	if r, _, _ = procWaveInStart.Call(hwi); r != mmSysErrNoError {
		m.cleanup()
		return fmt.Errorf("mic: waveInStart failed with code %d", r)
	}
	return nil
}

// waveInProc is the waveIn callback. It runs on a thread owned by WinMM, so it
// only does the minimum amount of work: compute an RMS level and recycle the
// buffer. It is registered once via syscall.NewCallback. The pointer parameters
// are declared as unsafe.Pointer (supported by the runtime callback machinery)
// so no uintptr round-trip is needed for them.
func waveInProc(hwi, uMsg, dwInstance uintptr, dwParam1 unsafe.Pointer, dwParam2 uintptr) uintptr {
	if uMsg != wimData {
		return 0
	}
	m := active.Load()
	if m == nil || m.closed.Load() {
		return 0
	}

	hdr := (*waveHdr)(dwParam1)
	if hdr.Data != nil && hdr.BytesRecorded >= 2 {
		n := int(hdr.BytesRecorded) / 2
		samples := unsafe.Slice((*int16)(hdr.Data), n)
		var sum float64
		for _, s := range samples {
			v := float64(s) / 32768.0
			sum += v * v
		}
		m.setLevel(math.Sqrt(sum / float64(n)))
	}

	if !m.closed.Load() {
		procWaveInAddBuffer.Call(hwi, uintptr(dwParam1), unsafe.Sizeof(waveHdr{}))
	}
	return 0
}

func (m *Microphone) setLevel(v float64) {
	atomic.StoreUint64(&m.level, math.Float64bits(v))
}

// Level returns the latest RMS level in [0, 1].
func (m *Microphone) Level() float64 {
	return math.Float64frombits(atomic.LoadUint64(&m.level))
}

func (m *Microphone) cleanup() {
	if m.hwi == 0 {
		return
	}
	// Stop the callback from recycling buffers before we tear them down.
	m.closed.Store(true)
	procWaveInReset.Call(m.hwi)
	for _, h := range m.headers {
		procWaveInUnprepareHeader.Call(m.hwi, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(*h))
	}
	procWaveInClose.Call(m.hwi)
	m.hwi = 0
	m.headers = nil
	m.buffers = nil
}

// Close stops capture and releases the device.
func (m *Microphone) Close() error {
	if m.hwi == 0 {
		return nil
	}
	procWaveInStop.Call(m.hwi)
	m.cleanup()
	active.CompareAndSwap(m, nil)
	return nil
}
