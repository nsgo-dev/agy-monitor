package tray

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/metrics"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func (ctl *Controller) buildHistoryView(cx *core.Scope) core.Node {
	backHov := core.NewSignal(cx, false)
	ranges := [4]history.Range{history.RangeToday, history.Range7D, history.Range30D, history.RangeAll}

	resOf := func() history.QueryResult {
		_ = ctl.stateRevSig.Get()
		_ = ctl.histRangeSig.Get()
		return ctl.queryHistory(ctl.now(cx.WallTime()))
	}

	return core.Group{
		// 1. Top Range Segmented Pill: [ Today | 7D | 30D | All ]
		theme.SegmentedPill{
			TestID:     "tray-hist-seg",
			ItemIDPref: "hrng",
			Palette:    func() theme.Palette { return ctl.themePalette(cx) },
			Count:      4,
			Height:     32,
			FontSize:   11.5,
			PaddingX:   4,
			Labels: func() []string {
				tr := ctl.tr()
				return []string{tr.HistoryRangeToday, tr.HistoryRange7D, tr.HistoryRange30D, tr.HistoryRangeAll}
			},
			Selected: func() int {
				cur := ctl.histRangeSig.Get()
				for i, r := range ranges {
					if r == cur {
						return i
					}
				}
				return 1
			},
			OnSelect: func(idx int) {
				ctl.state.SetHistoryRange(ranges[idx])
				ctl.histHasCache = false
				ctl.hoverHistSig.Set(-1)
				ctl.bumpState()
			},
		},
		// 2. Header Row: Icon pill + Title on left; Back icon pill on right.
		core.View{
			TestID: "tray-hist-hdr",
			Style: core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            8,
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
					Children: []core.Node{
						core.View{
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
									SVG: theme.IconBarChart,
									StyleFunc: func() core.Style {
										return core.Style{Width: core.Pt(13), Height: core.Pt(13), Color: ctl.palette(cx).Accent}
									},
								},
							},
						},
						core.Text{
							MaxLines:    1,
							ContentFunc: func() string { return ctl.tr().HistoryTitle },
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: ctl.palette(cx).Ink1}
							},
						},
					},
				},
				core.View{
					TestID:    "tray-hist-back",
					Role:      core.RoleButton,
					LabelFunc: func() string { return ctl.tr().BackToLive },
					StyleFunc: func() core.Style {
						pal := ctl.palette(cx)
						bg := pal.SegBg
						if backHov.Get() {
							bg = pal.CardHover
						}
						return core.Style{
							Width:          core.Pt(26),
							Height:         core.Pt(26),
							CornerRadius:   13,
							Background:     bg,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Cursor:         core.CursorPointer,
						}
					},
					OnMouseEnter: func(core.MouseEvent) { backHov.Set(true) },
					OnMouseLeave: func(core.MouseEvent) { backHov.Set(false) },
					OnPress: func(core.PressEvent) {
						ctl.state.SetView(ViewLive)
						ctl.bumpState()
						ctl.notifyViewActivity()
					},
					Children: []core.Node{
						core.Icon{
							SVG: theme.IconArrowLeft,
							StyleFunc: func() core.Style {
								return core.Style{Width: core.Pt(13), Height: core.Pt(13), Color: ctl.palette(cx).Ink2}
							},
						},
					},
				},
			},
		},
		// 3. Clickable Hero Pair: Total Tokens & Total Cost (switches bar chart metric).
		core.View{
			TestID: "tray-hist-heroes",
			Style:  core.Style{Direction: core.Row, Width: core.Pct(100), Gap: 8},
			Children: []core.Node{
				ctl.buildTrayHistHeroBtn(cx, "tray-hist-hero-tok", "tokens",
					func() core.Color { return ctl.palette(cx).Accent },
					func() string { return ctl.tr().HistoryKPITokens },
					func() string { return theme.FormatCompactTokens(resOf().TotalTokens) },
					func() string { return fmt.Sprintf(ctl.tr().HistorySubOutFmt, theme.FormatCompactTokens(resOf().OutputTokens)) },
				),
				ctl.buildTrayHistHeroBtn(cx, "tray-hist-hero-cost", "cost",
					func() core.Color { return ctl.palette(cx).Indigo },
					func() string { return ctl.tr().HistoryKPICost },
					func() string { return theme.FormatUSD2(resOf().TotalCostUSD) },
					func() string {
						res := resOf()
						tr := ctl.tr()
						if ctl.histRangeSig.Get() == history.RangeToday {
							return fmt.Sprintf(tr.HistorySubHourlyAvgFmt, theme.FormatUSD2(res.AvgCostUSD)+"/h")
						}
						return fmt.Sprintf(tr.HistorySubDailyAvgFmt, theme.FormatUSD2(res.AvgCostUSD))
					},
				),
			},
		},
		// 4. Compact Interactive Stacked Bar Chart + Floating Hover Pill.
		ctl.buildTrayHistoryBars(cx, resOf),
		// 5. Compact Summary Metrics.
		core.View{
			TestID: "tray-hist-summary",
			Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 3},
			Children: []core.Node{
				core.Dynamic(func(cx *core.Scope) core.Node {
					res := resOf()
					tr := ctl.tr()
					return core.Group{
						ctl.buildMetricPairRow(cx, "th-cache",
							tr.HistoryKPICacheSaved,
							theme.FormatUSD2(res.CacheSavedUSD),
							"/ "+fmt.Sprintf(tr.HistorySubHitFmt, fmt.Sprintf("%.1f%%", res.CacheHitRate)),
						),
						ctl.buildMetricPairRow(cx, "th-sess",
							tr.HistoryKPISessions,
							theme.FormatIntCommas(res.SessionCount),
							"/ "+fmt.Sprintf(tr.HistorySubCallsFmt, theme.FormatIntCommas(res.RequestCount)),
						),
					}
				}),
			},
		},
		// 6. Top 3 Sessions.
		core.View{
			TestID: "tray-hist-top",
			Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 4},
			Children: []core.Node{
				core.Text{
					ContentFunc: func() string { return ctl.tr().HistoryTopSessions },
					StyleFunc: func() core.Style {
						return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink3}
					},
				},
				core.Dynamic(func(cx *core.Scope) core.Node {
					res := resOf()
					tr := ctl.tr()
					if len(res.TopSessions) == 0 {
						emptyMsg := tr.HistoryEmptyRange
						if ctl.histRangeSig.Get() == history.RangeAll {
							emptyMsg = tr.HistoryEmpty
						}
						return core.Text{
							Content:   emptyMsg,
							StyleFunc: func() core.Style { return core.Style{FontSize: 11.5, Color: ctl.palette(cx).Ink3, Padding: core.Symmetric(2, 2)} },
						}
					}
					limit := min(3, len(res.TopSessions))
					rows := make([]core.Node, 0, limit)
					for i := 0; i < limit; i++ {
						rows = append(rows, ctl.buildTrayHistSessionRow(cx, res.TopSessions[i]))
					}
					return core.Group(rows)
				}),
			},
		},
	}
}

