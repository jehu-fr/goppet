// Package config defines the Goppet configuration model and its defaults.
//
// The configuration is authored as YAML (typically pack/config.yaml) and is
// embedded into the final binary. Durations may be written either as a string
// ("200ms", "2s") or as a bare integer interpreted as milliseconds.
package config

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// Duration wraps time.Duration so it can round-trip through YAML in a
// human-readable form.
type Duration time.Duration

// D returns the underlying time.Duration.
func (d Duration) D() time.Duration { return time.Duration(d) }

// UnmarshalYAML accepts either a duration string ("200ms") or a bare integer
// number of milliseconds.
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	if value.Tag == "!!int" {
		var ms int64
		if err := value.Decode(&ms); err != nil {
			return fmt.Errorf("invalid duration %q: %w", value.Value, err)
		}
		*d = Duration(time.Duration(ms) * time.Millisecond)
		return nil
	}

	var s string
	if err := value.Decode(&s); err != nil {
		return fmt.Errorf("duration must be a string like \"200ms\" or an integer number of milliseconds")
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", s, err)
	}
	*d = Duration(parsed)
	return nil
}

// MarshalYAML renders the duration as a string ("200ms").
func (d Duration) MarshalYAML() (any, error) {
	return time.Duration(d).String(), nil
}

// WindowConfig controls the OS window.
type WindowConfig struct {
	Width       int    `yaml:"width"`
	Height      int    `yaml:"height"`
	Title       string `yaml:"title"`
	Resizable   bool   `yaml:"resizable"`
	Transparent bool   `yaml:"transparent"`
	AlwaysOnTop bool   `yaml:"alwaysOnTop"`
	// Background is the window background color as "#rrggbb" (ignored when
	// Transparent is true).
	Background string `yaml:"background"`
}

// AudioConfig controls microphone reactivity.
type AudioConfig struct {
	// Threshold is the smoothed level above which the character is "talking".
	Threshold float64 `yaml:"threshold"`
	// Attack is how quickly the level rises toward the raw signal.
	Attack Duration `yaml:"attack"`
	// Release is how quickly the level falls back once the signal stops. Keep
	// this small for a snappy close; large values leave a long tail after you
	// stop talking.
	Release Duration `yaml:"release"`
	// Flap is how long each open/closed mouth state lasts while talking.
	Flap Duration `yaml:"flap"`
	// Hangover is how long the character keeps talking after the level drops
	// below the threshold, so brief pauses between words do not make the mouth
	// flicker. 0 closes the mouth the instant the level drops.
	Hangover Duration `yaml:"hangover"`
	// Device is a reserved backend-specific device selector ("" = default).
	Device string `yaml:"device"`
}

// BlinkConfig controls automatic blinking.
type BlinkConfig struct {
	Min      Duration `yaml:"min"`      // shortest gap between blinks
	Max      Duration `yaml:"max"`      // longest gap between blinks
	Duration Duration `yaml:"duration"` // how long the eyes stay closed
}

// FloatConfig controls the idle "floating" bob.
type FloatConfig struct {
	Enabled   bool    `yaml:"enabled"`
	Amplitude float64 `yaml:"amplitude"` // pixels
	Speed     float64 `yaml:"speed"`     // cycles per second
}

// IdleConfig groups idle animations.
type IdleConfig struct {
	Float FloatConfig `yaml:"float"`
}

// HTTPConfig enables the local trigger API (used by Stream Deck and friends).
type HTTPConfig struct {
	Enabled bool   `yaml:"enabled"`
	Addr    string `yaml:"addr"`
}

// ControlConfig groups external control options.
type ControlConfig struct {
	HTTP HTTPConfig `yaml:"http"`
}

// Expression maps a set of face features to an image.
type Expression struct {
	Name  string `yaml:"name"`
	Image string `yaml:"image"`
	// Eyes is "open" or "closed" (default "open").
	Eyes string `yaml:"eyes"`
	// Mouth is "open" or "closed" (default "closed").
	Mouth string `yaml:"mouth"`
}

// EyesOpen reports whether this expression has open eyes.
func (e Expression) EyesOpen() bool { return e.Eyes != "closed" }

// MouthOpen reports whether this expression has an open mouth.
func (e Expression) MouthOpen() bool { return e.Mouth == "open" }

// Trigger binds an input event to an action.
type Trigger struct {
	// Key is a keyboard key name ("a", "1", "space", ...).
	Key string `yaml:"key"`
	// Action is the kind of action; currently only "expression".
	Action string `yaml:"action"`
	// Target is the expression name to switch to.
	Target string `yaml:"target"`
	// Hold is how long the expression stays active (0 = while held).
	Hold Duration `yaml:"hold"`
}

// Config is the root configuration object.
type Config struct {
	Name        string        `yaml:"name"`
	Window      WindowConfig  `yaml:"window"`
	Audio       AudioConfig   `yaml:"audio"`
	Blink       BlinkConfig   `yaml:"blink"`
	Idle        IdleConfig    `yaml:"idle"`
	Control     ControlConfig `yaml:"control"`
	Expressions []Expression  `yaml:"expressions"`
	Triggers    []Trigger     `yaml:"triggers"`
}

