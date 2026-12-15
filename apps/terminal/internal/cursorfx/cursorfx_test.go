package cursorfx

import (
	"math"
	"testing"
	"time"
)

func target(x, y float32) *Target {
	return &Target{X: x, Y: y, Width: 8, Height: 16, Shape: Block, CellPercentage: 1}
}

// run steps the animation towards t in 1/120 s frames until it rests, returning the frame count.
func run(a *Animation, t *Target, limit int) int {
	for i := 1; i <= limit; i++ {
		if !a.Update(t, 1.0/120) {
			return i
		}
	}
	return limit + 1
}

func TestSpringArrivesInAnimationLength(t *testing.T) {
	// A critically damped spring with omega 4/length is (1+4)e^-4, about 9%,
	// of the way from its destination after the animation length.
	s := spring{position: 100}
	for elapsed := float32(0); elapsed < 0.15-1e-4; elapsed += 1.0 / 240 {
		s.update(1.0/240, 0.15)
	}
	if want := float32(5 * math.Exp(-4) * 100); s.position < want-1 || s.position > want+1 {
		t.Fatalf("spring %.2f from its destination after the animation length, want %.2f", s.position, want)
	}
	for i := 0; s.update(1.0/240, 0.15); i++ {
		if i > 3*36 {
			t.Fatal("spring did not settle within three animation lengths")
		}
	}
	// A step longer than the animation arrives at once.
	s = spring{position: 5}
	if s.update(1, 0.15) || s.position != 0 {
		t.Fatal("long step did not snap to the destination")
	}
}

func TestCursorAppearsInPlaceThenGlides(t *testing.T) {
	a := New(DefaultSettings())
	if a.Update(target(80, 32), 0) {
		t.Fatal("first update animated: the cursor should appear at its destination")
	}
	if a.Corners[0].X != 80 || a.Corners[0].Y != 32 || a.Corners[2].X != 88 || a.Corners[2].Y != 48 {
		t.Fatalf("corners = %+v, want the cell at 80,32", a.Corners)
	}

	// A long move down-right: the corners move, the trailing top-left one lagging behind the leading bottom-right.
	far := target(400, 320)
	if !a.Update(far, 1.0/120) {
		t.Fatal("jump did not animate")
	}
	lead := math.Hypot(float64(408-a.Corners[2].X), float64(336-a.Corners[2].Y))
	trail := math.Hypot(float64(400-a.Corners[0].X), float64(320-a.Corners[0].Y))
	if !(lead < trail) {
		t.Fatalf("leading corner %.1f from home, trailing %.1f: want a trail", lead, trail)
	}
	if n := run(a, far, 240); n > 240 {
		t.Fatal("cursor never came to rest")
	}
	if a.Corners[0].X != 400 || a.Corners[0].Y != 320 {
		t.Fatalf("rested at %v,%v, want 400,320", a.Corners[0].X, a.Corners[0].Y)
	}
}

func TestImmediateAndDisabledSnap(t *testing.T) {
	s := DefaultSettings()
	s.Enabled = false
	a := New(s)
	a.Update(target(0, 0), 0)
	if a.Update(target(200, 200), 1.0/120) || a.Corners[0].X != 200 {
		t.Fatal("disabled animation did not snap")
	}
	a = New(DefaultSettings())
	a.Update(target(0, 0), 0)
	tt := target(200, 200)
	tt.Immediate = true
	if a.Update(tt, 1.0/120) || a.Corners[0].X != 200 {
		t.Fatal("immediate target did not snap")
	}
}

func TestTrailEffectsSpawnAndFade(t *testing.T) {
	for _, mode := range []VfxMode{Railgun, Torpedo, PixieDust} {
		s := DefaultSettings()
		s.VfxModes = []VfxMode{mode}
		a := New(s)
		a.Update(target(0, 0), 0)
		a.Update(target(0, 160), 1.0/120) // ten lines down
		n := len(a.Vfxs[0].Particles)
		if n < minBurstParticles {
			t.Fatalf("mode %d: %d particles after a ten-line move, want at least %d", mode, n, minBurstParticles)
		}
		if run(a, target(0, 160), 600) > 600 {
			t.Fatalf("mode %d: particles never faded", mode)
		}
		if len(a.Vfxs[0].Particles) != 0 {
			t.Fatalf("mode %d: %d particles left at rest", mode, len(a.Vfxs[0].Particles))
		}
	}
}

func TestHighlightEffects(t *testing.T) {
	s := DefaultSettings()
	s.VfxModes = []VfxMode{SonicBoom}
	a := New(s)
	a.Update(target(0, 0), 0)
	if a.Vfxs[0].T != 1 {
		t.Fatal("highlight running before any move")
	}
	a.Update(target(80, 0), 1.0/120)
	if v := a.Vfxs[0]; v.T <= 0 || v.T >= 1 || v.CenterX != 84 {
		t.Fatalf("highlight after a move = %+v, want growing at the new cell", v)
	}
}

func TestParticleCountIsBounded(t *testing.T) {
	s := DefaultSettings()
	s.VfxModes = []VfxMode{PixieDust}
	s.ParticleDensity = 50
	a := New(s)
	a.Update(target(0, 0), 0)
	for i := 1; i <= 10; i++ {
		a.Update(target(0, float32(i)*16000), 1.0/120)
		if n := len(a.Vfxs[0].Particles); n > MaxParticles {
			t.Fatalf("%d particles, want at most %d", n, MaxParticles)
		}
	}
}

func TestStepStartsMovesFromRest(t *testing.T) {
	a := New(DefaultSettings())
	now := time.Unix(100, 0)
	a.Step(target(0, 0), now)
	// Long after the cursor came to rest, a move still animates from where it was.
	now = now.Add(10 * time.Second)
	if !a.Step(target(160, 0), now) {
		t.Fatal("move after a long rest did not animate")
	}
	if a.Corners[0].X != 0 {
		t.Fatalf("first frame of the move jumped to %v", a.Corners[0].X)
	}
	now = now.Add(time.Second / 120)
	a.Step(target(160, 0), now)
	if x := a.Corners[0].X; x <= 0 || x >= 160 {
		t.Fatalf("second frame at %v, want between the cells", x)
	}
}

func TestParseVfxMode(t *testing.T) {
	for name, want := range map[string]VfxMode{"railgun": Railgun, "torpedo": Torpedo, "pixiedust": PixieDust, "sonicboom": SonicBoom, "ripple": Ripple, "wireframe": Wireframe} {
		if got, ok := ParseVfxMode(name); !ok || got != want {
			t.Fatalf("ParseVfxMode(%q) = %v, %v", name, got, ok)
		}
	}
	if _, ok := ParseVfxMode(""); ok {
		t.Fatal("empty mode parsed")
	}
}
