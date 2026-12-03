package tray

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
	"time"
	"unicode/utf8"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

// palette holds Apple Liquid Glass material colors aligned with antigravity-monitor's tray flyout.
type palette struct {
	Dark          bool
	Ink1          core.Color
	Ink2          core.Color
	Ink3          core.Color
	Accent        core.Color
	AccentSoft    core.Color
	Indigo        core.Color
	Green         core.Color
	Amber         core.Color
	AmberSoft     core.Color
	Danger        core.Color
	FlyoutGlass   core.Color
	FlyoutOpaque  core.Color
	SegBg         core.Color
	SegPill       core.Color
	SegPillBorder core.Color
	CardBg        core.Color
	CardHover     core.Color
	Divider       core.Color
	Track         core.Color
	DotIdle       core.Color
	HoverColBg    core.Color
	RimTop        core.Color
	RimEdge       core.Color
	PopoverBg     core.Color
	PopoverGlass  core.Color
	Shadow        core.Color
}

var (
	lightPalette = palette{
		Dark:          false,
		Ink1:          theme.RGBA8(17, 17, 19, 0.90),
		Ink2:          theme.RGBA8(17, 17, 19, 0.56),
		Ink3:          theme.RGBA8(17, 17, 19, 0.36),
		Accent:        core.RGB(0x007AFF),
		AccentSoft:    theme.RGBA8(0, 122, 255, 0.12),
		Indigo:        core.RGB(0x5856D6),
		Green:         core.RGB(0x34C759),
		Amber:         core.RGB(0xE58500),
		AmberSoft:     theme.RGBA8(229, 133, 0, 0.12),
		Danger:        core.RGB(0xFF3B30),
		FlyoutGlass:   theme.RGBA8(255, 255, 255, 0.38),
		FlyoutOpaque:  theme.RGBA8(246, 248, 252, 0.97),
		SegBg:         theme.RGBA8(17, 17, 19, 0.068),
		SegPill:       theme.RGBA8(255, 255, 255, 0.88),
		SegPillBorder: theme.RGBA8(255, 255, 255, 0.94),
		CardBg:        theme.RGBA8(255, 255, 255, 0.44),
		CardHover:     theme.RGBA8(255, 255, 255, 0.68),
		Divider:       theme.RGBA8(17, 17, 19, 0.08),
		Track:         theme.RGBA8(17, 17, 19, 0.09),
		DotIdle:       theme.RGBA8(17, 17, 19, 0.09),
		HoverColBg:    theme.RGBA8(17, 17, 19, 0.055),
		RimTop:        theme.RGBA8(255, 255, 255, 0.86),
		RimEdge:       theme.RGBA8(255, 255, 255, 0.54),
		PopoverBg:     theme.RGBA8(252, 253, 255, 1.0),
		PopoverGlass:  theme.RGBA8(252, 253, 255, 1.0),
		Shadow:        theme.RGBA8(15, 23, 42, 0.18),
	}

	darkPalette = palette{
		Dark:          true,
		Ink1:          theme.RGBA8(255, 255, 255, 0.93),
		Ink2:          theme.RGBA8(255, 255, 255, 0.56),
		Ink3:          theme.RGBA8(255, 255, 255, 0.36),
		Accent:        core.RGB(0x0A84FF),
		AccentSoft:    theme.RGBA8(10, 132, 255, 0.22),
		Indigo:        core.RGB(0x5E5CE6),
		Green:         core.RGB(0x30D158),
		Amber:         core.RGB(0xFF9F0A),
		AmberSoft:     theme.RGBA8(255, 159, 10, 0.16),
		Danger:        core.RGB(0xFF453A),
		FlyoutGlass:   theme.RGBA8(24, 27, 36, 0.42),
		FlyoutOpaque:  theme.RGBA8(26, 29, 38, 0.97),
		SegBg:         theme.RGBA8(255, 255, 255, 0.085),
		SegPill:       theme.RGBA8(255, 255, 255, 0.18),
		SegPillBorder: theme.RGBA8(255, 255, 255, 0.22),
		CardBg:        theme.RGBA8(255, 255, 255, 0.065),
		CardHover:     theme.RGBA8(255, 255, 255, 0.12),
		Divider:       theme.RGBA8(255, 255, 255, 0.095),
		Track:         theme.RGBA8(255, 255, 255, 0.115),
		DotIdle:       theme.RGBA8(255, 255, 255, 0.11),
		HoverColBg:    theme.RGBA8(255, 255, 255, 0.08),
		RimTop:        theme.RGBA8(255, 255, 255, 0.24),
		RimEdge:       theme.RGBA8(255, 255, 255, 0.13),
		PopoverBg:     theme.RGBA8(26, 30, 42, 1.0),
		PopoverGlass:  theme.RGBA8(26, 30, 42, 1.0),
		Shadow:        theme.RGBA8(0, 0, 0, 0.48),
	}
)

