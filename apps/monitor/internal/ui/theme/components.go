package theme

import (
	"math"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/nsgo/core"
)

// CardOptions configures a reusable Apple Liquid Glass card.
type CardOptions struct {
	Radius      core.Points
	Selected    func() bool
	Interactive bool
	PingAlpha   func() float32 // 0..1 subtle accent ripple ring when new telemetry arrives.
	Padding     core.Edges
	Gap         core.Points
	StyleFunc   func() core.Style
	OnPress     func()
	Label       string
	LabelFunc   func() string
	TestID      string
}

// GlassCard renders a Liquid Glass card with a 1px specular top bevel, subtle elevation,
// optional cursor-tracking sheen on hover, arrival ping ripple, and selection accent halo.
type GlassCard struct {
	Palette  func() Palette
	Options  CardOptions
	Children []core.Node
}

// Render implements core.Node.
func (g GlassCard) Render(cx *core.Scope) core.Node {
	opts := g.Options
	radius := opts.Radius
	if radius <= 0 {
		radius = 20
	}

	hovered := core.NewSignal(cx, false)
	pressed := core.NewSignal(cx, false)
	ptrPos := core.NewSignal(cx, core.Point{})
	hasPtr := core.NewSignal(cx, false)

	// Smooth hover lift / press scale via native transition.
	styleFunc := func() core.Style {
		pal := g.Palette()
		sel := opts.Selected != nil && opts.Selected()
		hov := hovered.Get()
		prs := pressed.Get()
		ping := float32(0)
		if opts.PingAlpha != nil {
			ping = opts.PingAlpha()
		}

		bg := pal.CardBg
		if sel {
			if pal.Dark {
				bg = MixColor(pal.CardActive, pal.Accent, 0.08)
			} else {
				bg = MixColor(pal.CardActive, pal.Accent, 0.025)
			}
		} else if hov && opts.Interactive {
			bg = pal.CardHover
		}

		borderColor := pal.RimEdge
		if sel {
			borderColor = WithAlpha(pal.Accent, 0.38)
		} else if hov && opts.Interactive {
			borderColor = MixColor(pal.RimEdge, pal.Accent, 0.24)
		} else if ping > 0.01 {
			borderColor = MixColor(pal.RimEdge, pal.Accent, ping*0.45)
		}

		shadows := make([]core.BoxShadow, 0, 3)
		shadows = append(shadows, core.BoxShadow{
			Offset: core.Point{Y: 1},
			Color:  pal.RimTop,
			Inset:  true,
		})
		if sel {
			shadows = append(shadows,
				core.BoxShadow{
					Offset: core.Point{Y: 2},
					Blur:   10,
					Color:  WithAlpha(pal.Accent, 0.10),
				},
			)
		} else if hov && opts.Interactive {
			shadows = append(shadows, core.BoxShadow{
				Offset: core.Point{Y: 3},
				Blur:   12,
				Color:  pal.ShadowCard,
			})
		} else {
			shadows = append(shadows, core.BoxShadow{
				Offset: core.Point{Y: 1},
				Blur:   4,
				Color:  pal.ShadowCard,
			})
		}

		st := core.Style{
			Direction:    core.Column,
			CornerRadius: radius,
			Overflow:     core.Hidden,
			Background:   bg,
			BorderWidth:  1,
			BorderColor:  borderColor,
			Shadows:      shadows,
			Padding:      opts.Padding,
			Gap:          opts.Gap,
			Transition: core.Transition{
				Duration: 180 * time.Millisecond,
				Easing:   core.EaseOut,
			},
		}

		if opts.Interactive {
			if opts.OnPress != nil {
				st.Cursor = core.CursorPointer
			}
			if prs {
				st.Transform = core.Transform{ScaleX: 0.988, ScaleY: 0.988}
			} else if hov {
				st.Transform = core.Transform{TranslateY: -1.5}
			}
		}

		if opts.StyleFunc != nil {
			st = st.Merge(opts.StyleFunc())
		}
		return st
	}

	var overlay core.Node
	if opts.Interactive || opts.PingAlpha != nil {
		overlay = core.Canvas{
			Style: core.Style{
				Position:      core.Absolute,
				Top:           core.Pt(0),
				Left:          core.Pt(0),
				Right:         core.Pt(0),
				Bottom:        core.Pt(0),
				PointerEvents: core.PointerEventsNone,
			},
			Draw: func(d *core.Drawing, size core.Size) {
				if size.Width <= 0 || size.Height <= 0 {
					return
				}
				pal := g.Palette()
				hov := hovered.Get()
				ping := float32(0)
				if opts.PingAlpha != nil {
					ping = opts.PingAlpha()
				}
				if !hov && ping <= 0.01 {
					return
				}
				w, h := float32(size.Width), float32(size.Height)
				rad := float32(radius)
				if hov {
					cxPt := w * 0.5
					cyPt := h * 0.5
					if hasPtr.Get() {
						p := ptrPos.Get()
						cxPt = clampf(float32(p.X), 0, w)
						cyPt = clampf(float32(p.Y), 0, h)
					}
					glowR := float32(220)
					if w*0.72 > glowR {
						glowR = w * 0.72
					}
					d.Save()
					d.BeginPath().RoundRect(0, 0, w, h, rad).Clip()
					d.SetFillGradient(core.CanvasRadial(cxPt, cyPt, 0, cxPt, cyPt, glowR,
						core.GradientStop{Offset: 0, Color: pal.Sheen},
						core.GradientStop{Offset: 0.75, Color: WithAlpha(pal.Sheen, 0)},
					))
					d.BeginPath().Rect(0, 0, w, h).Fill()
					d.Restore()
				}
				if ping > 0.01 {
					d.Save()
					d.SetStrokeColor(WithAlpha(pal.Accent, ping*0.42))
					d.SetLineWidth(1.8)
					d.BeginPath().RoundRect(0.9, 0.9, w-1.8, h-1.8, max(0, rad-0.9)).Stroke()
					d.Restore()
				}
			},
		}
	}

	children := make([]core.Node, 0, len(g.Children)+1)
	if overlay != nil {
		children = append(children, overlay)
	}
	children = append(children, g.Children...)

	v := core.View{
		StyleFunc: styleFunc,
		Label:     opts.Label,
		LabelFunc: opts.LabelFunc,
		TestID:    opts.TestID,
		Children:  children,
		OnMouseEnter: func(e core.MouseEvent) {
			hovered.Set(true)
			ptrPos.Set(e.Position)
			hasPtr.Set(true)
		},
		OnMouseMove: func(e core.MouseEvent) {
			ptrPos.Set(e.Position)
			hasPtr.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
			pressed.Set(false)
			hasPtr.Set(false)
		},
	}

	if opts.OnPress != nil {
		v.Role = core.RoleButton
		v.OnPress = func(core.PressEvent) { opts.OnPress() }
		v.OnPressDown = func(core.PressEvent) { pressed.Set(true) }
		v.OnPressUp = func(core.PressEvent) { pressed.Set(false) }
	}
	return v
}

