package desktop

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/metrics"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func (a *App) queryHistory(cx *core.Scope) history.QueryResult {
	rng := a.histRangeSig.Get()
	_ = a.histRevSig.Get()
	_ = a.snapRevSig.Get()
	if a.historySvc == nil {
		return history.QueryResult{Range: rng}
	}
	now := a.now(cx)
	if a.histHasCache && a.histCachedRng == rng && now.Sub(a.histCachedAt) < 2*time.Second {
		return a.histCached
	}
	res := a.historySvc.Query(rng, now)
	a.histCached = res
	a.histCachedRng = rng
	a.histCachedAt = now
	a.histHasCache = true
	return res
}

func (a *App) buildHistoryView(cx *core.Scope) core.Node {
	backHov := core.NewSignal(cx, false)

	return core.View{
		TestID: "history-canvas",
		StyleFunc: func() core.Style {
			return core.Style{
				Direction:  core.Column,
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				Height:     core.Pct(100),
				Padding:    core.Edges{Top: 14, Right: 20, Bottom: 12, Left: 20},
				Gap:        10,
				Background: a.palette(cx).ShellBg,
			}
		},
		Children: []core.Node{
			// 1. Header: Title on left; Range pill + Back button on right.
			core.View{
				TestID:  "hist-header",
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				Style: core.Style{
					Direction:      core.Row,
					Padding:        core.Edges{Top: 2, Right: 4, Bottom: 0, Left: 4},
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            10,
					FlexShrink:     core.NoShrink,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return a.tr().HistoryTitle },
						StyleFunc: func() core.Style {
							lm := a.layoutMetrics(cx)
							return core.Style{
								FontSize:      lm.headerTitleSize,
								FontWeight:    core.FontWeightSemibold,
								LetterSpacing: -0.3,
								Color:         a.palette(cx).Ink1,
								WhiteSpace:    core.WhiteSpaceNoWrap,
							}
						},
					},
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Direction:  core.Row,
								Padding:    core.Edges{Top: a.layoutMetrics(cx).headerRightPadT},
								Gap:        7,
								AlignItems: core.AlignCenter,
								FlexShrink: core.NoShrink,
							}
						},
						Children: []core.Node{
							theme.SegmentedPill{
								TestID:     "hist-range-seg",
								ItemIDPref: "hist-range",
								Palette:    func() theme.Palette { return a.palette(cx) },
								Count:      4,
								Height:     28,
								FontSize:   11,
								PaddingX:   9,
								GlassTrack: true,
								Labels: func() []string {
									tr := a.tr()
									return []string{tr.HistoryRangeToday, tr.HistoryRange7D, tr.HistoryRange30D, tr.HistoryRangeAll}
								},
								Selected: func() int {
									switch a.histRangeSig.Get() {
									case history.RangeToday:
										return 0
									case history.Range30D:
										return 2
									case history.RangeAll:
										return 3
									default:
										return 1
									}
								},
								OnSelect: func(idx int) {
									ranges := []history.Range{history.RangeToday, history.Range7D, history.Range30D, history.RangeAll}
									a.histRangeSig.Set(ranges[idx])
									a.histHoverIdxSig.Set(-1)
									a.histHasCache = false
									a.histRevSig.Update(func(n uint64) uint64 { return n + 1 })
								},
							},
							theme.GlassIconButton{
								TestID:    "hist-copy-report-btn",
								Palette:   func() theme.Palette { return a.palette(cx) },
								SVG:       theme.IconCopy,
								Size:      28,
								IconSize:  13,
								Radius:    14,
								GlassBg:   true,
								LabelFunc: func() string { return a.tr().CopyReportTip },
								OnPress:   func() { a.copyHistoryReport(cx) },
							},
							core.View{
								TestID:    "hist-back-btn",
								Role:      core.RoleButton,
								LabelFunc: func() string { return a.tr().BackToLive },
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									bg := pal.CardBg
									if backHov.Get() {
										bg = pal.CardHover
									}
									return core.Style{
										Padding:      core.Symmetric(5, 11),
										CornerRadius: 999,
										Background:   bg,
										BorderWidth:  1,
										BorderColor:  pal.RimEdge,
										Cursor:       core.CursorPointer,
										Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}},
									}
								},
								OnMouseEnter: func(core.MouseEvent) { backHov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { backHov.Set(false) },
								OnPress:      func(core.PressEvent) { a.SetActiveView(ViewLive) },
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().BackToLive },
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   11,
												FontWeight: core.FontWeightMedium,
												Color:      a.palette(cx).Ink1,
												WhiteSpace: core.WhiteSpaceNoWrap,
											}
										},
									},
								},
							},
						},
					},
				},
			},
			// 2. 4 Clickable KPI Glass Tiles.
			a.buildHistoryKPIGrid(cx),
			// 3. Middle Card: Stacked Vertical Bar Chart.
			a.buildHistoryChartCard(cx),
			// 4. Bottom 2-Column Split: Usage by Model + Top 3 Sessions.
			core.View{
				TestID: "hist-bottom-grid",
				Style: core.Style{
					Display:             core.DisplayGrid,
					GridTemplateColumns: "1fr 1.15fr",
					Gap:                 11,
					FlexShrink:          core.NoShrink,
				},
				Children: []core.Node{
					a.buildHistoryModelCard(cx),
					a.buildHistoryTopSessionsCard(cx),
				},
			},
		},
	}
}

