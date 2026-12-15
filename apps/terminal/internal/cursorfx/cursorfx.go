// Package cursorfx animates the terminal cursor and its particle effects. It is
// a port of Ndx's cursor renderer (src/renderer/cursor_animation.cpp), itself
// modeled after neovide's: the cursor's four corners chase their destination on
// critically damped springs, the leading corners faster than the trailing ones,
// which stretches the cursor into a trail, and particle effects follow it.
package cursorfx

import (
	"math"
	"time"
)

// Shape is the cursor's shape.
type Shape int

const (
	Block Shape = iota
	Bar
	Underline
)

// VfxMode is a cursor particle effect.
type VfxMode int

const (
	SonicBoom VfxMode = iota
	Ripple
	Wireframe
	Railgun
	Torpedo
	PixieDust
)

// ParseVfxMode returns the effect a name selects: "sonicboom", "ripple",
// "wireframe", "railgun", "torpedo" or "pixiedust".
func ParseVfxMode(name string) (VfxMode, bool) {
	switch name {
	case "sonicboom":
		return SonicBoom, true
	case "ripple":
		return Ripple, true
	case "wireframe":
		return Wireframe, true
	case "railgun":
		return Railgun, true
	case "torpedo":
		return Torpedo, true
	case "pixiedust":
		return PixieDust, true
	}
	return 0, false
}

func (m VfxMode) highlight() bool { return m == SonicBoom || m == Ripple || m == Wireframe }

// MaxParticles is how many particles an effect keeps at most.
const MaxParticles = 1024

const (
	// minBurstParticles is the fewest particles spawned by a cursor move outside of insert mode.
	minBurstParticles = 6
	// minBurstTravelCells is the shortest move getting the burst, in cell heights.
	minBurstTravelCells = 0.1
)

// Settings are the animation's options, Ndx's g:ndx_cursor_* variables.
type Settings struct {
	Enabled              bool
	AnimationLength      float32
	ShortAnimationLength float32
	// NormalModeAnimationLength is the length of every move outside of insert
	// mode, short ones included; negative when unset.
	NormalModeAnimationLength float32
	TrailSize                 float32
	AnimateInInsertMode       bool
	TrailInInsertMode         bool
	UnfocusedOutlineWidth     float32

	VfxModes                  []VfxMode
	VfxOpacity                float32
	ParticleLifetime          float32
	ParticleHighlightLifetime float32
	ParticleDensity           float32
	ParticleSpeed             float32
	ParticlePhase             float32
	ParticleCurl              float32
}

// DefaultSettings are Ndx's defaults, with the animation on.
func DefaultSettings() Settings {
	return Settings{
		Enabled:                   true,
		AnimationLength:           0.150,
		ShortAnimationLength:      0.04,
		NormalModeAnimationLength: -1,
		TrailSize:                 1.0,
		AnimateInInsertMode:       true,
		TrailInInsertMode:         true,
		UnfocusedOutlineWidth:     1.0 / 8.0,
		VfxOpacity:                200,
		ParticleLifetime:          0.5,
		ParticleHighlightLifetime: 0.2,
		ParticleDensity:           0.7,
		ParticleSpeed:             10,
		ParticlePhase:             1.5,
		ParticleCurl:              1.0,
	}
}

// spring is a critically damped spring; position is the remaining distance to the destination.
type spring struct {
	position, velocity float32
}

func (s *spring) reset() { *s = spring{} }

// update moves position towards 0 and reports whether it hasn't arrived yet.
// It is the analytical solution of a critically damped spring, reaching the
// destination within a 2% tolerance in animationLength seconds, see
// https://gdcvault.com/play/1027059/Math-In-Game-Development-Summit
func (s *spring) update(dt, animationLength float32) bool {
	if animationLength <= dt {
		s.reset()
		return false
	}
	if s.position == 0 {
		return false
	}
	omega := 4 / animationLength
	a := s.position
	b := s.position*omega + s.velocity
	c := float32(math.Exp(float64(-omega * dt)))
	s.position = (a + b*dt) * c
	s.velocity = c * (-a*omega - b*dt*omega + b)
	if abs(s.position) < 0.01 {
		s.reset()
		return false
	}
	return true
}

