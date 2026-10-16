// Package control ties together the microphone level, blink timing, idle
// animations and external triggers, and decides which expression the avatar
// should display.
package control

import (
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"goppet/internal/anim"
	"goppet/internal/avatar"
	"goppet/internal/config"
	"goppet/internal/talk"
)

// Controller drives the avatar.
type Controller struct {
	cfg   config.Config
	av    *avatar.Avatar
	float *anim.Float
	talk  *talk.Detector

	// Blink state.
	blinking   bool
	blinkTimer time.Duration
	blinkNext  time.Duration

	// Audio smoothing.
	smoothed float64
	talking  bool

	// Mouth flapping while talking.
	mouthOpen  bool
	wasTalking bool
	flapTimer  time.Duration
	flapNext   time.Duration

	// Trigger override.
	mu            sync.Mutex
	override      string
	overrideTimed bool
	overrideUntil time.Time
}

// New creates a controller for the given config and avatar.
func New(cfg config.Config, av *avatar.Avatar) *Controller {
	return &Controller{
		cfg:       cfg,
		av:        av,
		float:     anim.NewFloat(cfg.Idle.Float),
		talk:      talk.New(cfg.Audio.Threshold, cfg.Audio.Hangover.D()),
		blinkNext: randomBetween(cfg.Blink.Min.D(), cfg.Blink.Max.D()),
	}
}

// Update advances the controller by dt using the current raw mic level.
func (c *Controller) Update(dt time.Duration, level float64) {
	c.smooth(level, dt)
	c.talk.Update(c.smoothed, dt)
	c.talking = c.talk.Talking()
	c.updateMouth(dt)
	c.updateBlink(dt)
	c.float.Update(dt)

	c.av.SetExpression(c.resolveExpression())
}

// Draw renders the avatar with any active animation offset.
func (c *Controller) Draw(screen *ebiten.Image) {
	ox, oy := c.float.Offset()
	c.av.Draw(screen, ox, oy)
}

// Trigger temporarily switches to a named expression. A hold <= 0 keeps the
// expression active until ClearOverride is called.
func (c *Controller) Trigger(name string, hold time.Duration) {
	if _, ok := c.cfg.FindExpression(name); !ok {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.override = name
	if hold > 0 {
		c.overrideTimed = true
		c.overrideUntil = time.Now().Add(hold)
	} else {
		c.overrideTimed = false
	}
}

// ClearOverride removes any active trigger override.
func (c *Controller) ClearOverride() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.override = ""
	c.overrideTimed = false
}

// Talking reports whether the smoothed level currently exceeds the threshold.
func (c *Controller) Talking() bool { return c.talking }

// MouthOpen reports whether the character's mouth is currently open.
func (c *Controller) MouthOpen() bool { return c.mouthOpen }

// Blinking reports whether the character's eyes are currently closed.
func (c *Controller) Blinking() bool { return c.blinking }

// Level returns the smoothed microphone level.
func (c *Controller) Level() float64 { return c.smoothed }

// Expression returns the name of the currently displayed expression.
func (c *Controller) Expression() string { return c.av.Current() }

func (c *Controller) resolveExpression() string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.override != "" {
		if c.overrideTimed && time.Now().After(c.overrideUntil) {
			c.override = ""
			c.overrideTimed = false
		} else {
			return c.override
		}
	}

	if name := c.cfg.ExpressionFor(!c.blinking, c.mouthOpen); name != "" {
		return name
	}
	return c.av.Current()
}

// updateMouth flaps the mouth open/closed while the character is talking, so
// the character looks like it is enunciating rather than holding the mouth open.
func (c *Controller) updateMouth(dt time.Duration) {
	if !c.talking {
		c.mouthOpen = false
		c.wasTalking = false
		c.flapTimer = 0
		return
	}

	if !c.wasTalking {
		// Start talking with the mouth open.
		c.wasTalking = true
		c.mouthOpen = true
		c.flapTimer = 0
		c.flapNext = c.flapInterval()
		return
	}

	c.flapTimer += dt
	if c.flapTimer >= c.flapNext {
		c.flapTimer = 0
		c.mouthOpen = !c.mouthOpen
		c.flapNext = c.flapInterval()
	}
}

// flapInterval returns a slightly randomized mouth-flap interval so talking
// does not look perfectly mechanical.
func (c *Controller) flapInterval() time.Duration {
	base := c.cfg.Audio.Flap.D()
	if base <= 0 {
		return 140 * time.Millisecond
	}
	return randomBetween(base*4/5, base*6/5)
}

func (c *Controller) smooth(level float64, dt time.Duration) {
	tc := c.cfg.Audio.Release.D()
	if level > c.smoothed {
		tc = c.cfg.Audio.Attack.D()
	}
	if tc <= 0 {
		c.smoothed = level
		return
	}
	alpha := 1 - math.Exp(-dt.Seconds()/tc.Seconds())
	c.smoothed += (level - c.smoothed) * alpha
}

func (c *Controller) updateBlink(dt time.Duration) {
	c.blinkTimer += dt
	if !c.blinking {
		if c.blinkTimer >= c.blinkNext {
			c.blinking = true
			c.blinkTimer = 0
		}
		return
	}
	if c.blinkTimer >= c.cfg.Blink.Duration.D() {
		c.blinking = false
		c.blinkTimer = 0
		c.blinkNext = randomBetween(c.cfg.Blink.Min.D(), c.cfg.Blink.Max.D())
	}
}

func randomBetween(min, max time.Duration) time.Duration {
	if max <= min {
		return min
	}
	return min + time.Duration(rand.Int63n(int64(max-min)))
}