func (a *App) buildHistoryKPIGrid(cx *core.Scope) core.Node {
	type hKPI struct {
		key         string
		metric      string
		icon        *core.SVG
		title       func() string
		mainVal     func() string
		subText     func() string
		interactive bool
	}

	kpis := []hKPI{
		{
			key:         "hkpi-tok",
			metric:      "tokens",
			icon:        theme.IconContext,
			title:       func() string { return a.tr().HistoryKPITokens },
			mainVal:     func() string { return theme.FormatCompactTokens(a.queryHistory(cx).TotalTokens) },
			subText:     func() string { return fmt.Sprintf(a.tr().HistorySubOutFmt, theme.FormatCompactTokens(a.queryHistory(cx).OutputTokens)) },
			interactive: true,
		},
		{
			key:     "hkpi-cost",
			metric:  "cost",
			icon:    theme.IconCost,
			title:   func() string { return a.tr().HistoryKPICost },
			mainVal: func() string { return theme.FormatUSD2(a.queryHistory(cx).TotalCostUSD) },
			subText: func() string {
				res := a.queryHistory(cx)
				tr := a.tr()
				if a.histRangeSig.Get() == history.RangeToday {
					return fmt.Sprintf(tr.HistorySubHourlyAvgFmt, theme.FormatUSD2(res.AvgCostUSD)+"/h")
				}
				return fmt.Sprintf(tr.HistorySubDailyAvgFmt, theme.FormatUSD2(res.AvgCostUSD))
			},
			interactive: true,
		},
		{
			key:         "hkpi-cache",
			metric:      "cache",
			icon:        theme.IconCache,
			title:       func() string { return a.tr().HistoryKPICacheSaved },
			mainVal:     func() string { return theme.FormatUSD2(a.queryHistory(cx).CacheSavedUSD) },
			subText:     func() string { return fmt.Sprintf(a.tr().HistorySubHitFmt, theme.FormatPct(a.queryHistory(cx).CacheHitRate)) },
			interactive: true,
		},
		{
			key:         "hkpi-sess",
			metric:      "",
			icon:        theme.IconTree,
			title:       func() string { return a.tr().HistoryKPISessions },
			mainVal:     func() string { return theme.FormatIntCommas(a.queryHistory(cx).SessionCount) },
			subText:     func() string { return fmt.Sprintf(a.tr().HistorySubCallsFmt, theme.FormatIntCommas(a.queryHistory(cx).RequestCount)) },
			interactive: false,
		},
	}

	tiles := make([]core.Node, 0, len(kpis)*2-1)
	for i, sp0 := range kpis {
		sp := sp0
		hov := core.NewSignal(cx, false)
		isSel := func() bool { return sp.interactive && a.histMetricSig.Get() == sp.metric }
		accentOf := func(pal theme.Palette) core.Color {
			switch sp.metric {
			case "cost":
				return pal.Indigo
			case "cache":
				return pal.Green
			default:
				return pal.Accent
			}
		}
		var onPress func(core.PressEvent)
		if sp.interactive {
			m := sp.metric
			onPress = func(core.PressEvent) { a.histMetricSig.Set(m) }
		}
		if i > 0 {
			tiles = append(tiles, core.View{
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(1), Height: core.Pct(100), Background: a.palette(cx).Divider, FlexShrink: core.NoShrink}
				},
			})
		}
		tile := core.View{
			TestID:    sp.key,
			LabelFunc: sp.title,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{
					Direction:  core.Column,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					Padding:    core.Edges{Top: 12, Right: 16, Bottom: 12, Left: 16},
					Gap:        5,
					Position:   core.Relative,
				}
				if sp.interactive {
					st.Cursor = core.CursorPointer
				}
				if isSel() {
					st.Background = theme.WithAlpha(accentOf(pal), 0.05)
				} else if hov.Get() && sp.interactive {
					st.Background = pal.CardHover
				}
				return st
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Direction:      core.Row,
						Width:          core.Pct(100),
						JustifyContent: core.JustifySpaceBetween,
						AlignItems:     core.AlignCenter,
					},
					Children: []core.Node{
						core.Text{
							MaxLines:    1,
							ContentFunc: sp.title,
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 10.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink3}
							},
						},
						core.Icon{
							SVG: sp.icon,
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								col := pal.Ink3
								if isSel() || sp.metric == "cache" {
									col = accentOf(pal)
								}
								return core.Style{Width: core.Pt(13), Height: core.Pt(13), Color: col, FlexShrink: core.NoShrink}
							},
						},
					},
				},
				core.Text{
					MaxLines:    1,
					ContentFunc: sp.mainVal,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink1
						if sp.metric == "cache" {
							col = pal.Green
						} else if isSel() && sp.metric == "tokens" {
							col = pal.Accent
						}
						return core.Style{
							FontSize:      23,
							FontWeight:    core.FontWeightBold,
							LetterSpacing: -0.6,
							FontVariant:   core.FontTabularNums,
							Color:         col,
						}
					},
				},
				core.Text{
					MaxLines:    1,
					ContentFunc: sp.subText,
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:    10.5,
							FontVariant: core.FontTabularNums,
							Color:       a.palette(cx).Ink2,
						}
					},
				},
				core.Show{
					When: isSel,
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							StyleFunc: func() core.Style {
								return core.Style{
									Position:      core.Absolute,
									Left:          core.Pt(0),
									Right:         core.Pt(0),
									Bottom:        core.Pt(0),
									Height:        core.Pt(2),
									Background:    accentOf(a.palette(cx)),
									PointerEvents: core.PointerEventsNone,
								}
							},
						}
					},
				},
			},
		}
		if onPress != nil {
			tile.Role = core.RoleButton
			tile.Selected = isSel
			tile.OnPress = onPress
		}
		tiles = append(tiles, tile)
	}

	return core.View{
		TestID: "hist-kpi-grid",
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			return core.Style{
				Direction:    core.Row,
				Width:        core.Pct(100),
				AlignItems:   core.AlignStretch,
				CornerRadius: 8,
				Overflow:     core.Hidden,
				Background:   pal.CardBg,
				BorderWidth:  1,
				BorderColor:  pal.Divider,
				FlexShrink:   core.NoShrink,
			}
		},
		Children: tiles,
	}
}

