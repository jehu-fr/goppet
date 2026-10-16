package config

import (
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestUnmarshalAndDefaults(t *testing.T) {
	data := []byte(`
name: Test
audio:
  threshold: 0.05
  release: 250ms
blink:
  min: 1s
expressions:
  - { name: a, image: a.png, eyes: open, mouth: closed }
`)
	cfg := Default()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	cfg.ApplyDefaults()

	if cfg.Name != "Test" {
		t.Errorf("name = %q, want Test", cfg.Name)
	}
	if cfg.Audio.Threshold != 0.05 {
		t.Errorf("threshold = %v, want 0.05", cfg.Audio.Threshold)
	}
	if got := cfg.Audio.Release.D(); got != 250*time.Millisecond {
		t.Errorf("release = %v, want 250ms", got)
	}
	if got := cfg.Audio.Attack.D(); got != 50*time.Millisecond {
		t.Errorf("attack default = %v, want 50ms", got)
	}
	if got := cfg.Audio.Flap.D(); got != 140*time.Millisecond {
		t.Errorf("flap default = %v, want 140ms", got)
	}
	if got := cfg.Audio.Hangover.D(); got != 100*time.Millisecond {
		t.Errorf("hangover default = %v, want 100ms", got)
	}
	if cfg.Window.Background != "#1e1e28" {
		t.Errorf("background default = %q, want #1e1e28", cfg.Window.Background)
	}
	if got := cfg.Blink.Min.D(); got != time.Second {
		t.Errorf("blink.min = %v, want 1s", got)
	}
	if cfg.Window.Width != 800 {
		t.Errorf("window.width default = %d, want 800", cfg.Window.Width)
	}
	if len(cfg.Expressions) != 1 {
		t.Fatalf("expressions = %d, want 1", len(cfg.Expressions))
	}
	if name := cfg.ExpressionFor(true, false); name != "a" {
		t.Errorf("ExpressionFor = %q, want a", name)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("validate: %v", err)
	}
}

func TestHangoverCanBeDisabled(t *testing.T) {
	// An omitted hangover keeps the default, but an explicit 0 must survive
	// ApplyDefaults so users can ask for an instant close.
	cfg := Default()
	if err := yaml.Unmarshal([]byte("audio:\n  hangover: 0s\n"), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	cfg.ApplyDefaults()
	if got := cfg.Audio.Hangover.D(); got != 0 {
		t.Errorf("hangover = %v, want 0", got)
	}
}

func TestDurationIntegerMilliseconds(t *testing.T) {
	var d Duration
	if err := yaml.Unmarshal([]byte("1500"), &d); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got := d.D(); got != 1500*time.Millisecond {
		t.Errorf("duration = %v, want 1.5s", got)
	}
}

func TestDurationRoundTrip(t *testing.T) {
	type wrapper struct {
		D Duration `yaml:"d"`
	}
	out, err := yaml.Marshal(wrapper{D: Duration(200 * time.Millisecond)})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(out) != "d: 200ms\n" {
		t.Errorf("marshal = %q, want \"d: 200ms\\n\"", string(out))
	}
}

func TestValidateErrors(t *testing.T) {
	cases := map[string]Config{
		"no expressions": {Expressions: nil},
		"no image":       {Expressions: []Expression{{Name: "a"}}},
		"duplicate":      {Expressions: []Expression{{Name: "a", Image: "x"}, {Name: "a", Image: "y"}}},
		"bad trigger":    {Expressions: []Expression{{Name: "a", Image: "x"}}, Triggers: []Trigger{{Target: "missing"}}},
	}
	for name, cfg := range cases {
		if err := cfg.Validate(); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}
