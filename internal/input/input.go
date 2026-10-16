// Package input turns external signals (keyboard today; Stream Deck, OSC, ...)
// into trigger events. Adding a new source means implementing the same Event
// shape and feeding it to the controller.
package input

import (
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"goppet/internal/config"
)

// Event is a request to temporarily show a named expression.
type Event struct {
	// Target is the expression name.
	Target string
	// Hold is how long the expression stays active (0 = while held).
	Hold time.Duration
	// Release clears a "while held" override.
	Release bool
}

// Binding maps a keyboard key to an expression.
type Binding struct {
	Key    ebiten.Key
	Target string
	Hold   time.Duration
}

// Keyboard watches the configured keys and emits events on press/release edges.
type Keyboard struct {
	bindings []Binding
	pressed  []bool
}

// NewKeyboard creates a keyboard watcher for the given bindings.
func NewKeyboard(bindings []Binding) *Keyboard {
	return &Keyboard{
		bindings: bindings,
		pressed:  make([]bool, len(bindings)),
	}
}

// BindingsFromConfig converts trigger configuration into keyboard bindings.
// Unknown keys and unsupported actions are skipped.
func BindingsFromConfig(triggers []config.Trigger) []Binding {
	var out []Binding
	for _, t := range triggers {
		if t.Action != "" && t.Action != "expression" {
			continue
		}
		if t.Target == "" {
			continue
		}
		key, ok := ParseKey(t.Key)
		if !ok {
			continue
		}
		out = append(out, Binding{Key: key, Target: t.Target, Hold: t.Hold.D()})
	}
	return out
}

// Poll returns the events that occurred since the last call. It should be
// called once per frame from the update loop.
func (kb *Keyboard) Poll() []Event {
	var events []Event
	for i, b := range kb.bindings {
		pressed := ebiten.IsKeyPressed(b.Key)
		switch {
		case pressed && !kb.pressed[i]:
			kb.pressed[i] = true
			events = append(events, Event{Target: b.Target, Hold: b.Hold})
		case !pressed && kb.pressed[i]:
			kb.pressed[i] = false
			if b.Hold == 0 {
				events = append(events, Event{Release: true})
			}
		}
	}
	return events
}

// ParseKey converts a configuration key name into an Ebiten key. Names are
// case-insensitive and follow the Web "code" convention ("KeyA", "Digit1",
// "Space", "ArrowUp", ...), with a few friendly aliases.
func ParseKey(name string) (ebiten.Key, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return 0, false
	}
	if k, ok := specialKeys[n]; ok {
		return k, true
	}
	if len(n) == 1 {
		if k, ok := singleKeys[n]; ok {
			return k, true
		}
	}
	return 0, false
}

var singleKeys = func() map[string]ebiten.Key {
	m := make(map[string]ebiten.Key)
	letters := "abcdefghijklmnopqrstuvwxyz"
	for i := 0; i < len(letters); i++ {
		m[string(letters[i])] = ebiten.KeyA + ebiten.Key(i)
	}
	for d := 0; d <= 9; d++ {
		m[string(rune('0'+d))] = ebiten.KeyDigit0 + ebiten.Key(d)
	}
	return m
}()

var specialKeys = map[string]ebiten.Key{
	"space":        ebiten.KeySpace,
	"enter":        ebiten.KeyEnter,
	"return":       ebiten.KeyEnter,
	"numpadenter":  ebiten.KeyNumpadEnter,
	"escape":       ebiten.KeyEscape,
	"esc":          ebiten.KeyEscape,
	"tab":          ebiten.KeyTab,
	"backspace":    ebiten.KeyBackspace,
	"delete":       ebiten.KeyDelete,
	"insert":       ebiten.KeyInsert,
	"home":         ebiten.KeyHome,
	"end":          ebiten.KeyEnd,
	"pageup":       ebiten.KeyPageUp,
	"pagedown":     ebiten.KeyPageDown,
	"up":           ebiten.KeyArrowUp,
	"down":         ebiten.KeyArrowDown,
	"left":         ebiten.KeyArrowLeft,
	"right":        ebiten.KeyArrowRight,
	"arrowup":      ebiten.KeyArrowUp,
	"arrowdown":    ebiten.KeyArrowDown,
	"arrowleft":    ebiten.KeyArrowLeft,
	"arrowright":   ebiten.KeyArrowRight,
	"minus":        ebiten.KeyMinus,
	"equal":        ebiten.KeyEqual,
	"comma":        ebiten.KeyComma,
	"period":       ebiten.KeyPeriod,
	"slash":        ebiten.KeySlash,
	"semicolon":    ebiten.KeySemicolon,
	"quote":        ebiten.KeyQuote,
	"backquote":    ebiten.KeyBackquote,
	"bracketleft":  ebiten.KeyBracketLeft,
	"bracketright": ebiten.KeyBracketRight,
	"backslash":    ebiten.KeyBackslash,
	"shift":        ebiten.KeyShift,
	"control":      ebiten.KeyControl,
	"ctrl":         ebiten.KeyControl,
	"alt":          ebiten.KeyAlt,
	"meta":         ebiten.KeyMeta,
	"super":        ebiten.KeyMeta,
	"f1":           ebiten.KeyF1,
	"f2":           ebiten.KeyF2,
	"f3":           ebiten.KeyF3,
	"f4":           ebiten.KeyF4,
	"f5":           ebiten.KeyF5,
	"f6":           ebiten.KeyF6,
	"f7":           ebiten.KeyF7,
	"f8":           ebiten.KeyF8,
	"f9":           ebiten.KeyF9,
	"f10":          ebiten.KeyF10,
	"f11":          ebiten.KeyF11,
	"f12":          ebiten.KeyF12,
}