// GlassSidebarStyle returns the macOS-26-style inset floating Liquid Glass sidebar style.
func GlassSidebarStyle(pal Palette, width core.Points) core.Style {
	return core.Style{
		Direction:      core.Column,
		Width:          core.Pt(width),
		FlexShrink:     core.NoShrink,
		CornerRadius:   22,
		Padding:        core.All(14),
		JustifyContent: core.JustifySpaceBetween,
		Gap:            14,
		Background:     pal.SidebarBg,
		BorderWidth:    1,
		BorderColor:    pal.RimEdge,
		Shadows: []core.BoxShadow{
			{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
			{Offset: core.Point{Y: 8}, Blur: 24, Color: pal.ShadowCard},
		},
	}
}

// GlassPopoverStyle returns the floating Liquid Glass popover surface style.
func GlassPopoverStyle(pal Palette, width core.Points) core.Style {
	edge := RGBA8(15, 23, 42, 0.10)
	if pal.Dark {
		edge = RGBA8(255, 255, 255, 0.14)
	}
	st := core.Style{
		Direction:    core.Column,
		CornerRadius: 16,
		Padding:      core.All(8),
		Background:   pal.PopoverBg,
		BorderWidth:  1,
		BorderColor:  edge,
		Shadows: []core.BoxShadow{
			{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
			{Offset: core.Point{Y: 16}, Blur: 40, Color: pal.ShadowPopover},
		},
	}
	if width > 0 {
		st.Width = core.Pt(width)
	}
	return st
}

// SegmentedPill renders an Apple-style spring segmented pill with a smoothly sliding thumb
// driven natively by core.View.Follow + core.LayoutSpring.
type SegmentedPill struct {
	Palette    func() Palette
	Selected   func() int
	Labels     func() []string
	Count      int
	OnSelect   func(index int)
	Width      core.Points
	Height     core.Points
	FontSize   core.Points
	PaddingX   core.Points
	GlassTrack bool
	TestID     string
	ItemIDPref string
}

// Render implements core.Node.
func (s SegmentedPill) Render(cx *core.Scope) core.Node {
	n := s.Count
	if n <= 0 && s.Labels != nil {
		n = len(s.Labels())
	}
	if n <= 0 {
		return nil
	}

	height := s.Height
	if height <= 0 {
		height = 28
	}
	fontSize := s.FontSize
	if fontSize <= 0 {
		fontSize = 11.5
	}
	padX := s.PaddingX
	if padX <= 0 {
		padX = 10
	}

	refs := make([]*core.Ref, n)
	for i := range refs {
		refs[i] = new(core.Ref)
	}

	innerR := (height - 6) / 2

	thumb := core.View{
		Follow: func() *core.Ref {
			idx := s.Selected()
			if idx < 0 || idx >= n {
				idx = 0
			}
			return refs[idx]
		},
		FollowTransition: &core.LayoutTransition{
			Curve:    core.LayoutSpring,
			Duration: 260 * time.Millisecond,
		},
		StyleFunc: func() core.Style {
			pal := s.Palette()
			return core.Style{
				Position:      core.Absolute,
				Top:           core.Pt(3),
				Bottom:        core.Pt(3),
				CornerRadius:  innerR,
				Background:    pal.SegPill,
				BorderWidth:   0.75,
				BorderColor:   ScaleAlpha(pal.RimTop, 0.55),
				PointerEvents: core.PointerEventsNone,
				Shadows: []core.BoxShadow{
					{Offset: core.Point{Y: 2}, Blur: 8, Color: pal.ShadowPill},
				},
			}
		},
	}

	children := make([]core.Node, 0, n+1)
	children = append(children, thumb)
	for i := 0; i < n; i++ {
		idx := i
		labelOf := func() string {
			if s.Labels == nil {
				return ""
			}
			ls := s.Labels()
			if idx < len(ls) {
				return ls[idx]
			}
			return ""
		}
		itemID := ""
		if s.ItemIDPref != "" {
			itemID = s.ItemIDPref + "-" + itoa(idx)
		}
		itemHov := core.NewSignal(cx, false)
		children = append(children, core.View{
			Ref:       refs[idx],
			Role:      core.RoleTab,
			Selected:  func() bool { return s.Selected() == idx },
			LabelFunc: labelOf,
			TestID:    itemID,
			Style: core.Style{
				FlexGrow:       1,
				FlexBasis:      core.Pt(0),
				Height:         core.Pct(100),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Padding:        core.Symmetric(0, padX),
				CornerRadius:   innerR,
				Cursor:         core.CursorPointer,
			},
			OnMouseEnter: func(core.MouseEvent) { itemHov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { itemHov.Set(false) },
			OnPress: func(core.PressEvent) {
				if s.OnSelect != nil && s.Selected() != idx {
					s.OnSelect(idx)
				}
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: labelOf,
					MaxLines:    1,
					StyleFunc: func() core.Style {
						pal := s.Palette()
						active := s.Selected() == idx
						col := pal.Ink2
						w := core.FontWeightMedium
						if active {
							col = pal.Ink1
							w = core.FontWeightSemibold
						} else if itemHov.Get() {
							col = pal.Ink1
						}
						return core.Style{
							FontSize:   fontSize,
							FontWeight: w,
							Color:      col,
							WhiteSpace: core.WhiteSpaceNoWrap,
						}
					},
				},
			},
		})
	}

	return core.View{
		TestID: s.TestID,
		Role:   core.RoleTabList,
		StyleFunc: func() core.Style {
			pal := s.Palette()
			bg := pal.SegBg
			shadows := []core.BoxShadow{
				{Offset: core.Point{Y: 1}, Blur: 2, Color: RGBA8(0, 0, 0, 0.06), Inset: true},
			}
			borderW := core.Points(0)
			borderCol := core.Transparent
			if s.GlassTrack {
				bg = pal.CardBg
				borderW = 1
				borderCol = pal.RimEdge
				shadows = []core.BoxShadow{
					{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
				}
			}
			st := core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Height:       core.Pt(height),
				Padding:      core.All(3),
				CornerRadius: height / 2,
				Background:   bg,
				BorderWidth:  borderW,
				BorderColor:  borderCol,
				Shadows:      shadows,
			}
			if s.Width > 0 {
				st.Width = core.Pt(s.Width)
			}
			return st
		},
		Children: children,
	}
}

// LiquidProgressBar draws a rounded liquid progress tube with smooth width interpolation
// and an optional shimmer sweep when active (idle when Shimmer returns false -> 0% GPU).
type LiquidProgressBar struct {
	Palette func() Palette
	Ratio   func() float32
	Color   func() core.Color
	Height  core.Points
	Opacity float32
	Shimmer func() bool
	Tick    func() float64 // optional 0..1 shimmer phase updated at 30fps only while active
	TestID  string
}

// Render implements core.Node.
func (b LiquidProgressBar) Render(cx *core.Scope) core.Node {
	height := b.Height
	if height <= 0 {
		height = 6
	}
	opacity := b.Opacity
	if opacity <= 0 {
		opacity = 1
	}

	return core.Canvas{
		TestID: b.TestID,
		Style: core.Style{
			Width:        core.Pct(100),
			Height:       core.Pt(height),
			CornerRadius: height / 2,
			Overflow:     core.Hidden,
		},
		Draw: func(d *core.Drawing, size core.Size) {
			if size.Width <= 0 || size.Height <= 0 {
				return
			}
			pal := b.Palette()
			w, h := float32(size.Width), float32(size.Height)
			rad := h / 2

			// Track background.
			d.SetFillColor(pal.Track)
			d.BeginPath().RoundRect(0, 0, w, h, rad).Fill()

			ratio := clamp01(b.Ratio())
			fillW := w * ratio
			if fillW < 1 {
				return
			}
			fillCol := ScaleAlpha(b.Color(), opacity)
			d.Save()
			d.BeginPath().RoundRect(0, 0, fillW, h, rad).Clip()
			d.SetFillColor(fillCol)
			d.BeginPath().Rect(0, 0, fillW, h).Fill()

			if b.Shimmer != nil && b.Shimmer() && fillW > 24 && b.Tick != nil {
				phase := b.Tick()
				if phase < 0.58 {
					t := float32(phase / 0.58)
					sweepW := max(fillW*0.42, float32(28))
					sx := -sweepW + (fillW+sweepW*1.6)*t
					sheenColor := RGBA8(255, 255, 255, 0.38)
					if pal.Dark {
						sheenColor = RGBA8(255, 255, 255, 0.24)
					}
					d.SetFillGradient(core.CanvasLinear(sx, 0, sx+sweepW, 0,
						core.GradientStop{Offset: 0, Color: core.Transparent},
						core.GradientStop{Offset: 0.5, Color: sheenColor},
						core.GradientStop{Offset: 1, Color: core.Transparent},
					))
					d.BeginPath().Rect(sx, 0, sweepW, h).Fill()
				}
			}
			d.Restore()
		},
	}
}

// SegmentedContextBar draws a macOS-Storage-style multi-color stacked context window bar
// with subtle segment dividers, optional danger ring, shimmer sweep, and pointer hover hit-testing.
type SegmentedContextBar struct {
	Palette      func() Palette
	TotalRatio   func() float32
	Segments     func() []model.ContextSegment
	Height       func() core.Points
	Opacity      float32
	Shimmer      func() bool
	WarnBorder   func() bool
	HighlightIdx func() int
	OnHoverSeg   func(idx int)
	Tick         func() float64
	TestID       string
}

// Render implements core.Node.
func (s SegmentedContextBar) Render(cx *core.Scope) core.Node {
	opacity := s.Opacity
	if opacity <= 0 {
		opacity = 1
	}
	barWidth := core.NewSignal(cx, core.Points(0))

	hitSegment := func(px float32) int {
		segs := s.Segments()
		var segSum int64
		for _, sg := range segs {
			if sg.Tokens > 0 {
				segSum += sg.Tokens
			}
		}
		if segSum <= 0 {
			return -1
		}
		w := float32(barWidth.Get())
		fillW := w * clamp01(s.TotalRatio())
		if fillW <= 1 || px < 0 || px > fillW {
			return -1
		}
		cursor := float32(0)
		for i, sg := range segs {
			if sg.Tokens <= 0 {
				continue
			}
			sw := fillW * (float32(sg.Tokens) / float32(segSum))
			if px >= cursor && px <= cursor+sw {
				return i
			}
			cursor += sw
		}
		return -1
	}

	heightOf := func() core.Points {
		if s.Height != nil {
			if h := s.Height(); h > 0 {
				return h
			}
		}
		return 8
	}

	return core.View{
		TestID: s.TestID,
		StyleFunc: func() core.Style {
			pal := s.Palette()
			h := heightOf()
			st := core.Style{
				Width:        core.Pct(100),
				Height:       core.Pt(h),
				CornerRadius: h / 2,
				Background:   pal.Track,
				Overflow:     core.Hidden,
			}
			if s.WarnBorder != nil && s.WarnBorder() {
				st.BorderWidth = 1.2
				st.BorderColor = WithAlpha(pal.Danger, 0.75)
			}
			return st
		},
		OnLayout: func(b core.Bounds) {
			barWidth.Set(b.Size.Width)
		},
		OnMouseEnter: func(e core.MouseEvent) {
			if s.OnHoverSeg != nil {
				s.OnHoverSeg(hitSegment(float32(e.Position.X)))
			}
		},
		OnMouseMove: func(e core.MouseEvent) {
			if s.OnHoverSeg != nil {
				s.OnHoverSeg(hitSegment(float32(e.Position.X)))
			}
		},
		OnMouseLeave: func(core.MouseEvent) {
			if s.OnHoverSeg != nil {
				s.OnHoverSeg(-1)
			}
		},
		Children: []core.Node{
			core.Canvas{
				Style: core.Style{
					Width:         core.Pct(100),
					Height:        core.Pct(100),
					PointerEvents: core.PointerEventsNone,
				},
				Draw: func(d *core.Drawing, size core.Size) {
					if size.Width <= 0 || size.Height <= 0 {
						return
					}
					pal := s.Palette()
					w, h := float32(size.Width), float32(size.Height)
					fillW := w * clamp01(s.TotalRatio())
					if fillW < 1 {
						return
					}
					rad := h / 2
					segs := s.Segments()
					var segSum int64
					for _, sg := range segs {
						if sg.Tokens > 0 {
							segSum += sg.Tokens
						}
					}

					d.Save()
					d.BeginPath().RoundRect(0, 0, fillW, h, rad).Clip()

					if segSum <= 0 {
						fill := pal.Accent
						if s.WarnBorder != nil && s.WarnBorder() {
							fill = pal.Danger
						}
						d.SetFillColor(ScaleAlpha(fill, opacity))
						d.BeginPath().Rect(0, 0, fillW, h).Fill()
					} else {
						activeHi := -1
						if s.HighlightIdx != nil {
							activeHi = s.HighlightIdx()
						}
						widths := make([]float32, len(segs))
						var sumW float32
						for i, sg := range segs {
							if sg.Tokens <= 0 {
								continue
							}
							sw := fillW * (float32(sg.Tokens) / float32(segSum))
							if fillW >= 18 && sw < 2.5 {
								sw = 2.5
							}
							widths[i] = sw
							sumW += sw
						}
						scale := float32(1)
						if sumW > 0 {
							scale = fillW / sumW
						}

						sepCol := RGBA8(255, 255, 255, 0.72)
						if pal.Dark {
							sepCol = RGBA8(18, 22, 32, 0.75)
						}

						x := float32(0)
						var dividers []float32
						for i, sw0 := range widths {
							if sw0 <= 0 {
								continue
							}
							sw := sw0 * scale
							segAlpha := opacity
							if activeHi >= 0 {
								if i == activeHi {
									segAlpha = 1.0
								} else {
									segAlpha = opacity * 0.38
								}
							}
							if x > 0.5 {
								dividers = append(dividers, x)
							}
							col := WithAlpha(SegmentColor(pal, segs[i].Key), segAlpha)
							d.SetFillColor(col)
							d.BeginPath().Rect(x, 0, sw+0.4, h).Fill()
							x += sw
						}
						d.SetFillColor(sepCol)
						for _, dx := range dividers {
							d.BeginPath().Rect(dx-0.6, 0, 1.2, h).Fill()
						}
					}

					if s.Shimmer != nil && s.Shimmer() && fillW > 24 && s.Tick != nil {
						phase := s.Tick()
						if phase < 0.58 {
							t := float32(phase / 0.58)
							sweepW := max(fillW*0.42, float32(28))
							sx := -sweepW + (fillW+sweepW*1.6)*t
							sheenColor := RGBA8(255, 255, 255, 0.34)
							if pal.Dark {
								sheenColor = RGBA8(255, 255, 255, 0.22)
							}
							d.SetFillGradient(core.CanvasLinear(sx, 0, sx+sweepW, 0,
								core.GradientStop{Offset: 0, Color: core.Transparent},
								core.GradientStop{Offset: 0.5, Color: sheenColor},
								core.GradientStop{Offset: 1, Color: core.Transparent},
							))
							d.BeginPath().Rect(sx, 0, sweepW, h).Fill()
						}
					}

					d.Restore()
				},
			},
		},
	}
}

// DrawVibrantLiquidWash paints a crisp, restrained macOS architectural surface
// over OS vibrancy — neutral alabaster in Light mode and deep obsidian in Dark mode.
func DrawVibrantLiquidWash(d *core.Drawing, size core.Size, pal Palette) {
	w, h := float32(size.Width), float32(size.Height)
	if w <= 0 || h <= 0 {
		return
	}
	if pal.Dark {
		d.SetFillGradient(core.CanvasLinear(0, 0, 0, h,
			core.GradientStop{Offset: 0, Color: RGBA8(14, 16, 22, 0.88)},
			core.GradientStop{Offset: 1, Color: RGBA8(11, 13, 18, 0.92)},
		))
	} else {
		d.SetFillGradient(core.CanvasLinear(0, 0, 0, h,
			core.GradientStop{Offset: 0, Color: RGBA8(245, 246, 249, 0.86)},
			core.GradientStop{Offset: 1, Color: RGBA8(238, 240, 245, 0.90)},
		))
	}
	d.BeginPath().Rect(0, 0, w, h).Fill()

	// Whisper-subtle architectural top ambient sheen (zero neon orbs).
	maxDim := max(w, h)
	drawGlowOrb(d, w, h, w*0.28, -h*0.10, maxDim*0.65, pal.BackdropGlow1)
	drawGlowOrb(d, w, h, w*0.82, h*0.05, maxDim*0.55, pal.BackdropGlow2)

	// Crisp 1px top specular glass rim along the window edge.
	d.SetStrokeColor(WithAlpha(pal.RimTop, 0.70))
	d.SetLineWidth(1)
	d.BeginPath().MoveTo(0, 0.5).LineTo(w, 0.5).Stroke()
}

// DrawAtmosphericBackdrop paints the Apple-inspired organic gradient backdrop
// when system vibrancy is unavailable.
func DrawAtmosphericBackdrop(d *core.Drawing, size core.Size, pal Palette) {
	w, h := float32(size.Width), float32(size.Height)
	if w <= 0 || h <= 0 {
		return
	}
	d.SetFillGradient(core.CanvasLinear(0, 0, w, h,
		core.GradientStop{Offset: 0, Color: pal.BackdropFrom},
		core.GradientStop{Offset: 0.48, Color: pal.BackdropMid},
		core.GradientStop{Offset: 1, Color: pal.BackdropTo},
	))
	d.BeginPath().Rect(0, 0, w, h).Fill()

	maxDim := max(w, h)
	drawGlowOrb(d, w, h, w*0.20, h*0.22, maxDim*0.55, pal.BackdropGlow1)
	drawGlowOrb(d, w, h, w*0.80, h*0.28, maxDim*0.50, pal.BackdropGlow2)
	drawGlowOrb(d, w, h, w*0.52, h*0.84, maxDim*0.48, pal.BackdropGlow3)

	d.SetFillColor(pal.ShellBg)
	d.BeginPath().Rect(0, 0, w, h).Fill()
}

func drawGlowOrb(d *core.Drawing, w, h, cx, cy, r float32, c core.Color) {
	d.SetFillGradient(core.CanvasRadial(cx, cy, 0, cx, cy, r,
		core.GradientStop{Offset: 0, Color: c},
		core.GradientStop{Offset: 1, Color: WithAlpha(c, 0)},
	))
	d.BeginPath().Rect(0, 0, w, h).Fill()
}

// StatusDot renders a quiet monochrome/accent status dot with an optional gentle breathing animation.
// When Breathing returns false, it uses zero animation frames.
type StatusDot struct {
	Size      core.Points
	Color     func() core.Color
	Breathing func() bool
	Phase     func() float64 // 0..1 breathing phase when active
	TestID    string
}

// Render implements core.Node.
func (s StatusDot) Render(*core.Scope) core.Node {
	sz := s.Size
	if sz <= 0 {
		sz = 7
	}
	return core.Canvas{
		TestID: s.TestID,
		Style: core.Style{
			Width:      core.Pt(sz),
			Height:     core.Pt(sz),
			FlexShrink: core.NoShrink,
		},
		Draw: func(d *core.Drawing, size core.Size) {
			w, h := float32(size.Width), float32(size.Height)
			if w <= 0 || h <= 0 {
				return
			}
			cx, cy := w/2, h/2
			rad := min(w, h) / 2
			alpha := float32(1.0)
			scale := float32(1.0)
			if s.Breathing != nil && s.Breathing() && s.Phase != nil {
				phase := s.Phase()
				wave := float32(0.5 + 0.5*math.Cos(phase*2*math.Pi))
				alpha = 0.45 + 0.55*wave
				scale = 0.88 + 0.12*wave
			}
			col := ScaleAlpha(s.Color(), alpha)
			r := rad * scale
			d.SetFillColor(col)
			d.BeginPath().Ellipse(cx, cy, r, r).Fill()
		},
	}
}

// FloatingPill renders a frosted Liquid Glass capsule used for chart hover readouts
// and interactive status badges (e.g. pinned request reset).
type FloatingPill struct {
	Palette     func() Palette
	ContentFunc func() string
	DotColor    func() core.Color
	StyleFunc   func() core.Style
	OnPress     func()
	LabelFunc   func() string
	TestID      string
}

// Render implements core.Node.
func (p FloatingPill) Render(cx *core.Scope) core.Node {
	hovered := core.NewSignal(cx, false)
	interactive := p.OnPress != nil

	children := make([]core.Node, 0, 2)
	if p.DotColor != nil {
		children = append(children, core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Width:        core.Pt(6),
					Height:       core.Pt(6),
					CornerRadius: 3,
					Background:   p.DotColor(),
					FlexShrink:   core.NoShrink,
				}
			},
		})
	}
	children = append(children, core.Text{
		MaxLines:    1,
		ContentFunc: p.ContentFunc,
		StyleFunc: func() core.Style {
			pal := p.Palette()
			col := pal.Ink1
			if interactive && hovered.Get() {
				col = pal.Accent
			}
			return core.Style{
				FontSize:    10.5,
				FontWeight:  core.FontWeightSemibold,
				FontVariant: core.FontTabularNums,
				Color:       col,
				WhiteSpace:  core.WhiteSpaceNoWrap,
			}
		},
	})

	v := core.View{
		TestID:    p.TestID,
		LabelFunc: p.LabelFunc,
		StyleFunc: func() core.Style {
			pal := p.Palette()
			bg := pal.PopoverBg
			borderCol := pal.RimEdge
			if interactive && hovered.Get() {
				bg = pal.CardActive
				borderCol = MixColor(pal.RimEdge, pal.Accent, 0.35)
			}
			st := core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          5,
				Padding:      core.Symmetric(3, 9),
				CornerRadius: 999,
				Background:   bg,
				BorderWidth:  1,
				BorderColor:  borderCol,
				Shadows: []core.BoxShadow{
					{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
					{Offset: core.Point{Y: 4}, Blur: 12, Color: pal.ShadowPill},
				},
			}
			if interactive {
				st.Cursor = core.CursorPointer
			} else {
				st.PointerEvents = core.PointerEventsNone
			}
			if p.StyleFunc != nil {
				st = st.Merge(p.StyleFunc())
			}
			return st
		},
		Children: children,
	}
	if interactive {
		v.Role = core.RoleButton
		v.OnMouseEnter = func(core.MouseEvent) { hovered.Set(true) }
		v.OnMouseLeave = func(core.MouseEvent) { hovered.Set(false) }
		v.OnPress = func(core.PressEvent) { p.OnPress() }
	}
	return v
}