// Corner is one corner of the cursor quad.
type Corner struct {
	X, Y float32
	// relX, relY are the corner relative to the cursor's center, in cursor cell sizes.
	relX, relY           float32
	prevDestX, prevDestY float32
	animX, animY         spring
	animationLength      float32
}

// Particle is a particle of a trail effect.
type Particle struct {
	X, Y           float32
	speedX, speedY float32
	rotationSpeed  float32
	Lifetime       float32
}

// Vfx is one running particle effect.
type Vfx struct {
	Mode VfxMode

	// Highlight effects grow and fade from T 0 to 1 around their center.
	T                float32
	CenterX, CenterY float32

	// Trail effects.
	prevDestX, prevDestY float32
	countRemainder       float32
	rng                  uint64
	Particles            []Particle
}

// Target is where the cursor should end up, in points.
type Target struct {
	X, Y, Width, Height float32
	Shape               Shape
	// CellPercentage is the fraction of the cell covered by a bar or underline cursor.
	CellPercentage float32
	Immediate      bool
	InsertMode     bool
	// ScrollDeltaY is how far the text under the cursor scrolled since the last
	// update; the cursor moves along with it instead of animating towards it.
	ScrollDeltaY float32
}

// Animation is the animated cursor of one terminal.
type Animation struct {
	Settings Settings

	Corners [4]Corner
	Vfxs    []Vfx

	initialized    bool
	destX, destY   float32
	shape          Shape
	cellPercentage float32

	last      time.Time
	animating bool
}

// standardCorners are the corners of a block cursor relative to its center, clockwise from the top left.
var standardCorners = [4][2]float32{{-0.5, -0.5}, {0.5, -0.5}, {0.5, 0.5}, {-0.5, 0.5}}

const rngInitialState = 0x853C49E6748FEA9B

// New returns an animation with settings s.
func New(s Settings) *Animation {
	a := &Animation{}
	a.SetSettings(s)
	return a
}

// SetSettings applies new settings, restarting the effects when they change.
func (a *Animation) SetSettings(s Settings) {
	prev := a.Settings
	a.Settings = s
	if !sameModes(prev.VfxModes, s.VfxModes) || len(a.Vfxs) != len(s.VfxModes) {
		a.Vfxs = make([]Vfx, len(s.VfxModes))
		for i, m := range s.VfxModes {
			a.Vfxs[i] = Vfx{Mode: m, T: 1, prevDestX: a.destX, prevDestY: a.destY, rng: rngInitialState}
		}
	}
	if prev.Enabled != s.Enabled {
		// Start from where the cursor is when turned on.
		a.initialized = false
	}
}

func sameModes(a, b []VfxMode) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Reset snaps the cursor to its next destination instead of animating from the old one.
func (a *Animation) Reset() { a.initialized = false }

// Step advances the animation to now towards t, and reports whether it is still animating.
// The first step after the animation came to rest advances by no time, so a move
// starts animating from where the cursor rested however long ago that was.
func (a *Animation) Step(t *Target, now time.Time) bool {
	var dt float32
	if a.animating && !a.last.IsZero() {
		dt = min(float32(now.Sub(a.last).Seconds()), 0.1)
	}
	a.last = now
	a.animating = a.Update(t, dt)
	return a.animating
}

func (a *Animation) setCornerShape(shape Shape, cellPercentage float32) {
	for i := range a.Corners {
		x, y := standardCorners[i][0], standardCorners[i][1]
		c := &a.Corners[i]
		switch shape {
		case Bar:
			// Move the right side over to the bar width.
			c.relX = (x+0.5)*cellPercentage - 0.5
			c.relY = y
		case Underline:
			// Same as above, but for the bottom of the cell.
			c.relX = x
			c.relY = -((-y+0.5)*cellPercentage - 0.5)
		default:
			c.relX, c.relY = x, y
		}
	}
}