func resolvePalette(themeMode string, systemDark bool) palette {
	switch themeMode {
	case "dark":
		return darkPalette
	case "light":
		return lightPalette
	default:
		if systemDark {
			return darkPalette
		}
		return lightPalette
	}
}

func svgIcon(viewBox, shapes string, strokeWidth string) *core.SVG {
	return core.MustParseSVG([]byte(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s" fill="none" stroke="currentColor" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round">%s</svg>`,
		viewBox, strokeWidth, shapes,
	)))
}

var (
	iconBolt = svgIcon("0 0 24 24", `<path d="M13 2L3 14h7l-1 8 10-12h-7l1-8z"/>`, "2")
	iconPerf = svgIcon("0 0 24 24", `<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`, "1.9")
	iconTree = svgIcon("0 0 24 24", `<circle cx="12" cy="5" r="2.5"/><circle cx="6" cy="19" r="2.5"/><circle cx="18" cy="19" r="2.5"/><path d="M12 7.5V13M12 13L6 16.5M12 13L18 16.5"/>`, "1.9")
	iconDown = svgIcon("0 0 24 24", `<path d="M6 9l6 6 6-6"/>`, "2.2")
	iconGear = svgIcon("0 0 24 24", `<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>`, "1.75")
)

// TrayIconPNG generates the 32x32 orbital telemetry ring + pulse wave system tray icon
// matching the Antigravity Monitor brand identity.
// On macOS it renders pure monochrome black so AppKit tints it cleanly as a template image;
// on Windows/Linux it highlights the orbital arc in Apple Blue with crisp high-contrast pulse wave.
func TrayIconPNG(darkTaskbar bool) []byte {
	const sz = 32
	img := image.NewNRGBA(image.Rect(0, 0, sz, sz))

	var ringCol, waveCol color.NRGBA
	if runtime.GOOS == "darwin" {
		ringCol = color.NRGBA{R: 0, G: 0, B: 0, A: 215}
		waveCol = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	} else if darkTaskbar {
		ringCol = color.NRGBA{R: 56, G: 189, B: 248, A: 245}
		waveCol = color.NRGBA{R: 248, G: 250, B: 255, A: 255}
	} else {
		ringCol = color.NRGBA{R: 0, G: 122, B: 255, A: 245}
		waveCol = color.NRGBA{R: 17, G: 24, B: 39, A: 255}
	}

	const cx, cy = 16.0, 16.0
	const ringR = 12.2
	const ringHalf = 1.65

	// Pulse wave polyline segments inside the orbital ring.
	type seg struct{ x1, y1, x2, y2 float64 }
	segs := []seg{
		{7.5, 16.5, 11.4, 16.5},
		{11.4, 16.5, 14.3, 9.6},
		{14.3, 9.6, 18.2, 22.2},
		{18.2, 22.2, 21.0, 15.6},
		{21.0, 15.6, 24.5, 15.6},
	}

	blend := func(dst, src color.NRGBA, cov float64) color.NRGBA {
		if cov <= 0 {
			return dst
		}
		sa := (float64(src.A) / 255.0) * cov
		da := float64(dst.A) / 255.0
		outA := sa + da*(1-sa)
		if outA <= 0 {
			return color.NRGBA{}
		}
		r := (float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outA
		g := (float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outA
		b := (float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outA
		return color.NRGBA{
			R: uint8(math.Round(r)),
			G: uint8(math.Round(g)),
			B: uint8(math.Round(b)),
			A: uint8(math.Round(outA * 255)),
		}
	}

	for y := range sz {
		for x := range sz {
			px, py := float64(x)+0.5, float64(y)+0.5
			var pxCol color.NRGBA

			// 1. Open orbital arc (leave a crisp bottom-right telemetry notch).
			dx, dy := px-cx, py-cy
			r := math.Hypot(dx, dy)
			ang := math.Atan2(dy, dx) // -pi..pi, +y down
			inNotch := ang > 0.35 && ang < 1.15
			if !inNotch {
				dRing := math.Abs(r-ringR) - ringHalf
				if dRing < 0.7 {
					cov := math.Max(0, math.Min(1, 0.5-dRing))
					pxCol = blend(pxCol, ringCol, cov)
				}
			} else {
				// Rounded caps on the notch edges.
				for _, endAng := range []float64{0.35, 1.15} {
					ex := cx + math.Cos(endAng)*ringR
					ey := cy + math.Sin(endAng)*ringR
					dCap := math.Hypot(px-ex, py-ey) - ringHalf
					if dCap < 0.7 {
						cov := math.Max(0, math.Min(1, 0.5-dCap))
						pxCol = blend(pxCol, ringCol, cov)
					}
				}
			}

			// 2. Crisp center telemetry pulse wave.
			minDist := 1e9
			for _, s := range segs {
				d := pointToSegDist(px, py, s.x1, s.y1, s.x2, s.y2)
				if d < minDist {
					minDist = d
				}
			}
			dWave := minDist - 1.55
			if dWave < 0.7 {
				cov := math.Max(0, math.Min(1, 0.5-dWave))
				pxCol = blend(pxCol, waveCol, cov)
			}

			// 3. Crest telemetry spark dot.
			dDot := math.Hypot(px-14.3, py-9.6) - 2.15
			if dDot < 0.7 {
				cov := math.Max(0, math.Min(1, 0.5-dDot))
				pxCol = blend(pxCol, waveCol, cov)
			}

			if pxCol.A > 0 {
				img.SetNRGBA(x, y, pxCol)
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func pointToSegDist(px, py, x1, y1, x2, y2 float64) float64 {
	vx, vy := x2-x1, y2-y1
	wx, wy := px-x1, py-y1
	c1 := wx*vx + wy*vy
	if c1 <= 0 {
		return math.Hypot(px-x1, py-y1)
	}
	c2 := vx*vx + vy*vy
	if c2 <= c1 {
		return math.Hypot(px-x2, py-y2)
	}
	t := c1 / c2
	return math.Hypot(px-(x1+t*vx), py-(y1+t*vy))
}

// FormatUSD formats a dollar figure with 3 decimal places ($0.048).
func FormatUSD(v float64) string {
	if v < 0 {
		v = 0
	}
	return fmt.Sprintf("$%.3f", v)
}

// FormatTokensK formats token counts cleanly (48.2K, 1.0M, 850).
func FormatTokensK(n int64) string {
	if n < 0 {
		n = 0
	}
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000.0)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000.0)
	}
	return fmt.Sprintf("%d", n)
}

// FormatPct formats a [0, 1] ratio as a percentage with 1 decimal (94.2%).
func FormatPct(ratio float64) string {
	if ratio < 0 {
		ratio = 0
	}
	return fmt.Sprintf("%.1f%%", ratio*100)
}

// FormatSec formats a duration in seconds with 2 decimals (1.62s).
func FormatSec(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

// FormatTPS formats Pure Decode TPS with 1 decimal (126.4).
func FormatTPS(tps float64) string {
	if tps < 0 {
		tps = 0
	}
	return fmt.Sprintf("%.1f", tps)
}

// TruncateRunes truncates s to at most maxRunes runes, appending an ellipsis if shortened.
func TruncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}