func (a *App) buildHistoryChartCard(cx *core.Scope) core.Node {
	plotW := core.NewSignal(cx, core.Points(0))

	activeBucketIdx := func(buckets []history.BucketSummary) int {
		hov := a.histHoverIdxSig.Get()
		if hov >= 0 && hov < len(buckets) {
			return hov
		}
		if len(buckets) == 0 {
			return -1
		}
		idx := len(buckets) - 1
		for i := len(buckets) - 1; i >= 0; i-- {
			if buckets[i].TotalTokens > 0 || buckets[i].TotalCostUSD > 0 {
				return i
			}
		}
		return idx
	}

	return theme.GlassCard{
		Palette: func() theme.Palette { return a.palette(cx) },
		Options: theme.CardOptions{
			TestID: "hist-chart-card",
			Radius: 8,
			StyleFunc: func() core.Style {
				return core.Style{
					Padding:    core.Edges{Top: 12, Right: 16, Bottom: 11, Left: 16},
					Gap:        8,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(154),
				}
			},
		},
		Children: []core.Node{
			// Chart header: title + inline legend + metric segmented pill.
			core.View{
				TestID: "hist-chart-hdr",
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            8,
					FlexShrink:     core.NoShrink,
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        10,
							AlignItems: core.AlignCenter,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
						},
						Children: []core.Node{
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									tr := a.tr()
									switch a.histMetricSig.Get() {
									case "cost":
										return tr.HistoryChartCost
									case "cache":
										return tr.HistoryChartCache
									default:
										return tr.HistoryChartTokens
									}
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   12,
										FontWeight: core.FontWeightSemibold,
										Color:      a.palette(cx).Ink1,
									}
								},
							},
							core.Dynamic(func(cx *core.Scope) core.Node {
								mode := a.histMetricSig.Get()
								var dots []core.Node
								switch mode {
								case "cost":
									dots = []core.Node{
										a.legendDotItem(cx, func() core.Color { return a.palette(cx).Accent }, func() string { return "Gemini" }),
										a.legendDotItem(cx, func() core.Color { return a.palette(cx).Indigo }, func() string { return "Claude & GPT" }),
									}
								case "cache":
									dots = []core.Node{
										a.legendDotItem(cx, func() core.Color { return a.palette(cx).Green }, func() string { return a.tr().HistoryLegendHitPct }),
									}
								default:
									dots = []core.Node{
										a.legendDotItem(cx, func() core.Color { return a.palette(cx).Accent }, func() string { return a.tr().CtxSegCache }),
										a.legendDotItem(cx, func() core.Color { return a.palette(cx).Indigo }, func() string { return a.tr().CtxSegInput }),
										a.legendDotItem(cx, func() core.Color { return a.palette(cx).Green }, func() string { return a.tr().CtxSegOutput }),
									}
								}
								return core.View{
									Style:    core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter, FlexShrink: core.NoShrink},
									Children: dots,
								}
							}),
						},
					},
					theme.SegmentedPill{
						TestID:     "hist-metric-seg",
						ItemIDPref: "hist-metric",
						Palette:    func() theme.Palette { return a.palette(cx) },
						Count:      3,
						Height:     26,
						FontSize:   10.5,
						PaddingX:   9,
						Labels: func() []string {
							tr := a.tr()
							return []string{tr.HistoryMetricToken, tr.HistoryMetricCost, tr.HistoryMetricCache}
						},
						Selected: func() int {
							switch a.histMetricSig.Get() {
							case "cost":
								return 1
							case "cache":
								return 2
							default:
								return 0
							}
						},
						OnSelect: func(idx int) {
							order := []string{"tokens", "cost", "cache"}
							a.histMetricSig.Set(order[idx])
						},
					},
				},
			},
			// Empty state or Stacked Bar Chart + X labels + Inspector.
			core.Show{
				When: func() bool {
					res := a.queryHistory(cx)
					return len(res.Buckets) > 0 && res.RequestCount > 0
				},
				Else: func(cx *core.Scope) core.Node {
					return core.View{
						TestID: "hist-bars-empty",
						Style: core.Style{
							Width:          core.Pct(100),
							FlexGrow:       1,
							MinHeight:      core.Pt(76),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									if a.histRangeSig.Get() == history.RangeAll {
										return a.tr().HistoryEmpty
									}
									return a.tr().HistoryEmptyRange
								},
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 12, Color: a.palette(cx).Ink3}
								},
							},
						},
					}
				},
				Then: func(cx *core.Scope) core.Node {
					updateHover := func(px float32) {
						buckets := a.queryHistory(cx).Buckets
						const padR = float32(36)
						w := float32(plotW.Get()) - padR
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
						a.histHoverIdxSig.Set(idx)
					}

					return core.Group{
						// Interactive Stacked Bar Canvas.
						core.View{
							TestID: "hist-bars-canvas",
							Style: core.Style{
								Width:      core.Pct(100),
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinHeight:  core.Pt(78),
								Cursor:     core.CursorCrosshair,
							},
							OnLayout:     func(b core.Bounds) { plotW.Set(b.Size.Width) },
							OnMouseEnter: func(e core.MouseEvent) { updateHover(float32(e.Position.X)) },
							OnMouseMove:  func(e core.MouseEvent) { updateHover(float32(e.Position.X)) },
							OnMouseLeave: func(core.MouseEvent) { a.histHoverIdxSig.Set(-1) },
							Children: []core.Node{
								core.Canvas{
									Style: core.Style{
										Width:         core.Pct(100),
										Height:        core.Pct(100),
										PointerEvents: core.PointerEventsNone,
									},
									Draw: func(d *core.Drawing, size core.Size) {
										res := a.queryHistory(cx)
										buckets := res.Buckets
										n := len(buckets)
										w, h := float32(size.Width), float32(size.Height)
										if n == 0 || w <= 8 || h <= 16 {
											return
										}
										pal := a.palette(cx)
										mode := a.histMetricSig.Get()
										hovered := a.histHoverIdxSig.Get()
										maxBarW := float32(34 + 20*a.layoutMetrics(cx).scale)

										var maxVal float64
										for _, bk := range buckets {
											switch mode {
											case "cost":
												if bk.TotalCostUSD > maxVal {
													maxVal = bk.TotalCostUSD
												}
											case "cache":
												maxVal = 100
											default:
												if float64(bk.TotalTokens) > maxVal {
													maxVal = float64(bk.TotalTokens)
												}
											}
										}
										if maxVal <= 0 {
											maxVal = 1
										}

										const padT = float32(22)
										const padB = float32(4)
										const padR = float32(36)
										plotWpx := w - padR
										plotH := h - padT - padB
										if plotWpx < 16 || plotH < 8 {
											return
										}

										// Subtle reference guides (top faint, 50% dashed mid, solid baseline).
										theme.DrawChartGuides(d, theme.ChartRect{X: 0, Y: padT, W: plotWpx, H: plotH}, pal)

										slotW := plotWpx / float32(n)
										barW := min(maxBarW, slotW*0.56)
										if barW < 4 {
											barW = max(float32(2), slotW-2)
										}

										for i, bk := range buckets {
											alpha := float32(1.0)
											if hovered >= 0 && i != hovered {
												alpha = 0.42
											}
											var val float64
											switch mode {
											case "cost":
												val = bk.TotalCostUSD
											case "cache":
												if bk.TotalTokens > 0 {
													val = bk.CacheHitPct
												}
											default:
												val = float64(bk.TotalTokens)
											}

											cxPt := (float32(i) + 0.5) * slotW
											bx := cxPt - barW/2
											if val <= 0 {
												d.SetFillColor(pal.Track)
												d.BeginPath().RoundRect(bx, padT+plotH-2, barW, 2, 1).Fill()
												continue
											}

											frac := float32(val / maxVal)
											if frac > 1 {
												frac = 1
											}
											bh := max(float32(5), plotH*frac)
											by := padT + plotH - bh
											rad := min(float32(6), barW/2)

											d.Save()
											d.BeginPath().RoundRect(bx, by, barW, bh, rad).Clip()
											switch mode {
											case "cost":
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
											case "cache":
												d.SetFillColor(theme.WithAlpha(pal.Green, alpha))
												d.BeginPath().Rect(bx, by, barW, bh).Fill()
											default:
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
								// Quiet right-aligned Y-axis scale ticks (max / mid).
								core.View{
									TestID: "hist-y-ticks",
									Style: core.Style{
										Position:       core.Absolute,
										Top:            core.Pt(10),
										Right:          core.Pt(2),
										Bottom:         core.Pt(4),
										Direction:      core.Column,
										JustifyContent: core.JustifySpaceBetween,
										AlignItems:     core.AlignEnd,
										PointerEvents:  core.PointerEventsNone,
									},
									Children: func() []core.Node {
										histTick := func(half bool) string {
											buckets := a.queryHistory(cx).Buckets
											mode := a.histMetricSig.Get()
											var maxVal float64
											for _, bk := range buckets {
												switch mode {
												case "cost":
													if bk.TotalCostUSD > maxVal {
														maxVal = bk.TotalCostUSD
													}
												case "cache":
													maxVal = 100
												default:
													if float64(bk.TotalTokens) > maxVal {
														maxVal = float64(bk.TotalTokens)
													}
												}
											}
											if maxVal <= 0 {
												return ""
											}
											v := maxVal
											if half {
												v = maxVal * 0.5
											}
											switch mode {
											case "cost":
												return theme.FormatUSD2(v)
											case "cache":
												return fmt.Sprintf("%.0f%%", v)
											default:
												return theme.FormatCompactTokens(int64(v))
											}
										}
										tickStyle := func() core.Style {
											return core.Style{
												FontSize:    9,
												FontVariant: core.FontTabularNums,
												Color:       theme.WithAlpha(a.palette(cx).Ink3, 0.78),
												WhiteSpace:  core.WhiteSpaceNoWrap,
											}
										}
										return []core.Node{
											core.Text{TestID: "hist-y-max", ContentFunc: func() string { return histTick(false) }, StyleFunc: tickStyle},
											core.Text{TestID: "hist-y-mid", ContentFunc: func() string { return histTick(true) }, StyleFunc: tickStyle},
											core.View{Style: core.Style{Height: core.Pt(6)}},
										}
									}(),
								},
								// Floating glass hover readout pill above the hovered bar.
								core.Show{
									When: func() bool {
										hov := a.histHoverIdxSig.Get()
										buckets := a.queryHistory(cx).Buckets
										return hov >= 0 && hov < len(buckets)
									},
									Then: func(cx *core.Scope) core.Node {
										return theme.FloatingPill{
											TestID:  "hist-hover-pill",
											Palette: func() theme.Palette { return a.palette(cx) },
											ContentFunc: func() string {
												buckets := a.queryHistory(cx).Buckets
												hov := a.histHoverIdxSig.Get()
												if hov < 0 || hov >= len(buckets) {
													return ""
												}
												bk := buckets[hov]
												return fmt.Sprintf("%s · %s · %.0f%% · %s",
													bk.Label,
													theme.FormatCompactTokens(bk.TotalTokens),
													bk.CacheHitPct,
													theme.FormatUSD2(bk.TotalCostUSD),
												)
											},
											StyleFunc: func() core.Style {
												buckets := a.queryHistory(cx).Buckets
												hov := a.histHoverIdxSig.Get()
												w := plotW.Get()
												left := core.Points(8)
												if len(buckets) > 0 && hov >= 0 && hov < len(buckets) && w > 40 {
													slotW := (w - 36) / core.Points(len(buckets))
													cxPt := (core.Points(hov) + 0.5) * slotW
													const estW = core.Points(184)
													left = cxPt - estW/2
													if left < 4 {
														left = 4
													}
													if left > w-estW-40 {
														left = w - estW - 40
													}
												}
												return core.Style{
													Position: core.Absolute,
													Top:      core.Pt(0),
													Left:     core.Pt(left),
												}
											},
										}
									},
								},
							},
						},
						// Thinned X-axis labels row matching buckets.
						core.Dynamic(func(cx *core.Scope) core.Node {
							buckets := a.queryHistory(cx).Buckets
							step := 1
							if len(buckets) > 12 {
								step = 4
							} else if len(buckets) > 8 {
								step = 2
							}
							labels := make([]core.Node, 0, len(buckets))
							for i, bk := range buckets {
								if len(buckets) > 8 && i%step != 0 && i != len(buckets)-1 {
									continue
								}
								idx := i
								lbl := bk.Label
								labels = append(labels, core.Text{
									Content: lbl,
									StyleFunc: func() core.Style {
										pal := a.palette(cx)
										col := pal.Ink3
										w := core.FontWeightNormal
										if idx == activeBucketIdx(a.queryHistory(cx).Buckets) {
											col = pal.Ink1
											w = core.FontWeightSemibold
										}
										return core.Style{
											FontSize:    9.5,
											FontWeight:  w,
											FontVariant: core.FontTabularNums,
											Color:       col,
											WhiteSpace:  core.WhiteSpaceNoWrap,
										}
									},
								})
							}
							return core.View{
								TestID: "hist-x-labels",
								Style: core.Style{
									Direction:      core.Row,
									Width:          core.Pct(100),
									JustifyContent: core.JustifySpaceBetween,
									Padding:        core.Edges{Left: 4, Right: 40},
									FlexShrink:     core.NoShrink,
								},
								Children: labels,
							}
						}),
						// Bottom Inspector Readout Bar.
						core.View{
							TestID: "hist-inspector",
							StyleFunc: func() core.Style {
								return core.Style{
									Direction:      core.Row,
									Width:          core.Pct(100),
									Padding:        core.Edges{Top: 7},
									Borders:        core.Edges{Top: 1},
									BorderColors:   core.EdgeColors{Top: a.palette(cx).Divider},
									JustifyContent: core.JustifySpaceBetween,
									AlignItems:     core.AlignCenter,
									Gap:            10,
									FlexShrink:     core.NoShrink,
								}
							},
							Children: []core.Node{
								core.View{
									Style: core.Style{
										Direction:  core.Row,
										Gap:        8,
										AlignItems: core.AlignBaseline,
										FlexShrink: core.Shrink(1),
										MinWidth:   core.Pt(0),
									},
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string {
												buckets := a.queryHistory(cx).Buckets
												idx := activeBucketIdx(buckets)
												if idx < 0 || idx >= len(buckets) {
													return ""
												}
												return buckets[idx].Label
											},
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:    11.5,
													FontWeight:  core.FontWeightSemibold,
													FontVariant: core.FontTabularNums,
													Color:       a.palette(cx).Ink1,
													WhiteSpace:  core.WhiteSpaceNoWrap,
												}
											},
										},
										core.Text{
											MaxLines: 1,
											ContentFunc: func() string {
												buckets := a.queryHistory(cx).Buckets
												idx := activeBucketIdx(buckets)
												if idx < 0 || idx >= len(buckets) {
													return ""
												}
												cur := buckets[idx]
												return fmt.Sprintf(a.tr().HistoryInspTokensFmt,
													theme.FormatCompactTokens(cur.CacheReadTokens),
													theme.FormatCompactTokens(cur.InputTokens),
													theme.FormatCompactTokens(cur.OutputTokens),
												)
											},
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:    11,
													FontVariant: core.FontTabularNums,
													Color:       a.palette(cx).Ink3,
												}
											},
										},
									},
								},
								core.View{
									Style: core.Style{
										Direction:  core.Row,
										Gap:        12,
										AlignItems: core.AlignBaseline,
										FlexShrink: core.NoShrink,
									},
									Children: []core.Node{
										a.inspMetricPair(cx,
											func() string { return a.tr().InspHit },
											func() string {
												buckets := a.queryHistory(cx).Buckets
												idx := activeBucketIdx(buckets)
												if idx < 0 || idx >= len(buckets) {
													return "0.0%"
												}
												return theme.FormatPct(buckets[idx].CacheHitPct)
											},
										),
										a.inspMetricPair(cx,
											func() string { return a.tr().HistoryMetricCost },
											func() string {
												buckets := a.queryHistory(cx).Buckets
												idx := activeBucketIdx(buckets)
												if idx < 0 || idx >= len(buckets) {
													return "$0.00"
												}
												return theme.FormatUSD2(buckets[idx].TotalCostUSD)
											},
										),
									},
								},
							},
						},
					}
				},
			},
		},
	}
}

