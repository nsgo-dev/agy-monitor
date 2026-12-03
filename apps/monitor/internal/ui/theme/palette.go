package theme

import (
	"math"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	ModeSystem = "system"
	ModeLight  = "light"
	ModeDark   = "dark"
)

// RGBA8 constructs a core.Color from 0..255 RGB channels and a 0..1 alpha.
func RGBA8(r, g, b uint8, alpha float32) core.Color {
	hex := uint32(r)<<16 | uint32(g)<<8 | uint32(b)
	return core.RGBA(hex, alpha)
}

// WithAlpha returns c with its alpha channel replaced by alpha in [0, 1].
func WithAlpha(c core.Color, alpha float32) core.Color {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	r, g, b, _ := c.Components()
	hex := uint32(math.Round(r*255))<<16 | uint32(math.Round(g*255))<<8 | uint32(math.Round(b*255))
	return core.RGBA(hex, alpha)
}

// ScaleAlpha multiplies c's existing alpha by factor in [0, 1].
func ScaleAlpha(c core.Color, factor float32) core.Color {
	_, _, _, a := c.Components()
	return WithAlpha(c, float32(a)*factor)
}

// MixColor linearly blends colors a and b by t in [0, 1].
func MixColor(a, b core.Color, t float32) core.Color {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	ar, ag, ab, aa := a.Components()
	br, bg, bb, ba := b.Components()
	f := float64(t)
	r := uint8(math.Round((ar + (br-ar)*f) * 255))
	g := uint8(math.Round((ag + (bg-ag)*f) * 255))
	bl := uint8(math.Round((ab + (bb-ab)*f) * 255))
	al := float32(aa + (ba-aa)*f)
	return RGBA8(r, g, bl, al)
}

// Palette defines the Apple Liquid Glass material & typography tokens
// matching antigravity-monitor (light and dark modes).
type Palette struct {
	Dark bool

	// Typography grayscale hierarchy (Apple neutral ink levels).
	Ink1 core.Color
	Ink2 core.Color
	Ink3 core.Color

	// Accent palette: Apple Blue primary + Indigo secondary + Teal/Green telemetry + Amber warn + Danger (>80%).
	Accent     core.Color
	AccentSoft core.Color
	Indigo     core.Color
	IndigoSoft core.Color
	Teal       core.Color
	Green      core.Color
	Amber      core.Color
	AmberSoft  core.Color
	Danger     core.Color

	// Translucent Liquid Glass surface layers.
	ShellBg     core.Color
	SidebarBg   core.Color
	SidebarTint core.Color
	FlyoutBg    core.Color
	CardBg      core.Color
	CardHover   core.Color
	CardActive  core.Color
	PopoverBg   core.Color
	PopoverTint core.Color

	// Specular bevel rims, hairlines, tracks, segmented controls.
	RimTop     core.Color
	RimEdge    core.Color
	RimBottom  core.Color
	Divider    core.Color
	Track      core.Color
	RingBg     core.Color
	BarSep     core.Color
	SegBg      core.Color
	SegPill    core.Color
	Sheen      core.Color
	DotIdle    core.Color
	TreeStroke core.Color

	// Elevation shadows.
	ShadowShell   core.Color
	ShadowCard    core.Color
	ShadowPill    core.Color
	ShadowPopover core.Color

	// Fallback organic atmospheric backdrop when system vibrancy is unavailable.
	BackdropFrom  core.Color
	BackdropMid   core.Color
	BackdropTo    core.Color
	BackdropGlow1 core.Color
	BackdropGlow2 core.Color
	BackdropGlow3 core.Color
}

var lightPaletteVal = Palette{
	Dark: false,

	Ink1: RGBA8(15, 17, 21, 0.96),
	Ink2: RGBA8(75, 85, 99, 0.90),
	Ink3: RGBA8(140, 149, 163, 0.90),

	Accent:     core.RGB(0x0284C7),
	AccentSoft: RGBA8(2, 132, 199, 0.10),
	Indigo:     core.RGB(0x4F46E5),
	IndigoSoft: RGBA8(79, 70, 229, 0.11),
	Teal:       core.RGB(0x0EA5E9),
	Green:      core.RGB(0x059669),
	Amber:      core.RGB(0xD97706),
	AmberSoft:  RGBA8(217, 119, 6, 0.12),
	Danger:     core.RGB(0xE11D48),

	ShellBg:     core.RGB(0xFCFCFD),
	SidebarBg:   core.RGB(0xF4F5F7),
	SidebarTint: core.RGB(0xF4F5F7),
	FlyoutBg:    RGBA8(252, 252, 253, 0.97),
	CardBg:      core.RGB(0xFFFFFF),
	CardHover:   RGBA8(15, 23, 42, 0.035),
	CardActive:  RGBA8(15, 23, 42, 0.06),
	PopoverBg:   core.RGB(0xFFFFFF),
	PopoverTint: core.RGB(0xFFFFFF),

	RimTop:     RGBA8(255, 255, 255, 0.96),
	RimEdge:    RGBA8(15, 23, 42, 0.095),
	RimBottom:  RGBA8(15, 23, 42, 0.08),
	Divider:    RGBA8(15, 23, 42, 0.095),
	Track:      RGBA8(15, 23, 42, 0.075),
	RingBg:     RGBA8(15, 23, 42, 0.085),
	BarSep:     RGBA8(255, 255, 255, 0.95),
	SegBg:      RGBA8(15, 23, 42, 0.055),
	SegPill:    core.RGB(0xFFFFFF),
	Sheen:      RGBA8(255, 255, 255, 0.35),
	DotIdle:    RGBA8(15, 23, 42, 0.16),
	TreeStroke: RGBA8(15, 23, 42, 0.14),

	ShadowShell:   RGBA8(15, 23, 42, 0.08),
	ShadowCard:    RGBA8(15, 23, 42, 0.03),
	ShadowPill:    RGBA8(15, 23, 42, 0.07),
	ShadowPopover: RGBA8(15, 23, 42, 0.15),

	BackdropFrom:  core.RGB(0xFCFCFD),
	BackdropMid:   core.RGB(0xFAFAFC),
	BackdropTo:    core.RGB(0xF6F7F9),
	BackdropGlow1: RGBA8(2, 132, 199, 0.02),
	BackdropGlow2: RGBA8(79, 70, 229, 0.015),
	BackdropGlow3: RGBA8(5, 150, 105, 0.015),
}