// GlassIconButton renders a quiet circular/squircle frosted Liquid Glass icon button
// with hover elevation, optional active accent halo, and pointer cursor.
type GlassIconButton struct {
	Palette   func() Palette
	SVG       *core.SVG
	SVGFunc   func() *core.SVG
	Size      core.Points
	IconSize  core.Points
	Radius    core.Points
	Active    func() bool
	GlassBg   bool
	OnPress   func()
	LabelFunc func() string
	TestID    string
}

// Render implements core.Node.
func (b GlassIconButton) Render(cx *core.Scope) core.Node {
	hovered := core.NewSignal(cx, false)
	sz := b.Size
	if sz <= 0 {
		sz = 26
	}
	iconSz := b.IconSize
	if iconSz <= 0 {
		iconSz = 13.5
	}
	rad := b.Radius
	if rad <= 0 {
		rad = 8
	}

	return core.View{
		TestID:    b.TestID,
		Role:      core.RoleButton,
		LabelFunc: b.LabelFunc,
		StyleFunc: func() core.Style {
			pal := b.Palette()
			active := b.Active != nil && b.Active()
			st := core.Style{
				Width:          core.Pt(sz),
				Height:         core.Pt(sz),
				CornerRadius:   rad,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Cursor:         core.CursorPointer,
				FlexShrink:     core.NoShrink,
			}
			if active {
				st.Background = pal.AccentSoft
				st.BorderWidth = 1
				st.BorderColor = WithAlpha(pal.Accent, 0.28)
			} else if hovered.Get() {
				st.Background = pal.CardHover
				if b.GlassBg {
					st.BorderWidth = 1
					st.BorderColor = pal.RimEdge
					st.Shadows = []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}}
				}
			} else if b.GlassBg {
				st.Background = pal.CardBg
				st.BorderWidth = 1
				st.BorderColor = pal.RimEdge
				st.Shadows = []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}}
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
		OnPress: func(core.PressEvent) {
			if b.OnPress != nil {
				b.OnPress()
			}
		},
		Children: []core.Node{
			core.Icon{
				SVG:     b.SVG,
				SVGFunc: b.SVGFunc,
				StyleFunc: func() core.Style {
					pal := b.Palette()
					col := pal.Ink2
					if b.Active != nil && b.Active() {
						col = pal.Accent
					} else if hovered.Get() {
						col = pal.Ink1
					}
					return core.Style{
						Width:  core.Pt(iconSz),
						Height: core.Pt(iconSz),
						Color:  col,
					}
				},
			},
		},
	}
}

