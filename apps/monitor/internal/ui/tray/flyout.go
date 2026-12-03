package tray

import (
	"fmt"
	"math"
	"runtime"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

const (
	flyoutWidth  = core.Points(336)
	flyoutRadius = core.Points(22)
)

func (ctl *Controller) palette(cx *core.Scope) palette {
	_ = ctl.stateRevSig.Get()
	return resolvePalette(ctl.state.Settings.ThemeMode, cx.Dark())
}

func (ctl *Controller) themePalette(cx *core.Scope) theme.Palette {
	if ctl.palette(cx).Dark {
		return theme.DarkPalette()
	}
	return theme.LightPalette()
}

func (ctl *Controller) tr() *i18n.Strings {
	_ = ctl.stateRevSig.Get()
	return i18n.GetPtr(ctl.state.Settings.Language)
}

// FlyoutView mounts the Pulse-style frosted glass tray flyout inside cx.
func (ctl *Controller) FlyoutView(cx *core.Scope) core.Node {
	ctl.viewCx = cx
	ctl.stateRevSig = core.NewSignal(cx, uint64(1))
	ctl.viewModeSig = core.NewSignal(cx, ctl.state.View)
	ctl.tabSig = core.NewSignal(cx, ctl.state.Tab)
	ctl.hoverDotColSig = core.NewSignal(cx, ctl.state.HoverDotCol)
	ctl.hoverHistSig = core.NewSignal(cx, ctl.state.HoverHistIdx)
	ctl.histRangeSig = core.NewSignal(cx, ctl.state.HistoryRange)
	ctl.histMetricSig = core.NewSignal(cx, "tokens")
	ctl.sessionMenuSig = core.NewSignal(cx, ctl.state.SessionMenuOpen)
	ctl.settingsSig = core.NewSignal(cx, ctl.state.SettingsOpen)
	ctl.animTickSig = core.NewSignal(cx, uint64(0))
	ctl.breathPhaseSig = core.NewSignal(cx, 0.0)

	ctl.syncHeroTargets(true)

	cx.Cleanup(func() {
		ctl.stopBreathingLoop()
		if ctl.stopAnimTimer != nil {
			ctl.stopAnimTimer()
			ctl.stopAnimTimer = nil
		}
		ctl.animRunning = false
		ctl.viewCx = nil
	})

	cx.Effect(func() {
		_ = ctl.stateRevSig.Get()
		panelVis := ctl.panel == nil || ctl.panel.Visible()
		conv, hasConv := ctl.state.ActiveConversation()
		isRunning := panelVis && ((hasConv && conv.Running) || ctl.state.Snapshot.RunningCount > 0) && !cx.Env().ReduceMotion()
		if isRunning && !ctl.breathRunning {
			ctl.startBreathingLoop(cx)
		} else if !isRunning && ctl.breathRunning {
			ctl.stopBreathingLoop()
		}
	})

	bgCanvas := core.Canvas{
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
			pal := ctl.palette(cx)
			vibrant := nsgodesktop.ShowsMaterial(cx)
			if vibrant {
				if pal.Dark {
					d.SetFillGradient(core.CanvasLinear(0, 0, w, h,
						core.GradientStop{Offset: 0, Color: theme.RGBA8(22, 28, 46, 0.78)},
						core.GradientStop{Offset: 1, Color: theme.RGBA8(28, 26, 46, 0.80)},
					))
				} else {
					d.SetFillGradient(core.CanvasLinear(0, 0, w, h,
						core.GradientStop{Offset: 0, Color: theme.RGBA8(240, 246, 255, 0.82)},
						core.GradientStop{Offset: 1, Color: theme.RGBA8(248, 244, 254, 0.84)},
					))
				}
				d.BeginPath().Rect(0, 0, w, h).Fill()
			}
			// Top 1px specular rim gleam across the glass top edge.
			d.SetStrokeColor(pal.RimTop)
			d.SetLineWidth(1)
			d.BeginPath().MoveTo(16, 0.5).LineTo(w-16, 0.5).Stroke()
		},
	}

	return core.View{
		TestID: "tray-shell",
		StyleFunc: func() core.Style {
			pal := ctl.palette(cx)
			vibrant := nsgodesktop.ShowsMaterial(cx)
			st := core.Style{
				Direction:    core.Column,
				Width:        core.Pt(flyoutWidth),
				Padding:      core.All(16),
				Gap:          14,
				Overflow:     core.Hidden,
				CornerRadius: flyoutRadius,
				BorderWidth:  1,
				BorderColor:  pal.RimEdge,
				Color:        pal.Ink1,
			}
			if !vibrant {
				st.Background = pal.FlyoutOpaque
			} else if runtime.GOOS == "windows" {
				st.CornerRadius = 0
				st.BorderWidth = 0
			}
			return st
		},
		Children: []core.Node{
			bgCanvas,
			core.Show{
				When: func() bool { return ctl.viewModeSig.Get() == ViewHistory },
				Then: func(cx *core.Scope) core.Node { return ctl.buildHistoryView(cx) },
				Else: func(cx *core.Scope) core.Node {
					return core.Group{
						ctl.buildSegmentedTabs(cx),
						ctl.buildHeader(cx),
						ctl.buildHeroPair(cx),
						ctl.buildDotMatrixBlock(cx),
						ctl.buildMiddleSection(cx),
						ctl.buildBottomSection(cx),
					}
				},
			},
			ctl.buildFooter(cx),
		},
	}
}

