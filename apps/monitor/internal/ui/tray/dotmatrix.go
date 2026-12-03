package tray

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// drawDotMatrix paints the 34x8 Pulse live dot-matrix directly onto a core.Drawing.
func drawDotMatrix(d *core.Drawing, size core.Size, st *State, pal palette) {
	w, h := float32(size.Width), float32(size.Height)
	if w <= 0 || h <= 0 {
		return
	}
	gapX := w / DotCols
	gapY := h / DotRows
	rad := min(gapX, gapY) * 0.28

	for c := 0; c < DotCols; c++ {
		aH := int(math.Round(float64(st.DotLevelsA[c])))
		bH := int(math.Round(float64(st.DotLevelsB[c])))
		isHover := c == st.HoverDotCol

		if isHover {
			d.SetFillColor(pal.HoverColBg)
			d.BeginPath().RoundRect(float32(c)*gapX+1, 0, max(float32(1), gapX-2), h, 4).Fill()
		}

		dotRad := rad
		if isHover {
			dotRad = rad * 1.18
		}

		for row := 0; row < DotRows; row++ {
			fromBot := DotRows - 1 - row
			fill := pal.DotIdle
			if st.Tab == TabAgents {
				if fromBot < aH {
					fill = pal.Accent
				} else if fromBot < bH {
					fill = pal.Amber
				}
			} else {
				if fromBot < bH && c%2 == 1 {
					fill = pal.Amber
				} else if fromBot < aH {
					fill = pal.Accent
				}
			}

			cx := float32(c)*gapX + gapX/2
			cy := float32(row)*gapY + gapY/2
			d.SetFillColor(fill)
			d.BeginPath().Ellipse(cx, cy, dotRad, dotRad).Fill()
		}
	}
}