// BrandEmblem renders the miniature obsidian-sapphire Liquid Glass Antigravity Monitor
// orbital telemetry emblem matching the App Icon.
type BrandEmblem struct {
	Size      core.Points
	Breathing func() bool
	Phase     func() float64
	TestID    string
}

// Render implements core.Node.
func (e BrandEmblem) Render(*core.Scope) core.Node {
	sz := e.Size
	if sz <= 0 {
		sz = 22
	}
	return core.Canvas{
		TestID: e.TestID,
		Style: core.Style{
			Width:        core.Pt(sz),
			Height:       core.Pt(sz),
			CornerRadius: sz * 0.27,
			Overflow:     core.Hidden,
			FlexShrink:   core.NoShrink,
		},
		Draw: func(d *core.Drawing, size core.Size) {
			w, h := float32(size.Width), float32(size.Height)
			if w <= 0 || h <= 0 {
				return
			}
			rad := w * 0.27
			d.Save()
			d.BeginPath().RoundRect(0, 0, w, h, rad).Clip()
			// Deep cosmic sapphire glass tile base.
			d.SetFillGradient(core.CanvasLinear(0, 0, w, h,
				core.GradientStop{Offset: 0, Color: RGBA8(16, 42, 102, 1)},
				core.GradientStop{Offset: 0.55, Color: RGBA8(14, 24, 62, 1)},
				core.GradientStop{Offset: 1, Color: RGBA8(24, 24, 72, 1)},
			))
			d.BeginPath().Rect(0, 0, w, h).Fill()

			// Ambient cyan glow orb.
			cxPt, cyPt := w*0.5, h*0.5
			glowAlpha := float32(0.45)
			if e.Breathing != nil && e.Breathing() && e.Phase != nil {
				wave := float32(0.5 + 0.5*math.Cos(e.Phase()*2*math.Pi))
				glowAlpha = 0.28 + 0.36*wave
			}
			d.SetFillGradient(core.CanvasRadial(w*0.35, h*0.3, 0, w*0.35, h*0.3, w*0.75,
				core.GradientStop{Offset: 0, Color: RGBA8(56, 200, 255, glowAlpha)},
				core.GradientStop{Offset: 1, Color: RGBA8(56, 200, 255, 0)},
			))
			d.BeginPath().Rect(0, 0, w, h).Fill()

			// Orbital cyan-blue telemetry ring + warm amber sub-arc.
			ringR := w * 0.33
			d.SetStrokeColor(RGBA8(72, 204, 255, 0.92))
			d.SetLineWidth(max(float32(1.4), w*0.085))
			d.SetLineCap(core.CapRound)
			d.BeginPath().Arc(cxPt, cyPt, ringR, -math.Pi*1.15, math.Pi*0.25, false).Stroke()

			d.SetStrokeColor(RGBA8(255, 178, 56, 0.95))
			d.SetLineWidth(max(float32(1.2), w*0.072))
			d.BeginPath().Arc(cxPt, cyPt, ringR, math.Pi*0.44, math.Pi*0.72, false).Stroke()

			// Crisp center levitation pulse wave.
			d.SetStrokeColor(RGBA8(255, 255, 255, 0.96))
			d.SetLineWidth(max(float32(1.3), w*0.075))
			d.SetLineJoin(core.JoinRound)
			d.BeginPath().
				MoveTo(w*0.26, h*0.52).
				LineTo(w*0.39, h*0.52).
				LineTo(w*0.48, h*0.31).
				LineTo(w*0.58, h*0.67).
				LineTo(w*0.65, h*0.49).
				LineTo(w*0.74, h*0.49).
				Stroke()

			// Specular top bevel highlight.
			d.SetStrokeColor(RGBA8(255, 255, 255, 0.42))
			d.SetLineWidth(1)
			d.BeginPath().RoundRect(0.5, 0.5, w-1, h-1, max(0, rad-0.5)).Stroke()
			d.Restore()
		},
	}
}

