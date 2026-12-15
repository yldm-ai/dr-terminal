package cursorfx

import (
	"time"

	"github.com/nsgo-dev/nsgo/base/terminal"
	"github.com/nsgo-dev/nsgo/core"
)

// FrameInterval is how soon the cursor draws again while it animates.
const FrameInterval = time.Second / 120

// Paint is a terminal.View CursorPainter: it advances the animation to the
// cursor the view would draw, draws the animated cursor and its effects, and
// returns FrameInterval while they still move.
func (a *Animation) Paint(d *core.Drawing, c terminal.CursorPaint) time.Duration {
	return a.paint(d, c, time.Now())
}

func (a *Animation) paint(d *core.Drawing, c terminal.CursorPaint, now time.Time) time.Duration {
	x, y := float32(c.Cell.Origin.X), float32(c.Cell.Origin.Y)
	w, h := float32(c.Cell.Size.Width), float32(c.Cell.Size.Height)
	if w <= 0 || h <= 0 {
		return 0
	}
	t := Target{X: x, Y: y, Width: w, Height: h, Shape: Block, CellPercentage: 1, Immediate: c.Composing}
	switch c.Style {
	case terminal.CursorBar:
		// The view's bar is an eighth of a cell wide.
		t.Shape, t.CellPercentage = Bar, max(1, c.CellWidth/8)/w
	case terminal.CursorUnderline:
		t.Shape, t.CellPercentage = Underline, 2/h
	}
	animating := a.Step(&t, now)

	// The cursor blinks; its effects don't.
	d.Save()
	c.Blink(d)
	a.quad(d)
	switch {
	case c.Hollow || (!c.Focused && t.Shape == Block):
		// Only the outline while the window is unfocused, as the view draws it.
		lw := max(1, a.Settings.UnfocusedOutlineWidth*h/2)
		d.SetStrokeColor(c.Color).SetLineWidth(lw).Stroke()
	default:
		d.SetFillColor(c.Color).Fill()
		// The character under the cursor, in the cursor's text color where the cursor covers it.
		if t.Shape == Block && c.Text != "" {
			d.Clip()
			c.DrawText(d, x, y)
		}
	}
	d.Restore()

	if a.Settings.Enabled {
		a.drawVfx(d, c.Color, c.CellWidth, h)
	}
	if animating {
		return FrameInterval
	}
	return 0
}

// quad adds the cursor's four corners to d's path.
func (a *Animation) quad(d *core.Drawing) {
	c := &a.Corners
	d.BeginPath().MoveTo(c[0].X, c[0].Y).LineTo(c[1].X, c[1].Y).LineTo(c[2].X, c[2].Y).LineTo(c[3].X, c[3].Y).ClosePath()
}

// drawVfx draws the particle effects in the cursor's color.
func (a *Animation) drawVfx(d *core.Drawing, color core.Color, cellW, cellH float32) {
	s := &a.Settings
	stroke := cellH * 0.2
	for i := range a.Vfxs {
		v := &a.Vfxs[i]
		switch v.Mode {
		case SonicBoom, Ripple, Wireframe:
			if v.T >= 1 {
				continue
			}
			// Grows while fading out.
			opacity := s.VfxOpacity * (1 - v.T*v.T) / 255
			half := v.T * cellH * 3 * 0.5
			col := color.Faded(opacity)
			switch v.Mode {
			case SonicBoom:
				d.SetFillColor(col).BeginPath().Ellipse(v.CenterX, v.CenterY, half, half).Fill()
			case Ripple:
				d.SetStrokeColor(col).SetLineWidth(stroke).BeginPath().Ellipse(v.CenterX, v.CenterY, half, half).Stroke()
			default:
				d.SetStrokeColor(col).SetLineWidth(stroke).StrokeRect(v.CenterX-half, v.CenterY-half, 2*half, 2*half)
			}
		case Railgun, Torpedo, PixieDust:
			if s.ParticleLifetime <= 0 {
				continue
			}
			for _, p := range v.Particles {
				life := p.Lifetime / s.ParticleLifetime
				col := color.Faded(life * s.VfxOpacity / 255)
				if v.Mode == PixieDust {
					half := cellW * 0.2 * 0.5
					d.SetFillColor(col).FillRect(p.X-half, p.Y-half, 2*half, 2*half)
				} else {
					// Rings shrinking as they fade out.
					r := cellW * 0.5 * life * 0.5
					d.SetStrokeColor(col).SetLineWidth(stroke).BeginPath().Ellipse(p.X, p.Y, r, r).Stroke()
				}
			}
		}
	}
}