func (a *App) buildHistoryModelCard(cx *core.Scope) core.Node {
	sortPill := func(id, mode string, label func() string) core.Node {
		hov := core.NewSignal(cx, false)
		active := func() bool { return a.histModelSortSig.Get() == mode }
		return core.View{
			TestID:    id,
			Role:      core.RoleButton,
			Selected:  active,
			LabelFunc: label,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{
					Padding:      core.Symmetric(2, 6),
					CornerRadius: 6,
					Cursor:       core.CursorPointer,
				}
				if active() {
					st.Background = pal.AccentSoft
				} else if hov.Get() {
					st.Background = pal.SegBg
				}
				return st
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { a.histModelSortSig.Set(mode) },
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink3
						if active() {
							col = pal.Accent
						} else if hov.Get() {
							col = pal.Ink1
						}
						return core.Style{FontSize: 9.5, FontWeight: core.FontWeightMedium, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
					},
				},
			},
		}
	}

	return theme.GlassCard{
		Palette: func() theme.Palette { return a.palette(cx) },
		Options: theme.CardOptions{
			TestID:  "hist-model-card",
			Radius:  8,
			Padding: core.Symmetric(12, 14),
			Gap:     7,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            6,
				},
				Children: []core.Node{
					core.Text{
						MaxLines:    1,
						ContentFunc: func() string { return a.tr().HistoryByModel },
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink1}
						},
					},
					core.View{
						Style: core.Style{Direction: core.Row, Gap: 2, AlignItems: core.AlignCenter, FlexShrink: core.NoShrink},
						Children: []core.Node{
							sortPill("hist-model-sort-cost", "cost", func() string { return a.tr().ModelSortCost }),
							sortPill("hist-model-sort-tok", "tokens", func() string { return a.tr().ModelSortTokens }),
						},
					},
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				res := a.queryHistory(cx)
				if len(res.ByModel) == 0 {
					return core.Text{
						ContentFunc: func() string { return a.tr().HistoryEmptyRange },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3} },
					}
				}
				models := make([]history.ModelUsage, len(res.ByModel))
				copy(models, res.ByModel)
				byTok := a.histModelSortSig.Get() == "tokens"
				var totalTok int64
				for _, m := range models {
					totalTok += m.Tokens
				}
				if byTok {
					sort.SliceStable(models, func(i, j int) bool { return models[i].Tokens > models[j].Tokens })
				}
				limit := min(3, len(models))
				rows := make([]core.Node, 0, limit)
				for i := 0; i < limit; i++ {
					m := models[i]
					idx := i
					share := m.Share
					if byTok && totalTok > 0 {
						share = float64(m.Tokens) / float64(totalTok) * 100.0
					}
					rows = append(rows, core.View{
						TestID: fmt.Sprintf("hm-%d", idx),
						Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 3},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									Width:          core.Pct(100),
									JustifyContent: core.JustifySpaceBetween,
									AlignItems:     core.AlignCenter,
									Gap:            6,
								},
								Children: []core.Node{
									core.Text{
										MaxLines: 1,
										ContentFunc: func() string {
											if m.Name != "" {
												return m.Name
											}
											return a.tr().HistoryOtherModel
										},
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink1}
										},
									},
									core.Text{
										Content: fmt.Sprintf("%.0f%% · %s · %s", share, theme.FormatCompactTokens(m.Tokens), theme.FormatUSD2(m.CostUSD)),
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:    11,
												FontWeight:  core.FontWeightMedium,
												FontVariant: core.FontTabularNums,
												Color:       a.palette(cx).Ink2,
												WhiteSpace:  core.WhiteSpaceNoWrap,
											}
										},
									},
								},
							},
							theme.LiquidProgressBar{
								TestID:  fmt.Sprintf("hm-bar-%d", idx),
								Palette: func() theme.Palette { return a.palette(cx) },
								Ratio:   func() float32 { return float32(share / 100.0) },
								Color: func() core.Color {
									pal := a.palette(cx)
									if m.Pool == metrics.PoolClaudeGPT {
										return pal.Indigo
									}
									if strings.Contains(strings.ToLower(m.Name), "flash") {
										return pal.Teal
									}
									return pal.Accent
								},
								Height:  5,
								Opacity: 1.0,
							},
						},
					})
				}
				return core.Group(rows)
			}),
		},
	}
}