func (c *Corner) destination(t *Target, cx, cy float32) (float32, float32) {
	return cx + c.relX*t.Width, cy + c.relY*t.Height
}

// directionAlignment is how much the corner is aligned with the direction of travel.
// Corners in front move faster than the ones in the back, which creates the trail.
func (c *Corner) directionAlignment(t *Target, cx, cy float32) float32 {
	dx, dy := c.destination(t, cx, cy)
	cdx, cdy := normalize(c.relX, c.relY)
	tx, ty := normalize(dx-c.prevDestX, dy-c.prevDestY)
	return tx*cdx + ty*cdy
}

func (c *Corner) jump(s *Settings, t *Target, cx, cy, alignment float32, trail bool) {
	dx, dy := c.destination(t, cx, cy)
	jumpX := (dx - c.prevDestX) / t.Width
	jumpY := (dy - c.prevDestY) / t.Height
	normalModeLength := !t.InsertMode && s.NormalModeAnimationLength >= 0
	length := s.AnimationLength
	if normalModeLength {
		length = s.NormalModeAnimationLength
	}
	switch {
	case !normalModeLength && abs(jumpX) <= 2.001 && abs(jumpY) <= 0.001:
		// Short jumps of up to two characters, typically when typing.
		c.animationLength = min(length, s.ShortAnimationLength)
	case !trail:
		// All corners move together, so the cursor glides without stretching.
		c.animationLength = length
	default:
		leading := length * max(0, min(1-s.TrailSize, 1))
		trailing := length
		c.animationLength = lerp(trailing, leading, alignment)
	}
}

func (c *Corner) update(t *Target, cx, cy, dt float32, immediate bool) bool {
	dx, dy := c.destination(t, cx, cy)
	if dx != c.prevDestX || dy != c.prevDestY {
		c.animX.position = dx - c.X
		c.animY.position = dy - c.Y
		c.prevDestX, c.prevDestY = dx, dy
	}
	if immediate {
		c.animX.reset()
		c.animY.reset()
		c.X, c.Y = dx, dy
		return false
	}
	animating := c.animX.update(dt, c.animationLength)
	animating = c.animY.update(dt, c.animationLength) || animating
	c.X = dx - c.animX.position
	c.Y = dy - c.animY.position
	return animating
}

func (v *Vfx) highlightUpdate(s *Settings, cx, cy, dt float32) bool {
	v.CenterX, v.CenterY = cx, cy
	if s.ParticleHighlightLifetime > 0 {
		v.T = min(v.T+dt/s.ParticleHighlightLifetime, 1)
	} else {
		v.T = 1
	}
	return v.T < 1
}