// ContextRingGauge draws an Apple-style Liquid Glass radial ring gauge showing peak or
// active context window fill percentage with smooth color transitions and danger glow.
type ContextRingGauge struct {
	Palette   func() Palette
	Ratio     func() float32 // 0..1
	LabelFunc func() string
	Warn      func() bool
	Size      core.Points
	TestID    string
}

// Render implements core.Node.
func (g ContextRingGauge) Render(cx *core.Scope) core.Node {
	sz := g.Size
	if sz <= 0 {
		sz = 54
	}
	return core.View{
		TestID: g.TestID,
		Style: core.Style{
			Width:          core.Pt(sz),
			Height:         core.Pt(sz),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			FlexShrink:     core.NoShrink,
		},
		Children: []core.Node{
			core.Canvas{
				Style: core.Style{
					Position:      core.Absolute,
					Top:           core.Pt(0),
					Left:          core.Pt(0),
					Right:         core.Pt(0),
					Bottom:        core.Pt(0),
					PointerEvents: core.PointerEventsNone,
				},
				Draw: func(d *core.Drawing, size core.Size) {
					w, h := float32(size.Width), float32(size.Height)
					if w <= 0 || h <= 0 {
						return
					}
					pal := g.Palette()
					ratio := clamp01(g.Ratio())
					warn := g.Warn != nil && g.Warn()

					cxPt, cyPt := w/2, h/2
					strokeW := max(float32(2.6), min(w, h)*0.095)
					r := min(w, h)/2 - strokeW/2 - 1.0

					// Track ring.
					d.SetStrokeColor(pal.RingBg)
					d.SetLineWidth(strokeW)
					d.SetLineCap(core.CapRound)
					d.BeginPath().Arc(cxPt, cyPt, r, 0, 2*math.Pi, false).Stroke()

					if ratio > 0.005 {
						arcCol := pal.Accent
						if warn {
							arcCol = pal.Danger
						} else if ratio >= 0.65 {
							arcCol = pal.Amber
						}
						// Whisper-subtle halo behind progress arc.
						d.SetStrokeColor(WithAlpha(arcCol, 0.12))
						d.SetLineWidth(strokeW + 2.2)
						startA := float32(-math.Pi / 2)
						endA := startA + ratio*float32(2*math.Pi)
						d.BeginPath().Arc(cxPt, cyPt, r, startA, endA, false).Stroke()

						d.SetStrokeColor(arcCol)
						d.SetLineWidth(strokeW)
						d.BeginPath().Arc(cxPt, cyPt, r, startA, endA, false).Stroke()
					}
				},
			},
			core.Show{
				When: func() bool { return g.LabelFunc != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: g.LabelFunc,
						StyleFunc: func() core.Style {
							pal := g.Palette()
							col := pal.Ink1
							if g.Warn != nil && g.Warn() {
								col = pal.Danger
							}
							return core.Style{
								FontSize:      11,
								FontWeight:    core.FontWeightSemibold,
								LetterSpacing: -0.3,
								FontVariant:   core.FontTabularNums,
								Color:         col,
								WhiteSpace:    core.WhiteSpaceNoWrap,
							}
						},
					}
				},
			},
		},
	}
}