func (ctl *Controller) buildSegmentedTabs(cx *core.Scope) core.Node {
	return theme.SegmentedPill{
		TestID:     "tray-seg",
		ItemIDPref: "tab",
		Palette:    func() theme.Palette { return ctl.themePalette(cx) },
		Count:      3,
		Height:     32,
		FontSize:   12,
		PaddingX:   6,
		Labels: func() []string {
			tabs := ctl.tr().TrayTabs
			return []string{tabs[0], tabs[1], tabs[2]}
		},
		Selected: func() int { return int(ctl.tabSig.Get()) },
		OnSelect: func(idx int) {
			ctl.state.SetTab(Tab(idx))
			ctl.syncHeroTargets(false)
			ctl.bumpState()
			ctl.kickAnimLoop()
		},
	}
}

func (ctl *Controller) buildHeader(cx *core.Scope) core.Node {
	return core.View{
		TestID: "tray-hdr",
		Style: core.Style{
			Direction:      core.Row,
			Width:          core.Pct(100),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            8,
		},
		Children: []core.Node{
			// Left: Miniature brand emblem (Overview) or tab icon pill + Section title.
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
				Children: []core.Node{
					core.Show{
						When: func() bool { return ctl.tabSig.Get() == TabOverview },
						Then: func(cx *core.Scope) core.Node {
							return theme.BrandEmblem{
								TestID: "tray-brand-emblem",
								Size:   24,
								Breathing: func() bool {
									_ = ctl.stateRevSig.Get()
									conv, ok := ctl.state.ActiveConversation()
									return (ok && conv.Running) || ctl.state.Snapshot.RunningCount > 0
								},
								Phase: ctl.breathPhaseSig.Get,
							}
						},
						Else: func(cx *core.Scope) core.Node {
							return core.View{
								StyleFunc: func() core.Style {
									return core.Style{
										Width:          core.Pt(24),
										Height:         core.Pt(24),
										CornerRadius:   8,
										Background:     ctl.palette(cx).AccentSoft,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifyCenter,
									}
								},
								Children: []core.Node{
									core.Icon{
										SVGFunc: func() *core.SVG {
											if ctl.tabSig.Get() == TabPerf {
												return iconPerf
											}
											return iconTree
										},
										StyleFunc: func() core.Style {
											return core.Style{Width: core.Pt(13), Height: core.Pt(13), Color: ctl.palette(cx).Accent}
										},
									},
								},
							}
						},
					},
					core.Text{
						MaxLines: 1,
						ContentFunc: func() string {
							tr := ctl.tr()
							switch ctl.tabSig.Get() {
							case TabPerf:
								return tr.TrayTitlePerf
							case TabAgents:
								return tr.TrayTitleAgents
							default:
								return tr.TrayTitleOverview
							}
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   13,
								FontWeight: core.FontWeightSemibold,
								Color:      ctl.palette(cx).Ink1,
							}
						},
					},
				},
			},
			// Right: Multi-conversation switcher capsule + popover.
			ctl.buildConvSwitcherPopover(cx),
		},
	}
}