// Default returns a configuration with sensible values, including the four
// standard expressions. YAML is unmarshalled on top of this, so any omitted
// field keeps its default.
func Default() Config {
	return Config{
		Name: "Goppet",
		Window: WindowConfig{
			Width:       800,
			Height:      600,
			Title:       "Goppet - PNGTuber",
			Resizable:   true,
			Transparent: false,
			AlwaysOnTop: false,
			Background:  "#1e1e28",
		},
		Audio: AudioConfig{
			Threshold: 0.02,
			Attack:    Duration(50 * time.Millisecond),
			Release:   Duration(80 * time.Millisecond),
			Flap:      Duration(140 * time.Millisecond),
			Hangover:  Duration(100 * time.Millisecond),
		},
		Blink: BlinkConfig{
			Min:      Duration(2 * time.Second),
			Max:      Duration(6 * time.Second),
			Duration: Duration(160 * time.Millisecond),
		},
		Idle: IdleConfig{
			Float: FloatConfig{Enabled: true, Amplitude: 6, Speed: 0.5},
		},
		Control: ControlConfig{
			HTTP: HTTPConfig{Enabled: false, Addr: "127.0.0.1:8787"},
		},
		Expressions: []Expression{
			{Name: "idle", Image: "closedmouth_openeyes.png", Eyes: "open", Mouth: "closed"},
			{Name: "blink", Image: "closedmouth_closedeyes.png", Eyes: "closed", Mouth: "closed"},
			{Name: "talk", Image: "openmouth_openeyes.png", Eyes: "open", Mouth: "open"},
			{Name: "talk_blink", Image: "openmouth_closedeyes.png", Eyes: "closed", Mouth: "open"},
		},
	}
}

// ApplyDefaults fills in values that are still zero after unmarshalling.
func (c *Config) ApplyDefaults() {
	def := Default()

	if c.Window.Width <= 0 {
		c.Window.Width = def.Window.Width
	}
	if c.Window.Height <= 0 {
		c.Window.Height = def.Window.Height
	}
	if c.Window.Title == "" {
		c.Window.Title = def.Window.Title
	}
	if c.Window.Background == "" {
		c.Window.Background = def.Window.Background
	}
	if c.Audio.Attack.D() <= 0 {
		c.Audio.Attack = def.Audio.Attack
	}
	if c.Audio.Release.D() <= 0 {
		c.Audio.Release = def.Audio.Release
	}
	if c.Audio.Flap.D() <= 0 {
		c.Audio.Flap = def.Audio.Flap
	}
	// NOTE: Hangover is deliberately not defaulted here. Pack loading starts
	// from Default() and unmarshals YAML on top, so an omitted hangover keeps
	// the default while an explicit "hangover: 0s" stays 0 (instant close).
	if c.Blink.Min.D() <= 0 {
		c.Blink.Min = def.Blink.Min
	}
	if c.Blink.Max.D() < c.Blink.Min.D() {
		c.Blink.Max = def.Blink.Max
		if c.Blink.Max.D() < c.Blink.Min.D() {
			c.Blink.Max = c.Blink.Min
		}
	}
	if c.Blink.Duration.D() <= 0 {
		c.Blink.Duration = def.Blink.Duration
	}
	if c.Control.HTTP.Addr == "" {
		c.Control.HTTP.Addr = def.Control.HTTP.Addr
	}
	if len(c.Expressions) == 0 {
		c.Expressions = def.Expressions
	}
}

// Validate reports configuration problems.
func (c Config) Validate() error {
	if len(c.Expressions) == 0 {
		return fmt.Errorf("config: at least one expression is required")
	}
	seen := make(map[string]bool, len(c.Expressions))
	for i, e := range c.Expressions {
		if e.Name == "" {
			return fmt.Errorf("config: expression %d has no name", i)
		}
		if e.Image == "" {
			return fmt.Errorf("config: expression %q has no image", e.Name)
		}
		if seen[e.Name] {
			return fmt.Errorf("config: duplicate expression name %q", e.Name)
		}
		seen[e.Name] = true
	}
	for i, t := range c.Triggers {
		if t.Action != "" && t.Action != "expression" {
			return fmt.Errorf("config: trigger %d has unsupported action %q", i, t.Action)
		}
		if t.Target != "" && !seen[t.Target] {
			return fmt.Errorf("config: trigger %d targets unknown expression %q", i, t.Target)
		}
	}
	return nil
}

// FindExpression returns the expression with the given name.
func (c Config) FindExpression(name string) (Expression, bool) {
	for _, e := range c.Expressions {
		if e.Name == name {
			return e, true
		}
	}
	return Expression{}, false
}

// ExpressionFor returns the name of the first expression matching the given
// eye/mouth state, or "" if none matches.
func (c Config) ExpressionFor(eyesOpen, mouthOpen bool) string {
	for _, e := range c.Expressions {
		if e.EyesOpen() == eyesOpen && e.MouthOpen() == mouthOpen {
			return e.Name
		}
	}
	return ""
}