// MiniSparkline renders a crisp architectural monotone cubic trend sparkline.
type MiniSparkline struct {
	Values  func() []float64
	Color   func() core.Color
	ShowDot func() bool
	Height  core.Points
	TestID  string
}

// Render implements core.Node.
func (s MiniSparkline) Render(*core.Scope) core.Node {
	h := s.Height
	if h <= 0 {
		h = 16
	}
	return core.Canvas{
		TestID: s.TestID,
		Style: core.Style{
			Width:         core.Pct(100),
			Height:        core.Pt(h),
			PointerEvents: core.PointerEventsNone,
		},
		Draw: func(d *core.Drawing, size core.Size) {
			vals := s.Values()
			n := len(vals)
			w, ch := float32(size.Width), float32(size.Height)
			if n < 2 || w <= 8 || ch <= 4 {
				return
			}
			minV, maxV := vals[0], vals[0]
			for _, v := range vals[1:] {
				if v < minV {
					minV = v
				}
				if v > maxV {
					maxV = v
				}
			}
			span := maxV - minV
			xs := make([]float32, n)
			ys := make([]float32, n)
			for i, v := range vals {
				xs[i] = float32(i) / float32(n-1)
				if span <= 1e-9 {
					ys[i] = 0.5
				} else {
					ys[i] = 0.14 + 0.76*float32((v-minV)/span)
				}
			}
			inner := ChartRect{X: 1, Y: 2, W: w - 4, H: ch - 4}
			col := s.Color()
			showDot := s.ShowDot != nil && s.ShowDot()

			if showDot {
				d.SetFillGradient(core.CanvasLinear(0, inner.Y, 0, inner.Y+inner.H,
					core.GradientStop{Offset: 0, Color: ScaleAlpha(col, 0.16)},
					core.GradientStop{Offset: 1, Color: WithAlpha(col, 0)},
				))
				d.BeginPath()
				TraceMonotoneArea(d, inner, xs, ys)
				d.Fill()
			}

			d.SetStrokeColor(col)
			if showDot {
				d.SetLineWidth(1.5)
			} else {
				d.SetLineWidth(1.2)
			}
			d.SetLineCap(core.CapRound)
			d.SetLineJoin(core.JoinRound)
			d.BeginPath()
			TraceMonotoneLine(d, inner, xs, ys)
			d.Stroke()

			if showDot {
				ex := ChartX(inner, xs[n-1])
				ey := ChartY(inner, ys[n-1])
				d.SetFillColor(ScaleAlpha(col, 0.22))
				d.BeginPath().Ellipse(ex, ey, 3.6, 3.6).Fill()
				d.SetFillColor(col)
				d.BeginPath().Ellipse(ex, ey, 2.0, 2.0).Fill()
			}
		},
	}
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