func (v *Vfx) trailUpdate(s *Settings, t *Target, cx, cy, dt float32, spawn bool) bool {
	// Age the particles, removing the dead ones without keeping their order.
	for i := 0; i < len(v.Particles); {
		p := &v.Particles[i]
		p.Lifetime -= dt
		if p.Lifetime <= 0 {
			last := len(v.Particles) - 1
			v.Particles[i] = v.Particles[last]
			v.Particles = v.Particles[:last]
		} else {
			i++
		}
	}
	for i := range v.Particles {
		p := &v.Particles[i]
		p.X += p.speedX * dt
		p.Y += p.speedY * dt
		p.speedX, p.speedY = rotate(p.speedX, p.speedY, dt*p.rotationSpeed)
	}

	if cx != v.prevDestX || cy != v.prevDestY {
		if spawn {
			travelX := cx - v.prevDestX
			travelY := cy - v.prevDestY
			travelCells := float32(math.Hypot(float64(travelX), float64(travelY))) / t.Height

			// More particles the further the cursor travels. With a high density a long move asks for
			// more than fit; instead of spawning only the first ones, the whole range of lifetimes is
			// spread over the particles that fit.
			countF := travelCells*s.ParticleDensity + v.countRemainder
			var count int
			if countF >= MaxParticles {
				count = MaxParticles
				v.countRemainder = 0
			} else {
				count = int(countF)
				v.countRemainder = countF - float32(count)
			}
			// Moves of a line or a few characters travel too little for even one particle, so every
			// move outside of insert mode gets at least a small burst. Tiny moves are left out.
			if !t.InsertMode && s.ParticleDensity > 0 && travelCells >= minBurstTravelCells && count < minBurstParticles {
				count = minBurstParticles
				v.countRemainder = 0
			}
			// The new particles always fit; the old ones fading out make room for them.
			if keep := MaxParticles - count; len(v.Particles) > keep {
				v.Particles = v.Particles[:keep]
			}
			dirX, dirY := normalize(travelX, travelY)
			for i := 0; i < count; i++ {
				tt := float32(i+1) / float32(count)
				p := Particle{Lifetime: tt * s.ParticleLifetime}
				switch v.Mode {
				case Railgun:
					phase := tt / math.Pi * s.ParticlePhase * travelCells
					p.speedX = float32(math.Sin(float64(phase))) * 2 * s.ParticleSpeed
					p.speedY = float32(math.Cos(float64(phase))) * 2 * s.ParticleSpeed
					p.X = v.prevDestX + travelX*tt
					p.Y = v.prevDestY + travelY*tt
					p.rotationSpeed = math.Pi * s.ParticleCurl
				case Torpedo, PixieDust:
					rx, ry := v.nextDirection()
					if v.Mode == Torpedo {
						rx -= dirX * 1.5
						ry -= dirY * 1.5
						rx, ry = normalize(rx, ry)
						p.speedX = rx * s.ParticleSpeed
						p.speedY = ry * s.ParticleSpeed
					} else {
						p.speedX = rx * 0.5 * 3 * s.ParticleSpeed
						p.speedY = (0.4 + abs(ry)) * 3 * s.ParticleSpeed
					}
					pos := v.nextFloat()
					p.X = v.prevDestX + travelX*pos
					p.Y = v.prevDestY + travelY*pos + t.Height*0.5
					p.rotationSpeed = (v.nextFloat() - 0.5) * math.Pi * 0.5 * s.ParticleCurl
				}
				if len(v.Particles) < MaxParticles {
					v.Particles = append(v.Particles, p)
				}
			}
		}
		v.prevDestX, v.prevDestY = cx, cy
	}
	return len(v.Particles) > 0
}