func (ctl *Controller) buildTrayHistHeroBtn(
	cx *core.Scope, testID, metric string,
	dotCol func() core.Color, label, value, sub func() string,
) core.Node {
	hov := core.NewSignal(cx, false)
	isActive := func() bool { return ctl.histMetricSig.Get() == metric }

	return core.View{
		TestID:    testID,
		Role:      core.RoleButton,
		Selected:  isActive,
		LabelFunc: label,
		StyleFunc: func() core.Style {
			pal := ctl.palette(cx)
			st := core.Style{
				Direction:    core.Column,
				FlexGrow:     1,
				FlexBasis:    core.Pt(0),
				Padding:      core.Symmetric(7, 9),
				CornerRadius: 12,
				Gap:          4,
				Cursor:       core.CursorPointer,
				BorderWidth:  1,
				BorderColor:  core.Transparent,
			}
			if isActive() {
				accent := dotCol()
				st.Background = theme.WithAlpha(accent, 0.10)
				st.BorderColor = theme.WithAlpha(accent, 0.28)
			} else if hov.Get() {
				st.Background = pal.CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress: func(core.PressEvent) {
			ctl.histMetricSig.Set(metric)
			ctl.hoverHistSig.Set(-1)
		},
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
						StyleFunc: func() core.Style {
							pal := ctl.palette(cx)
							col := pal.Ink2
							if isActive() {
								col = pal.Ink1
							}
							return core.Style{FontSize: 11.5, FontWeight: core.FontWeightMedium, Color: col}
						},
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignBaseline, Gap: 4},
				Children: []core.Node{
					core.Text{
						MaxLines:    1,
						ContentFunc: value,
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    20,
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
								FontSize:    10.5,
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

func (ctl *Controller) buildTrayHistSessionRow(cx *core.Scope, sess history.SessionSummary) core.Node {
	hov := core.NewSignal(cx, false)
	title := strings.TrimSpace(sess.Title)
	if title == "" {
		title = ctl.tr().HistoryUntitledSession
	}
	return core.View{
		TestID: "th-sess-" + sess.ConvID,
		Role:   core.RoleButton,
		Label:  title,
		StyleFunc: func() core.Style {
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(4, 6),
				CornerRadius:   8,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            8,
				Cursor:         core.CursorPointer,
			}
			if hov.Get() {
				st.Background = ctl.palette(cx).CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress:      func(core.PressEvent) { ctl.focusAgent(sess.ConvID, "") },
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					AlignItems: core.AlignCenter,
					Gap:        6,
				},
				Children: []core.Node{
					core.View{
						StyleFunc: func() core.Style {
							pal := ctl.palette(cx)
							col := pal.Accent
							if sess.PrimaryPool == metrics.PoolClaudeGPT {
								col = pal.Indigo
							}
							return core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3, Background: col, FlexShrink: core.NoShrink}
						},
					},
					core.Text{
						MaxLines:  1,
						Content:   title,
						StyleFunc: func() core.Style { return core.Style{FontSize: 11.5, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink1} },
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.NoShrink},
				Children: []core.Node{
					core.Text{
						Content: theme.FormatUSD2(sess.CostUSD),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    11.5,
								FontWeight:  core.FontWeightSemibold,
								FontVariant: core.FontTabularNums,
								Color:       ctl.palette(cx).Ink1,
								FlexShrink:  core.NoShrink,
								WhiteSpace:  core.WhiteSpaceNoWrap,
							}
						},
					},
					core.Show{
						When: hov.Get,
						Then: func(cx *core.Scope) core.Node {
							return core.Icon{
								SVG: theme.IconChevronRight,
								StyleFunc: func() core.Style {
									return core.Style{Width: core.Pt(10), Height: core.Pt(10), Color: ctl.palette(cx).Accent, FlexShrink: core.NoShrink}
								},
							}
						},
					},
				},
			},
		},
	}
}

func (ctl *Controller) buildTrayHistoryBars(cx *core.Scope, resOf func() history.QueryResult) core.Node {
	plotW := core.NewSignal(cx, core.Points(0))

	updateHover := func(px float32) {
		buckets := resOf().Buckets
		w := float32(plotW.Get())
		if len(buckets) == 0 || w <= 0 {
			return
		}
		idx := int((px / w) * float32(len(buckets)))
		if idx < 0 {
			idx = 0
		}
		if idx >= len(buckets) {
			idx = len(buckets) - 1
		}
		ctl.state.HoverHistIdx = idx
		ctl.hoverHistSig.Set(idx)
	}

	return core.View{
		TestID: "tray-hist-bars",
		Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 4},
		Children: []core.Node{
			// Legend (switches dynamically with Token vs Cost mode) + micro hover pill.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					Height:         core.Pt(18),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						if ctl.histMetricSig.Get() == "cost" {
							return core.View{
								TestID: "th-legend-cost",
								Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
								Children: []core.Node{
									ctl.trayLegendDot(cx, func() core.Color { return ctl.palette(cx).Accent }, func() string { return "Gemini" }),
									ctl.trayLegendDot(cx, func() core.Color { return ctl.palette(cx).Indigo }, func() string { return "Claude & GPT" }),
								},
							}
						}
						return core.View{
							TestID: "th-legend-tok",
							Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
							Children: []core.Node{
								ctl.trayLegendDot(cx, func() core.Color { return ctl.palette(cx).Accent }, func() string { return ctl.tr().CtxSegCache }),
								ctl.trayLegendDot(cx, func() core.Color { return ctl.palette(cx).Indigo }, func() string { return ctl.tr().CtxSegInput }),
								ctl.trayLegendDot(cx, func() core.Color { return ctl.palette(cx).Green }, func() string { return ctl.tr().CtxSegOutput }),
							},
						}
					}),
					core.Show{
						When: func() bool {
							idx := ctl.hoverHistSig.Get()
							buckets := resOf().Buckets
							return idx >= 0 && idx < len(buckets)
						},
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "th-hover-pill",
								StyleFunc: func() core.Style {
									pal := ctl.palette(cx)
									return core.Style{
										Padding:      core.Symmetric(2, 7),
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
											idx := ctl.hoverHistSig.Get()
											buckets := resOf().Buckets
											if idx < 0 || idx >= len(buckets) {
												return ""
											}
											bk := buckets[idx]
											return fmt.Sprintf("%s · %s · %.0f%% · %s",
												bk.Label, theme.FormatCompactTokens(bk.TotalTokens), bk.CacheHitPct, theme.FormatUSD2(bk.TotalCostUSD))
										},
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:    9.5,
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
			core.Show{
				When: func() bool {
					res := resOf()
					return len(res.Buckets) > 0 && res.RequestCount > 0
				},
				Else: func(cx *core.Scope) core.Node {
					return core.View{
						TestID: "th-bars-empty",
						Style: core.Style{
							Width:          core.Pct(100),
							Height:         core.Pt(56),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									if ctl.histRangeSig.Get() == history.RangeAll {
										return ctl.tr().HistoryEmpty
									}
									return ctl.tr().HistoryEmptyRange
								},
								StyleFunc: func() core.Style { return core.Style{FontSize: 11, Color: ctl.palette(cx).Ink3} },
							},
						},
					}
				},
				Then: func(cx *core.Scope) core.Node {
					return core.Group{
						core.View{
							TestID:       "th-bars-canvas",
							Style:        core.Style{Width: core.Pct(100), Height: core.Pt(56), Cursor: core.CursorCrosshair},
							OnLayout:     func(b core.Bounds) { plotW.Set(b.Size.Width) },
							OnMouseEnter: func(e core.MouseEvent) { updateHover(float32(e.Position.X)) },
							OnMouseMove:  func(e core.MouseEvent) { updateHover(float32(e.Position.X)) },
							OnMouseLeave: func(core.MouseEvent) {
								ctl.state.HoverHistIdx = -1
								ctl.hoverHistSig.Set(-1)
							},
							Children: []core.Node{
								core.Canvas{
									Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), PointerEvents: core.PointerEventsNone},
									Draw: func(d *core.Drawing, size core.Size) {
										res := resOf()
										buckets := res.Buckets
										n := len(buckets)
										w, h := float32(size.Width), float32(size.Height)
										if n == 0 || w <= 4 || h <= 8 {
											return
										}
										pal := ctl.palette(cx)
										tPal := ctl.themePalette(cx)
										mode := ctl.histMetricSig.Get()
										hovered := ctl.hoverHistSig.Get()

										var maxVal float64
										for _, bk := range buckets {
											if mode == "cost" {
												if bk.TotalCostUSD > maxVal {
													maxVal = bk.TotalCostUSD
												}
											} else if float64(bk.TotalTokens) > maxVal {
												maxVal = float64(bk.TotalTokens)
											}
										}
										if maxVal <= 0 {
											maxVal = 1
										}

										const padT = float32(3)
										const padB = float32(2)
										plotH := h - padT - padB
										theme.DrawChartGuides(d, theme.ChartRect{X: 0, Y: padT, W: w, H: plotH}, tPal)

										slotW := w / float32(n)
										barW := min(float32(24), slotW*0.58)
										if barW < 3 {
											barW = max(float32(2), slotW-1.5)
										}

										for i, bk := range buckets {
											alpha := float32(1.0)
											if hovered >= 0 && i != hovered {
												alpha = 0.42
											}
											cxPt := (float32(i) + 0.5) * slotW
											bx := cxPt - barW/2

											val := float64(bk.TotalTokens)
											if mode == "cost" {
												val = bk.TotalCostUSD
											}
											if val <= 0 {
												d.SetFillColor(pal.Track)
												d.BeginPath().RoundRect(bx, padT+plotH-2, barW, 2, 1).Fill()
												continue
											}
											frac := clampFloat32(float32(val/maxVal), 0, 1)
											bh := max(float32(4), plotH*frac)
											by := padT + plotH - bh
											rad := min(float32(4.5), barW/2)

											d.Save()
											d.BeginPath().RoundRect(bx, by, barW, bh, rad).Clip()
											if mode == "cost" {
												tot := bk.GeminiCostUSD + bk.ClaudeGPTCostUSD
												if tot <= 0 {
													d.SetFillColor(theme.WithAlpha(pal.Accent, alpha))
													d.BeginPath().Rect(bx, by, barW, bh).Fill()
												} else {
													hG := bh * float32(bk.GeminiCostUSD/tot)
													hC := bh - hG
													if hG > 0.5 {
														d.SetFillColor(theme.WithAlpha(pal.Accent, alpha))
														d.BeginPath().Rect(bx, by+hC, barW, hG).Fill()
													}
													if hC > 0.5 {
														d.SetFillColor(theme.WithAlpha(pal.Indigo, alpha))
														d.BeginPath().Rect(bx, by, barW, hC).Fill()
													}
												}
											} else {
												tot := float64(bk.CacheReadTokens + bk.InputTokens + bk.OutputTokens)
												if tot <= 0 {
													d.SetFillColor(theme.WithAlpha(pal.Accent, alpha))
													d.BeginPath().Rect(bx, by, barW, bh).Fill()
												} else {
													hCache := bh * float32(float64(bk.CacheReadTokens)/tot)
													hIn := bh * float32(float64(bk.InputTokens)/tot)
													hOut := bh - hCache - hIn
													curY := by
													if hOut > 0.5 {
														d.SetFillColor(theme.WithAlpha(pal.Green, alpha))
														d.BeginPath().Rect(bx, curY, barW, hOut).Fill()
														curY += hOut
													}
													if hIn > 0.5 {
														d.SetFillColor(theme.WithAlpha(pal.Indigo, alpha))
														d.BeginPath().Rect(bx, curY, barW, hIn).Fill()
														curY += hIn
													}
													if hCache > 0.5 {
														d.SetFillColor(theme.WithAlpha(pal.Accent, alpha))
														d.BeginPath().Rect(bx, curY, barW, hCache+0.5).Fill()
													}
												}
											}
											d.Restore()
										}
									},
								},
							},
						},
						core.Dynamic(func(cx *core.Scope) core.Node {
							buckets := resOf().Buckets
							step := 1
							if len(buckets) > 12 {
								step = 5
							} else if len(buckets) > 8 {
								step = 3
							}
							lbls := make([]core.Node, 0, len(buckets))
							for i, bk := range buckets {
								if len(buckets) > 8 && i%step != 0 && i != len(buckets)-1 {
									continue
								}
								idx := i
								lbl := bk.Label
								lastIdx := len(buckets) - 1
								lbls = append(lbls, core.Text{
									Content: lbl,
									StyleFunc: func() core.Style {
										pal := ctl.palette(cx)
										hov := ctl.hoverHistSig.Get()
										col := pal.Ink3
										w := core.FontWeightNormal
										if idx == hov || (hov < 0 && idx == lastIdx) {
											col = pal.Ink1
											w = core.FontWeightSemibold
										}
										return core.Style{
											FontSize:    9,
											FontWeight:  w,
											FontVariant: core.FontTabularNums,
											Color:       col,
											WhiteSpace:  core.WhiteSpaceNoWrap,
										}
									},
								})
							}
							return core.View{
								TestID: "th-x-labels",
								Style: core.Style{
									Direction:      core.Row,
									Width:          core.Pct(100),
									JustifyContent: core.JustifySpaceBetween,
									Padding:        core.Symmetric(0, 2),
								},
								Children: lbls,
							}
						}),
					}
				},
			},
		},
	}
}

func (ctl *Controller) trayLegendDot(cx *core.Scope, col func() core.Color, label func() string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 3.5},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(5.5), Height: core.Pt(5.5), CornerRadius: 2.75, Background: col(), FlexShrink: core.NoShrink}
				},
			},
			core.Text{
				ContentFunc: label,
				StyleFunc:   func() core.Style { return core.Style{FontSize: 9.5, Color: ctl.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap} },
			},
		},
	}
}