var darkPaletteVal = Palette{
	Dark: true,

	Ink1: RGBA8(244, 244, 246, 0.96),
	Ink2: RGBA8(161, 167, 179, 0.92),
	Ink3: RGBA8(99, 105, 118, 0.92),

	Accent:     core.RGB(0x22D3EE),
	AccentSoft: RGBA8(34, 211, 238, 0.12),
	Indigo:     core.RGB(0x818CF8),
	IndigoSoft: RGBA8(129, 140, 248, 0.15),
	Teal:       core.RGB(0x38BDF8),
	Green:      core.RGB(0x10B981),
	Amber:      core.RGB(0xF59E0B),
	AmberSoft:  RGBA8(245, 158, 11, 0.15),
	Danger:     core.RGB(0xF43F5E),

	ShellBg:     core.RGB(0x07080B),
	SidebarBg:   core.RGB(0x0B0D12),
	SidebarTint: core.RGB(0x0B0D12),
	FlyoutBg:    RGBA8(11, 13, 18, 0.97),
	CardBg:      core.RGB(0x0C0E14),
	CardHover:   RGBA8(255, 255, 255, 0.045),
	CardActive:  RGBA8(255, 255, 255, 0.075),
	PopoverBg:   core.RGB(0x0E1118),
	PopoverTint: core.RGB(0x0E1118),

	RimTop:     RGBA8(255, 255, 255, 0.065),
	RimEdge:    RGBA8(255, 255, 255, 0.085),
	RimBottom:  RGBA8(0, 0, 0, 0.45),
	Divider:    RGBA8(255, 255, 255, 0.085),
	Track:      RGBA8(255, 255, 255, 0.08),
	RingBg:     RGBA8(255, 255, 255, 0.09),
	BarSep:     RGBA8(7, 8, 11, 0.90),
	SegBg:      RGBA8(255, 255, 255, 0.055),
	SegPill:    RGBA8(255, 255, 255, 0.12),
	Sheen:      RGBA8(255, 255, 255, 0.05),
	DotIdle:    RGBA8(255, 255, 255, 0.22),
	TreeStroke: RGBA8(255, 255, 255, 0.12),

	ShadowShell:   RGBA8(0, 0, 0, 0.58),
	ShadowCard:    RGBA8(0, 0, 0, 0.28),
	ShadowPill:    RGBA8(0, 0, 0, 0.36),
	ShadowPopover: RGBA8(0, 0, 0, 0.65),

	BackdropFrom:  core.RGB(0x07080B),
	BackdropMid:   core.RGB(0x07080B),
	BackdropTo:    core.RGB(0x090B0F),
	BackdropGlow1: RGBA8(34, 211, 238, 0.03),
	BackdropGlow2: RGBA8(129, 140, 248, 0.025),
	BackdropGlow3: RGBA8(16, 185, 129, 0.02),
}

// LightPalette returns the Apple Light Liquid Glass token set.
func LightPalette() Palette {
	return lightPaletteVal
}

// DarkPalette returns the Apple Dark Liquid Glass token set.
func DarkPalette() Palette {
	return darkPaletteVal
}

// ResolvePalette picks Light or Dark palette from themeMode ("system"|"light"|"dark")
// and the host appearance.
func ResolvePalette(systemDark bool, themeMode string) Palette {
	switch strings.ToLower(strings.TrimSpace(themeMode)) {
	case ModeLight:
		return lightPaletteVal
	case ModeDark:
		return darkPaletteVal
	default:
		if systemDark {
			return darkPaletteVal
		}
		return lightPaletteVal
	}
}

// SegmentColor returns the restrained Apple system color for a context breakdown bucket.
func SegmentColor(pal Palette, key model.ContextSegmentKey) core.Color {
	if pal.Dark {
		switch key {
		case model.ContextSegSystem, model.ContextSegInput:
			return core.RGB(0x5E5CE6) // Apple Indigo Dark
		case model.ContextSegTools:
			return core.RGB(0x40C8E0) // Apple Teal Dark
		case model.ContextSegToolOutput, model.ContextSegCache:
			return core.RGB(0x0A84FF) // Apple Blue Dark
		case model.ContextSegMessages, model.ContextSegOutput:
			return core.RGB(0x30D158) // Apple Green Dark
		case model.ContextSegSummary:
			return core.RGB(0xFF9F0A) // Apple Amber Dark
		default:
			return pal.Ink2
		}
	}
	switch key {
	case model.ContextSegSystem, model.ContextSegInput:
		return core.RGB(0x5856D6) // Apple Indigo
	case model.ContextSegTools:
		return core.RGB(0x32ADE6) // Apple Teal
	case model.ContextSegToolOutput, model.ContextSegCache:
		return core.RGB(0x007AFF) // Apple Blue
	case model.ContextSegMessages, model.ContextSegOutput:
		return core.RGB(0x34C759) // Apple Green
	case model.ContextSegSummary:
		return core.RGB(0xFF9500) // Apple Amber
	default:
		return pal.Ink2
	}
}