func (ctl *Controller) buildHeroPair(cx *core.Scope) core.Node {
	heroInfo := func() (lbl1, val1, sub1, lbl2, val2, sub2 string) {
		_ = ctl.stateRevSig.Get()
		_ = ctl.animTickSig.Get()
		tr := ctl.tr()
		conv, hasConv := ctl.state.ActiveConversation()
		var lastTPS, lastTTFT float64
		if hasConv {
			if conv.TreeMetrics.LatestRequest != nil {
				lastTPS = conv.TreeMetrics.LatestRequest.DecodeTPS
				lastTTFT = conv.TreeMetrics.LatestRequest.TTFT.Seconds()
			} else {
				lastTPS = conv.TreeMetrics.WeightedDecodeTPS
				lastTTFT = conv.TreeMetrics.AvgTTFT.Seconds()
			}
		}

		switch ctl.tabSig.Get() {
		case TabPerf:
			lbl1 = tr.TrayHeroTPS
			val1 = FormatTPS(ctl.springs.Value("h1", lastTPS))
			sub1 = fmt.Sprintf(tr.TrayAvgShort, fmt.Sprintf("%.0f", conv.TreeMetrics.WeightedDecodeTPS))
			lbl2 = tr.TrayHeroTTFT
			val2 = fmt.Sprintf("%.2fs", max(0.0, ctl.springs.Value("h2", lastTTFT)))
			sub2 = fmt.Sprintf(tr.TrayAvgShort, fmt.Sprintf("%.2fs", conv.TreeMetrics.AvgTTFT.Seconds()))
		case TabAgents:
			rootCost := conv.Root.Metrics.SessionCostUSD
			subCost := conv.SubagentsCostUSD
			totalCost := conv.TreeMetrics.SessionCostUSD
			rootShare, subShare := 0.0, 0.0
			if totalCost > 0 {
				switch {
				case subCost <= 0:
					rootShare = 100
				case rootCost <= 0:
					subShare = 100
				default:
					rootShare = math.Round((rootCost / totalCost) * 100)
					subShare = 100 - rootShare
				}
			}
			lbl1 = tr.MainAgent
			val1 = FormatUSD(ctl.springs.Value("h1", rootCost))
			sub1 = fmt.Sprintf("%.0f%%", rootShare)
			lbl2 = tr.TrayHeroSubCost
			val2 = FormatUSD(ctl.springs.Value("h2", subCost))
			sub2 = fmt.Sprintf("%.0f%%", subShare)
		default:
			lbl1 = tr.TrayHeroTurnCost
			val1 = FormatUSD(ctl.springs.Value("h1", conv.TreeMetrics.TurnCostUSD))
			sub1 = fmt.Sprintf("/ %s", FormatUSD(conv.TreeMetrics.SessionCostUSD))
			lbl2 = tr.TrayHeroTPS
			val2 = FormatTPS(ctl.springs.Value("h2", lastTPS))
			sub2 = "t/s"
		}
		return
	}

	return core.View{
		TestID: "tray-heroes",
		Style:  core.Style{Direction: core.Row, Width: core.Pct(100), Gap: 14},
		Children: []core.Node{
			ctl.buildHeroCol(cx,
				func() core.Color { return ctl.palette(cx).Accent },
				func() string { l, _, _, _, _, _ := heroInfo(); return l },
				func() string { _, v, _, _, _, _ := heroInfo(); return v },
				func() string { _, _, s, _, _, _ := heroInfo(); return s },
			),
			ctl.buildHeroCol(cx,
				func() core.Color { return ctl.palette(cx).Amber },
				func() string { _, _, _, l, _, _ := heroInfo(); return l },
				func() string { _, _, _, _, v, _ := heroInfo(); return v },
				func() string { _, _, _, _, _, s := heroInfo(); return s },
			),
		},
	}
}

