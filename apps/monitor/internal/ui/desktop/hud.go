package desktop

import (
	"fmt"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

// ToggleHUDMode switches between the full dashboard and the always-on-top Compact Floating HUD.
func (a *App) ToggleHUDMode(cx *core.Scope) {
	if a.hudModeSig == nil {
		return
	}
	a.SetHUDMode(cx, !a.hudModeSig.Get())
}

// EnterHUDMode opens Compact Floating HUD mode from an external trigger (e.g. system tray menu).
// Must be called on the engine goroutine.
func (a *App) EnterHUDMode() {
	if a.hudModeSig == nil {
		return
	}
	a.SetHUDMode(a.scopeCx, true)
}

// SetHUDMode transitions the desktop window into or out of Compact Floating HUD mode.
func (a *App) SetHUDMode(cx *core.Scope, on bool) {
	if a.hudModeSig == nil || a.hudModeSig.Get() == on {
		return
	}
	if on {
		a.CloseInspector()
		a.closeCommandPalette()
		a.sessionPopoverSig.Set(false)
		a.settingsPopoverSig.Set(false)
		a.preHUDAlwaysOnTop = a.settingsSig.Get().AlwaysOnTop
		if cx != nil {
			f := nsgodesktop.Frame(cx)
			if f.Width >= 700 && f.Height >= 450 {
				a.savedFullFrame = f
				a.hasSavedFrame = true
			}
			nsgodesktop.SetWindowConstraints(cx, nsgodesktop.WindowConstraints{
				MinWidth:  360,
				MinHeight: 124,
			})
			nsgodesktop.SetWindowLevel(cx, nsgodesktop.WindowLevelFloating)
			nsgodesktop.SetWindowFrame(cx, nsgodesktop.WindowFrame{
				Width:    408,
				Height:   142,
				Animated: true,
			})
		}
		a.hudModeSig.Set(true)
		return
	}

	a.hudModeSig.Set(false)
	if cx != nil {
		nsgodesktop.SetWindowConstraints(cx, nsgodesktop.WindowConstraints{
			MinWidth:  780,
			MinHeight: 540,
		})
		restoreW := core.Points(960)
		restoreH := core.Points(640)
		if a.hasSavedFrame && a.savedFullFrame.Width >= 780 && a.savedFullFrame.Height >= 540 {
			restoreW = a.savedFullFrame.Width
			restoreH = a.savedFullFrame.Height
		}
		nsgodesktop.SetWindowFrame(cx, nsgodesktop.WindowFrame{
			Width:    restoreW,
			Height:   restoreH,
			Animated: true,
		})
		a.applyWindowLevel(a.preHUDAlwaysOnTop)
	}
	a.showToast(a.tr().ToastHUDOff)
}

func (a *App) buildCompactHUDView(cx *core.Scope) core.Node {
	expandHov := core.NewSignal(cx, false)

	metricCol := func(label func() string, val func() string, dot func() core.Color) core.Node {
		return core.View{
			Style: core.Style{
				Direction:  core.Column,
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				Gap:        2,
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Direction:  core.Row,
						Gap:        4,
						AlignItems: core.AlignCenter,
					},
					Children: []core.Node{
						core.View{
							StyleFunc: func() core.Style {
								return core.Style{
									Width:        core.Pt(5),
									Height:       core.Pt(5),
									CornerRadius: 2.5,
									Background:   dot(),
									FlexShrink:   core.NoShrink,
								}
							},
						},
						core.Text{
							MaxLines:    1,
							ContentFunc: label,
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 9.5, Color: a.palette(cx).Ink3}
							},
						},
					},
				},
				core.Text{
					MaxLines:    1,
					ContentFunc: val,
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:    13,
							FontWeight:  core.FontWeightBold,
							FontVariant: core.FontTabularNums,
							Color:       a.palette(cx).Ink1,
						}
					},
				},
			},
		}
	}

	return core.View{
		TestID:  "hud-view",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			bar := nsgodesktop.TitleBar(cx)
			topPad := core.Points(10)
			if bar.Top > 22 {
				topPad = core.Points(24)
			}
			return core.Style{
				Direction:      core.Column,
				Width:          core.Pct(100),
				Height:         core.Pct(100),
				Padding:        core.Edges{Top: topPad, Right: 12, Bottom: 10, Left: 12},
				JustifyContent: core.JustifySpaceBetween,
				Gap:            8,
			}
		},
		Children: []core.Node{
			// Top HUD row: Brand + Session Title + Expand button.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            8,
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        7,
							AlignItems: core.AlignCenter,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
						},
						Children: []core.Node{
							theme.BrandEmblem{Size: 18, Phase: a.breathingPhase},
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									if conv, ok := a.currentConversation(); ok {
										return conv.Title
									}
									return "Antigravity Monitor"
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   12,
										FontWeight: core.FontWeightSemibold,
										Color:      a.palette(cx).Ink1,
									}
								},
							},
						},
					},
					core.View{
						TestID:    "hud-expand-btn",
						Role:      core.RoleButton,
						Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
						LabelFunc: func() string { return a.tr().HUDExpandBtn },
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							bg := pal.CardBg
							if expandHov.Get() {
								bg = pal.CardHover
							}
							return core.Style{
								Direction:    core.Row,
								Gap:          4,
								AlignItems:   core.AlignCenter,
								Padding:      core.Symmetric(3, 8),
								CornerRadius: 999,
								Background:   bg,
								BorderWidth:  1,
								BorderColor:  pal.RimEdge,
								Cursor:       core.CursorPointer,
								FlexShrink:   core.NoShrink,
							}
						},
						OnMouseEnter: func(core.MouseEvent) { expandHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { expandHov.Set(false) },
						OnPress:      func(core.PressEvent) { a.SetHUDMode(cx, false) },
						Children: []core.Node{
							core.Icon{
								SVG: theme.IconExpand,
								StyleFunc: func() core.Style {
									return core.Style{Width: core.Pt(10.5), Height: core.Pt(10.5), Color: a.palette(cx).Accent}
								},
							},
							core.Text{
								ContentFunc: func() string { return a.tr().HUDExpandBtn },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   10.5,
										FontWeight: core.FontWeightSemibold,
										Color:      a.palette(cx).Ink1,
										WhiteSpace: core.WhiteSpaceNoWrap,
									}
								},
							},
						},
					},
				},
			},
			// Bottom HUD Flight Deck telemetry strip: Active-Only Ring Gauge + 4 KPI readouts.
			theme.GlassCard{
				Palette: func() theme.Palette { return a.palette(cx) },
				Options: theme.CardOptions{
					TestID:  "hud-telemetry-card",
					Radius:  8,
					Padding: core.Symmetric(8, 12),
					StyleFunc: func() core.Style {
						return core.Style{
							Direction:  core.Row,
							Width:      core.Pct(100),
							AlignItems: core.AlignCenter,
							Gap:        12,
						}
					},
				},
				Children: []core.Node{
					theme.ContextRingGauge{
						TestID:  "hud-ring-gauge",
						Palette: func() theme.Palette { return a.palette(cx) },
						Size:    44,
						Ratio: func() float32 {
							_, vm, an, ok := a.currentAnalytics()
							if !ok {
								return 0
							}
							if vm.isTreeView {
								if an.HasActivePeak {
									return float32(an.ActivePeakRatio)
								}
								return 0
							}
							return float32(vm.activeAgent.ContextRatio)
						},
						Warn: func() bool {
							_, vm, an, ok := a.currentAnalytics()
							if !ok {
								return false
							}
							wt := a.settingsSig.Get().ContextWarnThreshold
							if wt <= 0 {
								return false
							}
							if vm.isTreeView {
								return an.HasActivePeak && an.ActivePeakRatio >= wt
							}
							return vm.activeAgent.ContextRatio >= wt
						},
						LabelFunc: func() string {
							_, vm, an, ok := a.currentAnalytics()
							if !ok {
								return "—"
							}
							if vm.isTreeView {
								if !an.HasActivePeak {
									return "0%"
								}
								return fmt.Sprintf("%.0f%%", an.ActivePeakRatio*100)
							}
							return fmt.Sprintf("%.0f%%", vm.activeAgent.ContextRatio*100)
						},
					},
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
							Gap:        8,
							AlignItems: core.AlignCenter,
						},
						Children: []core.Node{
							metricCol(
								func() string { return a.tr().ColCost },
								func() string {
									_, vm, ok := a.currentScopeView()
									if !ok {
										return "—"
									}
									if vm.metrics.SessionCostUSD >= 100 {
										return theme.FormatUSD2(vm.metrics.SessionCostUSD)
									}
									return theme.FormatUSD(vm.metrics.SessionCostUSD)
								},
								func() core.Color { return a.palette(cx).Indigo },
							),
							metricCol(
								func() string { return a.tr().InspHit },
								func() string {
									_, vm, ok := a.currentScopeView()
									if !ok {
										return "—"
									}
									return theme.FormatPct(vm.metrics.WeightedCacheHitRate * 100)
								},
								func() core.Color { return a.palette(cx).Green },
							),
							metricCol(
								func() string { return "TTFT" },
								func() string {
									_, vm, ok := a.currentScopeView()
									if !ok {
										return "—"
									}
									return theme.FormatSec(vm.metrics.AvgTTFT.Seconds())
								},
								func() core.Color { return a.palette(cx).Amber },
							),
							metricCol(
								func() string { return "TPS" },
								func() string {
									_, vm, ok := a.currentScopeView()
									if !ok {
										return "—"
									}
									return theme.FormatTPS(vm.metrics.WeightedDecodeTPS)
								},
								func() core.Color { return a.palette(cx).Accent },
							),
						},
					},
				},
			},
		},
	}
}