// Update advances the animation by dt seconds towards t, and reports whether it is still animating.
func (a *Animation) Update(t *Target, dt float32) bool {
	s := &a.Settings
	cx := t.X + t.Width*0.5
	cy := t.Y + t.Height*0.5
	immediate := t.Immediate || !s.Enabled || (!s.AnimateInInsertMode && t.InsertMode)
	// Without the trail the cursor only glides; the particle effects aren't started either.
	trail := s.TrailInInsertMode || !t.InsertMode

	// Move along with the scrolling text, so scrolling isn't taken for a jump.
	if t.ScrollDeltaY != 0 && a.initialized {
		a.destY += t.ScrollDeltaY
		for i := range a.Corners {
			a.Corners[i].Y += t.ScrollDeltaY
			a.Corners[i].prevDestY += t.ScrollDeltaY
		}
		for i := range a.Vfxs {
			a.Vfxs[i].prevDestY += t.ScrollDeltaY
		}
	}

	jumped := t.X != a.destX || t.Y != a.destY
	a.destX, a.destY = t.X, t.Y

	if !a.initialized {
		// Appear right at the destination instead of flying in from somewhere.
		a.initialized = true
		a.shape = t.Shape
		a.cellPercentage = t.CellPercentage
		a.setCornerShape(t.Shape, t.CellPercentage)
		for i := range a.Corners {
			c := &a.Corners[i]
			c.X, c.Y = c.destination(t, cx, cy)
			c.prevDestX, c.prevDestY = c.X, c.Y
			c.animationLength = 0
			c.animX.reset()
			c.animY.reset()
		}
		for i := range a.Vfxs {
			a.Vfxs[i].prevDestX, a.Vfxs[i].prevDestY = cx, cy
		}
		jumped = false
	}

	if t.Shape != a.shape {
		a.shape = t.Shape
		a.cellPercentage = t.CellPercentage
		a.setCornerShape(t.Shape, t.CellPercentage)
		for i := range a.Vfxs {
			if trail {
				a.Vfxs[i].T = 0
			}
			a.Vfxs[i].countRemainder = 0
		}
	} else if t.CellPercentage != a.cellPercentage {
		// The bars keep their width between narrow and wide cells.
		a.cellPercentage = t.CellPercentage
		a.setCornerShape(t.Shape, t.CellPercentage)
	}

	if jumped {
		for i := range a.Vfxs {
			if trail && a.Vfxs[i].Mode.highlight() {
				a.Vfxs[i].T = 0
			}
		}
		var alignments [4]float32
		minA, maxA := float32(math.Inf(1)), float32(math.Inf(-1))
		for i := range a.Corners {
			alignments[i] = a.Corners[i].directionAlignment(t, cx, cy)
			minA = min(minA, alignments[i])
			maxA = max(maxA, alignments[i])
		}
		rng := maxA - minA
		for i := range a.Corners {
			al := float32(1)
			if rng > 0 {
				al = max(0, min((alignments[i]-minA)/rng, 1))
			}
			a.Corners[i].jump(s, t, cx, cy, al, trail)
		}
	}

	animating := false
	for i := range a.Corners {
		animating = a.Corners[i].update(t, cx, cy, dt, immediate) || animating
	}

	// The cursor only follows the scrolling text without the cursor animation.
	if !s.Enabled {
		return animating
	}
	for i := range a.Vfxs {
		v := &a.Vfxs[i]
		if v.Mode.highlight() {
			animating = v.highlightUpdate(s, cx, cy, dt) || animating
		} else {
			animating = v.trailUpdate(s, t, cx, cy, dt, trail && !immediate) || animating
		}
	}
	return animating
}

// nextUint32 is the PCG random number generator, see http://www.pcg-random.org/
func (v *Vfx) nextUint32() uint32 {
	// C++'s uint64 shift drops the top bit, as the mask does here.
	const increment = (0xDA3E39CB94B95BDB<<1)&0xFFFFFFFFFFFFFFFF | 1
	old := v.rng
	v.rng = old*6364136223846793005 + increment
	rotation := uint32(old >> 59)
	xorShifted := uint32(((old >> 18) ^ old) >> 27)
	return (xorShifted >> rotation) | (xorShifted << ((32 - rotation) & 31))
}

// nextFloat is in the [0, 1) range.
func (v *Vfx) nextFloat() float32 {
	return float32(math.Ldexp(float64(v.nextUint32()), -32))
}

// nextDirection is a random direction of length 1.
func (v *Vfx) nextDirection() (float32, float32) {
	x := v.nextFloat()*2 - 1
	y := v.nextFloat()*2 - 1
	return normalize(x, y)
}

func normalize(x, y float32) (float32, float32) {
	l := float32(math.Hypot(float64(x), float64(y)))
	if l > 0 {
		return x / l, y / l
	}
	return x, y
}

func rotate(x, y, r float32) (float32, float32) {
	s, c := math.Sincos(float64(r))
	return x*float32(c) - y*float32(s), x*float32(s) + y*float32(c)
}

func lerp(a, b, t float32) float32 { return a + (b-a)*t }

func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
