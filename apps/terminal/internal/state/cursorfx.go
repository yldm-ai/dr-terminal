package state

// CursorFX configures the animated cursor and its particle effects, ported from
// Ndx's cursor renderer (itself modeled after neovide's).
type CursorFX struct {
	// Animation glides the cursor between cells on a critically damped spring.
	Animation bool `json:"animation"`
	// AnimationLength is how long a move takes, in seconds.
	AnimationLength float64 `json:"animation_length"`
	// ShortAnimationLength is the length of short moves of up to two cells, as when typing.
	ShortAnimationLength float64 `json:"short_animation_length"`
	// TrailSize stretches the cursor into a trail along the move, 0..1.
	TrailSize float64 `json:"trail_size"`
	// SmoothBlink fades the blinking cursor in and out instead of toggling it.
	SmoothBlink bool `json:"smooth_blink"`
	// VfxMode is the particle effect: "", "railgun", "torpedo", "pixiedust",
	// "sonicboom", "ripple" or "wireframe".
	VfxMode string `json:"vfx_mode"`
	// VfxOpacity is the effect's opacity, 0..255.
	VfxOpacity float64 `json:"vfx_opacity"`
	// ParticleLifetime is how long a trail particle lives, in seconds.
	ParticleLifetime float64 `json:"particle_lifetime"`
	// HighlightLifetime is how long a highlight effect (sonicboom, ripple, wireframe) lasts, in seconds.
	HighlightLifetime float64 `json:"highlight_lifetime"`
	// ParticleDensity is particles spawned per cell travelled.
	ParticleDensity float64 `json:"particle_density"`
	// ParticleSpeed is the particles' speed.
	ParticleSpeed float64 `json:"particle_speed"`
	// ParticlePhase is how many waves the railgun's particles make along the move.
	ParticlePhase float64 `json:"particle_phase"`
	// ParticleCurl is how much the particles' paths curl.
	ParticleCurl float64 `json:"particle_curl"`
}

// CursorVfxModes lists the particle effects in the order the Settings show them.
var CursorVfxModes = []string{"", "railgun", "torpedo", "pixiedust", "sonicboom", "ripple", "wireframe"}

// DefaultCursorFX returns the default cursor animation: a gliding cursor with a railgun trail.
func DefaultCursorFX() CursorFX {
	return CursorFX{
		Animation:            true,
		AnimationLength:      0.150,
		ShortAnimationLength: 0.04,
		TrailSize:            1.0,
		SmoothBlink:          false,
		VfxMode:              "railgun",
		VfxOpacity:           200,
		ParticleLifetime:     0.5,
		HighlightLifetime:    0.2,
		ParticleDensity:      0.7,
		ParticleSpeed:        10,
		ParticlePhase:        1.5,
		ParticleCurl:         1.0,
	}
}

// Clamped returns c with each value in its valid range and an unknown VfxMode turned off.
func (c CursorFX) Clamped() CursorFX {
	clamp := func(v, lo, hi float64) float64 { return max(lo, min(v, hi)) }
	c.AnimationLength = clamp(c.AnimationLength, 0, 2)
	c.ShortAnimationLength = clamp(c.ShortAnimationLength, 0, 2)
	c.TrailSize = clamp(c.TrailSize, 0, 1)
	c.VfxOpacity = clamp(c.VfxOpacity, 0, 255)
	c.ParticleLifetime = clamp(c.ParticleLifetime, 0, 5)
	c.HighlightLifetime = clamp(c.HighlightLifetime, 0, 5)
	c.ParticleDensity = clamp(c.ParticleDensity, 0, 50)
	c.ParticleSpeed = clamp(c.ParticleSpeed, -200, 200)
	c.ParticlePhase = clamp(c.ParticlePhase, -50, 50)
	c.ParticleCurl = clamp(c.ParticleCurl, -50, 50)
	known := false
	for _, m := range CursorVfxModes {
		if c.VfxMode == m {
			known = true
			break
		}
	}
	if !known {
		c.VfxMode = ""
	}
	return c
}

// TerminalFont returns the terminal's font family list: the English font, then
// the Chinese font for the characters the English one lacks. DirectWrite picks
// each character's face from the first family in the list that has it.
func (s Settings) TerminalFont() string {
	quote := func(name string) string {
		if name == "" {
			return ""
		}
		return `"` + name + `"`
	}
	en, zh := s.FontFamily, s.CJKFontFamily
	switch {
	case en == "" && zh == "":
		return ""
	case zh == "":
		return quote(en)
	case en == "":
		// The system's monospace font keeps the Latin cells, the Chinese font the rest.
		return `monospace, ` + quote(zh)
	default:
		return quote(en) + ", " + quote(zh)
	}
}