func (a *App) buildHistoryTopSessionsCard(cx *core.Scope) core.Node {
	return theme.GlassCard{
		Palette: func() theme.Palette { return a.palette(cx) },
		Options: theme.CardOptions{
			TestID:  "hist-sessions-card",
			Radius:  8,
			Padding: core.Symmetric(12, 14),
			Gap:     6,
		},
		Children: []core.Node{
			core.Text{
				MaxLines:    1,
				ContentFunc: func() string { return a.tr().HistoryTopSessions },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink1}
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				res := a.queryHistory(cx)
				if len(res.TopSessions) == 0 {
					return core.Text{
						ContentFunc: func() string { return a.tr().HistoryEmptyRange },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3} },
					}
				}
				limit := min(3, len(res.TopSessions))
				rows := make([]core.Node, 0, limit)
				for i := 0; i < limit; i++ {
					sess := res.TopSessions[i]
					rows = append(rows, a.buildTopSessionRow(cx, sess))
				}
				return core.Group(rows)
			}),
		},
	}
}

func (a *App) buildTopSessionRow(cx *core.Scope, sess history.SessionSummary) core.Node {
	hovered := core.NewSignal(cx, false)
	titleFn := func() string {
		if strings.TrimSpace(sess.Title) != "" {
			return sess.Title
		}
		return a.tr().HistoryUntitledSession
	}
	return core.View{
		TestID:    "hsess-" + sess.ConvID,
		Role:      core.RoleButton,
		LabelFunc: titleFn,
		StyleFunc: func() core.Style {
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(4, 6),
				CornerRadius:   8,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            7,
				Cursor:         core.CursorPointer,
			}
			if hovered.Get() {
				st.Background = a.palette(cx).SegBg
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
		OnPress:      func(core.PressEvent) { a.FocusConversation(sess.ConvID, true) },
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					Gap:        6,
					AlignItems: core.AlignCenter,
				},
				Children: []core.Node{
					core.View{
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := pal.Accent
							if sess.PrimaryPool == metrics.PoolClaudeGPT {
								col = pal.Indigo
							}
							return core.Style{
								Width:        core.Pt(6),
								Height:       core.Pt(6),
								CornerRadius: 3,
								Background:   col,
								FlexShrink:   core.NoShrink,
							}
						},
					},
					core.Text{
						MaxLines:    1,
						ContentFunc: titleFn,
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 11.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink1}
						},
					},
				},
			},
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					Gap:        7,
					AlignItems: core.AlignBaseline,
					FlexShrink: core.NoShrink,
				},
				Children: []core.Node{
					core.Text{
						Content: theme.FormatCompactTokens(sess.TotalTokens),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    10.5,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink3,
								WhiteSpace:  core.WhiteSpaceNoWrap,
							}
						},
					},
					core.Text{
						Content: theme.FormatUSD2(sess.CostUSD),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    11.5,
								FontWeight:  core.FontWeightSemibold,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink1,
								WhiteSpace:  core.WhiteSpaceNoWrap,
							}
						},
					},
					core.Show{
						When: hovered.Get,
						Then: func(cx *core.Scope) core.Node {
							return core.Icon{
								SVG: theme.IconChevronRight,
								StyleFunc: func() core.Style {
									return core.Style{
										Width:      core.Pt(10),
										Height:     core.Pt(10),
										Color:      a.palette(cx).Accent,
										FlexShrink: core.NoShrink,
									}
								},
							}
						},
					},
				},
			},
		},
	}
}

func (a *App) legendDotItem(cx *core.Scope, col func() core.Color, label func() string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, Gap: 4, AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{
						Width:        core.Pt(6),
						Height:       core.Pt(6),
						CornerRadius: 3,
						Background:   col(),
						FlexShrink:   core.NoShrink,
					}
				},
			},
			core.Text{
				ContentFunc: label,
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 10, Color: a.palette(cx).Ink2, WhiteSpace: core.WhiteSpaceNoWrap}
				},
			},
		},
	}
}
