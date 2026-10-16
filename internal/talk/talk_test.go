package talk

import (
	"testing"
	"time"
)

func TestHangoverBridgesBriefSilence(t *testing.T) {
	d := New(0.02, 100*time.Millisecond)

	d.Update(0.5, 16*time.Millisecond)
	if !d.Talking() {
		t.Fatal("expected talking right after the level rises")
	}

	for i := 0; i < 5; i++ { // ~80ms of silence, inside the 100ms hangover
		d.Update(0, 16*time.Millisecond)
		if !d.Talking() {
			t.Fatalf("expected talking to survive brief silence (step %d)", i)
		}
	}

	d.Update(0, 40*time.Millisecond) // now past the hangover window
	if d.Talking() {
		t.Fatal("expected talking to stop after the hangover")
	}
}

func TestZeroHangoverClosesImmediately(t *testing.T) {
	d := New(0.02, 0)

	d.Update(0.5, 16*time.Millisecond)
	if !d.Talking() {
		t.Fatal("expected talking right after the level rises")
	}

	d.Update(0, 16*time.Millisecond)
	if d.Talking() {
		t.Fatal("expected talking to stop immediately with zero hangover")
	}
}

func TestLevelResumesDuringHangover(t *testing.T) {
	d := New(0.02, 100*time.Millisecond)

	d.Update(0.5, 16*time.Millisecond)
	d.Update(0, 50*time.Millisecond) // start the hangover countdown
	d.Update(0.5, 16*time.Millisecond)
	if !d.Talking() {
		t.Fatal("expected still talking")
	}

	// The hangover timer must have reset, so a further 80ms of silence keeps us
	// talking.
	d.Update(0, 80*time.Millisecond)
	if !d.Talking() {
		t.Fatal("expected hangover timer to reset when the level returns")
	}
}
