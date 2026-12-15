package pane

import (
	"github.com/yldm-ai/dr-terminal/apps/terminal/internal/cursorfx"
	"github.com/yldm-ai/dr-terminal/apps/terminal/internal/state"
)

// cursorSettings turns the Settings' cursor options into the animation's.
func cursorSettings(c state.CursorFX) cursorfx.Settings {
	s := cursorfx.DefaultSettings()
	s.Enabled = c.Animation
	s.AnimationLength = float32(c.AnimationLength)
	s.ShortAnimationLength = float32(c.ShortAnimationLength)
	s.TrailSize = float32(c.TrailSize)
	s.VfxOpacity = float32(c.VfxOpacity)
	s.ParticleLifetime = float32(c.ParticleLifetime)
	s.ParticleHighlightLifetime = float32(c.HighlightLifetime)
	s.ParticleDensity = float32(c.ParticleDensity)
	s.ParticleSpeed = float32(c.ParticleSpeed)
	s.ParticlePhase = float32(c.ParticlePhase)
	s.ParticleCurl = float32(c.ParticleCurl)
	if m, ok := cursorfx.ParseVfxMode(c.VfxMode); ok {
		s.VfxModes = []cursorfx.VfxMode{m}
	}
	return s
}