func (ctl *Controller) buildHeroCol(cx *core.Scope, dotCol func() core.Color, label, value, sub func() string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), Gap: 5},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
				Children: []core.Node{
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3, Background: dotCol(), FlexShrink: core.NoShrink}
						},
					},
					core.Text{
						MaxLines:    1,
						ContentFunc: label,
						StyleFunc:   func() core.Style { return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink2} },
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignBaseline, Gap: 5},
				Children: []core.Node{
					core.Text{
						MaxLines:    1,
						ContentFunc: value,
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    22,
								FontWeight:  core.FontWeightSemibold,
								FontVariant: core.FontTabularNums,
								Color:       ctl.palette(cx).Ink1,
							}
						},
					},
					core.Text{
						MaxLines:    1,
						ContentFunc: sub,
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    11,
								FontVariant: core.FontTabularNums,
								Color:       ctl.palette(cx).Ink3,
							}
						},
					},
				},
			},
		},
	}
}

func (ctl *Controller) buildDotMatrixBlock(cx *core.Scope) core.Node {
	boxW := core.NewSignal(cx, core.Points(0))

	updateHover := func(px float32) {
		col := HoverColumn(px, float32(boxW.Get()))
		if col != ctl.state.HoverDotCol {
			ctl.state.HoverDotCol = col
			ctl.hoverDotColSig.Set(col)
		}
	}

	return core.View{
		TestID: "dot-block",
		Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 4},
		Children: []core.Node{
			// Micro floating inspection pill above dot matrix on column hover.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					Height:         core.Pt(18),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyEnd,
				},
				Children: []core.Node{
					core.Show{
						When: func() bool {
							_ = ctl.stateRevSig.Get()
							_, txt := ctl.state.HoverSummary(ctl.hoverDotColSig.Get())
							return txt != ""
						},
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "dot-pill",
								StyleFunc: func() core.Style {
									pal := ctl.palette(cx)
									return core.Style{
										Padding:      core.Symmetric(2, 8),
										CornerRadius: 9,
										Background:   pal.SegPill,
										BorderWidth:  0.75,
										BorderColor:  pal.SegPillBorder,
										Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 2}, Blur: 6, Color: pal.Shadow}},
									}
								},
								Children: []core.Node{
									core.Text{
										MaxLines: 1,
										ContentFunc: func() string {
											_ = ctl.stateRevSig.Get()
											_, txt := ctl.state.HoverSummary(ctl.hoverDotColSig.Get())
											return txt
										},
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:    10,
												FontWeight:  core.FontWeightMedium,
												FontVariant: core.FontTabularNums,
												Color:       ctl.palette(cx).Ink1,
											}
										},
									},
								},
							}
						},
					},
				},
			},
			core.View{
				TestID: "dot-matrix",
				Style: core.Style{
					Width:  core.Pct(100),
					Height: core.Pt(58),
					Cursor: core.CursorCrosshair,
				},
				OnLayout:     func(b core.Bounds) { boxW.Set(b.Size.Width) },
				OnMouseEnter: func(e core.MouseEvent) { updateHover(float32(e.Position.X)) },
				OnMouseMove:  func(e core.MouseEvent) { updateHover(float32(e.Position.X)) },
				OnMouseLeave: func(core.MouseEvent) {
					if ctl.state.HoverDotCol != -1 {
						ctl.state.HoverDotCol = -1
						ctl.hoverDotColSig.Set(-1)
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
							_ = ctl.stateRevSig.Get()
							_ = ctl.animTickSig.Get()
							_ = ctl.hoverDotColSig.Get()
							drawDotMatrix(d, size, ctl.state, ctl.palette(cx))
						},
					},
				},
			},
		},
	}
}

