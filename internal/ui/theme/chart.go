package theme

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// ChartRect defines a plot rectangle inside a core.Canvas drawing.
type ChartRect struct {
	X, Y, W, H float32
}

// ChartX maps a normalized x in [0, 1] into pixel/point coordinates inside inner.
func ChartX(inner ChartRect, nx float32) float32 {
	return inner.X + nx*inner.W
}

// ChartY maps a normalized y in [0, 1] (0 = bottom, 1 = top) into pixel/point coordinates inside inner.
func ChartY(inner ChartRect, ny float32) float32 {
	return inner.Y + (1-ny)*inner.H
}

// NearestX returns the index in xs closest to target (or -1 if xs is empty).
func NearestX(xs []float32, target float32) int {
	if len(xs) == 0 {
		return -1
	}
	best := 0
	bestDist := float32(math.Abs(float64(xs[0] - target)))
	for i := 1; i < len(xs); i++ {
		d := float32(math.Abs(float64(xs[i] - target)))
		if d < bestDist {
			best = i
			bestDist = d
		}
	}
	return best
}

// monotoneTangents computes Fritsch-Carlson monotone cubic tangents (matching D3 / mygo chart.CurveMonotone)
// so telemetry curves never overshoot between samples.
func monotoneTangents(px, py []float32) []float32 {
	n := len(px)
	m := make([]float32, n)
	if n < 2 {
		return m
	}
	dx := make([]float32, n-1)
	s := make([]float32, n-1)
	for i := 0; i < n-1; i++ {
		dx[i] = px[i+1] - px[i]
		if dx[i] != 0 {
			s[i] = (py[i+1] - py[i]) / dx[i]
		}
	}
	m[0] = s[0]
	m[n-1] = s[n-2]
	for i := 1; i < n-1; i++ {
		if s[i-1]*s[i] <= 0 {
			m[i] = 0
		} else {
			w1 := 2*dx[i] + dx[i-1]
			w2 := dx[i] + 2*dx[i-1]
			m[i] = (w1 + w2) / (w1/s[i-1] + w2/s[i])
		}
	}
	return m
}

// TraceMonotoneLine records a Fritsch-Carlson monotone cubic Bezier line into d's current path.
func TraceMonotoneLine(d *core.Drawing, inner ChartRect, xs, ys []float32) {
	n := min(len(xs), len(ys))
	if n == 0 {
		return
	}
	px := make([]float32, n)
	py := make([]float32, n)
	for i := 0; i < n; i++ {
		px[i] = ChartX(inner, xs[i])
		py[i] = ChartY(inner, ys[i])
	}
	d.MoveTo(px[0], py[0])
	if n == 1 {
		return
	}
	if n == 2 {
		d.LineTo(px[1], py[1])
		return
	}
	tangents := monotoneTangents(px, py)
	for i := 0; i < n-1; i++ {
		h := (px[i+1] - px[i]) / 3
		c1x := px[i] + h
		c1y := py[i] + tangents[i]*h
		c2x := px[i+1] - h
		c2y := py[i+1] - tangents[i+1]*h
		d.CubicTo(c1x, c1y, c2x, c2y, px[i+1], py[i+1])
	}
}

// TraceMonotoneArea records a closed monotone cubic area path from the curve down to inner's bottom edge.
func TraceMonotoneArea(d *core.Drawing, inner ChartRect, xs, ys []float32) {
	n := min(len(xs), len(ys))
	if n < 2 {
		return
	}
	TraceMonotoneLine(d, inner, xs, ys)
	bottom := inner.Y + inner.H
	d.LineTo(ChartX(inner, xs[n-1]), bottom)
	d.LineTo(ChartX(inner, xs[0]), bottom)
	d.ClosePath()
}

// DrawChartGuides draws quiet horizontal reference guides (top faint rule, 50% dashed mid-line,
// and solid bottom baseline) across inner to anchor quantitative chart readings.
func DrawChartGuides(d *core.Drawing, inner ChartRect, pal Palette) {
	guideCol := RGBA8(17, 17, 19, 0.08)
	topCol := RGBA8(17, 17, 19, 0.045)
	if pal.Dark {
		guideCol = RGBA8(255, 255, 255, 0.09)
		topCol = RGBA8(255, 255, 255, 0.055)
	}
	d.SetLineWidth(1)
	d.SetStrokeColor(topCol)
	d.SetLineDash(2, 4)
	d.BeginPath().MoveTo(inner.X, inner.Y).LineTo(inner.X+inner.W, inner.Y).Stroke()

	d.SetStrokeColor(guideCol)
	d.SetLineDash(3, 4)
	midY := inner.Y + inner.H*0.5
	d.BeginPath().MoveTo(inner.X, midY).LineTo(inner.X+inner.W, midY).Stroke()

	d.SetLineDash()
	d.SetStrokeColor(pal.Divider)
	d.BeginPath().MoveTo(inner.X, inner.Y+inner.H).LineTo(inner.X+inner.W, inner.Y+inner.H).Stroke()
}