func (ctl *Controller) buildFooter(cx *core.Scope) core.Node {
	openHov := core.NewSignal(cx, false)
	histHov := core.NewSignal(cx, false)

	return core.View{
		TestID: "tray-footer",
		StyleFunc: func() core.Style {
			return core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Edges{Top: 12},
				Borders:        core.Edges{Top: 1},
				BorderColors:   core.EdgeColors{Top: ctl.palette(cx).Divider},
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
			}
		},
		Children: []core.Node{
			core.View{
				TestID:    "open-desktop-btn",
				Role:      core.RoleButton,
				LabelFunc: func() string { return ctl.tr().TrayOpenDesktop },
				StyleFunc: func() core.Style {
					pal := ctl.palette(cx)
					bg := pal.SegBg
					if openHov.Get() {
						bg = pal.CardHover
					}
					return core.Style{
						Padding:      core.Symmetric(6, 14),
						CornerRadius: 14,
						Background:   bg,
						Cursor:       core.CursorPointer,
					}
				},
				OnMouseEnter: func(core.MouseEvent) { openHov.Set(true) },
				OnMouseLeave: func(core.MouseEvent) { openHov.Set(false) },
				OnPress:      func(core.PressEvent) { ctl.openDesktop() },
				Children: []core.Node{
					core.Text{
						MaxLines:    1,
						ContentFunc: func() string { return ctl.tr().TrayOpenDesktop },
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink1}
						},
					},
				},
			},
			core.View{
				TestID: "tray-footer-actions",
				Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.NoShrink},
				Children: []core.Node{
					theme.GlassIconButton{
						TestID:    "tray-quick-hud",
						Palette:   func() theme.Palette { return ctl.themePalette(cx) },
						Size:      28,
						IconSize:  13.5,
						Radius:    10,
						SVG:       theme.IconHUD,
						LabelFunc: func() string { return ctl.tr().HUDToggleTip },
						OnPress: func() {
							ctl.HideFlyout()
							if ctl.opts.Callbacks.OnOpenHUD != nil {
								ctl.opts.Callbacks.OnOpenHUD()
								return
							}
							ctl.openDesktop()
						},
					},
					theme.GlassIconButton{
						TestID:   "tray-quick-theme",
						Palette:  func() theme.Palette { return ctl.themePalette(cx) },
						Size:     28,
						IconSize: 13.5,
						Radius:   10,
						SVGFunc: func() *core.SVG {
							if ctl.palette(cx).Dark {
								return theme.IconMoon
							}
							return theme.IconSun
						},
						LabelFunc: func() string { return ctl.tr().QuickThemeTip },
						OnPress: func() {
							next := theme.ModeDark
							if ctl.palette(cx).Dark {
								next = theme.ModeLight
							}
							ctl.updateSettings(func(s *model.Settings) { s.ThemeMode = next })
						},
					},
					core.View{
						TestID:    "tray-history-nav",
						Role:      core.RoleButton,
						LabelFunc: func() string { return ctl.tr().HistoryTitle },
						StyleFunc: func() core.Style {
							pal := ctl.palette(cx)
							active := ctl.viewModeSig.Get() == ViewHistory
							st := core.Style{
								Width:          core.Pt(28),
								Height:         core.Pt(28),
								CornerRadius:   10,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
								Cursor:         core.CursorPointer,
							}
							if active {
								st.Background = pal.AccentSoft
								st.BorderWidth = 1
								st.BorderColor = theme.WithAlpha(pal.Accent, 0.24)
							} else if histHov.Get() {
								st.Background = pal.SegBg
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { histHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { histHov.Set(false) },
						OnPress: func(core.PressEvent) {
							ctl.state.ToggleView(ViewHistory)
							if ctl.state.View == ViewHistory {
								ctl.histHasCache = false
							}
							ctl.bumpState()
							ctl.notifyViewActivity()
						},
						Children: []core.Node{
							core.Icon{
								SVG: theme.IconBarChart,
								StyleFunc: func() core.Style {
									pal := ctl.palette(cx)
									col := pal.Ink2
									if ctl.viewModeSig.Get() == ViewHistory {
										col = pal.Accent
									} else if histHov.Get() {
										col = pal.Ink1
									}
									return core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: col}
								},
							},
						},
					},
					ctl.buildSettingsPopover(cx),
				},
			},
		},
	}
}
