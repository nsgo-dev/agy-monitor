package desktop

import (
	"fmt"
	"math"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func (a *App) buildCostView(cx *core.Scope) core.Node {
	summaryTile := func(labelFn, valFn, subFn func() string, accentFn func(theme.Palette) core.Color) core.Node {
		return core.View{
			Style: core.Style{
				Direction:  core.Column,
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				Padding:    core.Edges{Top: 12, Right: 16, Bottom: 12, Left: 16},
				Gap:        4,
			},
			Children: []core.Node{
				core.Text{
					MaxLines:    1,
					ContentFunc: labelFn,
					StyleFunc: func() core.Style {
						return core.Style{FontSize: 10.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink3}
					},
				},
				core.Text{
					MaxLines:    1,
					ContentFunc: valFn,
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:      22,
							FontWeight:    core.FontWeightBold,
							FontVariant:   core.FontTabularNums,
							LetterSpacing: -0.6,
							Color:         accentFn(a.palette(cx)),
						}
					},
				},
				core.Text{
					MaxLines:    1,
					ContentFunc: subFn,
					StyleFunc: func() core.Style {
						return core.Style{FontSize: 10.5, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink2}
					},
				},
			},
		}
	}
	vDiv := func() core.Node {
		return core.View{
			StyleFunc: func() core.Style {
				return core.Style{Width: core.Pt(1), Height: core.Pct(100), Background: a.palette(cx).Divider, FlexShrink: core.NoShrink}
			},
		}
	}

	modelsKey := core.NewMemo(cx, func() string {
		conv, _, an, ok := a.currentAnalytics()
		if !ok {
			return ""
		}
		names := make([]string, len(an.Models))
		for i, m := range an.Models {
			names[i] = fmt.Sprintf("%s:%d", m.Name, m.RequestCount)
		}
		return conv.ID + "|" + strings.Join(names, "|")
	})

	notableKey := core.NewMemo(cx, func() string {
		conv, _, an, ok := a.currentAnalytics()
		if !ok {
			return ""
		}
		tab := a.costNotableTabSig.Get()
		var list []model.RequestRecord
		switch tab {
		case "slow":
			list = an.TopSlowReqs
		case "cache":
			list = an.TopLowCacheReqs
		default:
			list = an.TopExpensiveReqs
		}
		seqs := make([]string, len(list))
		for i, r := range list {
			seqs[i] = fmt.Sprintf("%d", r.Seq)
		}
		return conv.ID + "|" + tab + "|" + strings.Join(seqs, ",")
	})

	tabPill := func(id, tab string, labelFn func() string) core.Node {
		hov := core.NewSignal(cx, false)
		active := func() bool { return a.costNotableTabSig.Get() == tab }
		return core.View{
			TestID:    id,
			Role:      core.RoleButton,
			Selected:  active,
			LabelFunc: labelFn,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{Padding: core.Symmetric(3, 8), CornerRadius: 999, Cursor: core.CursorPointer}
				if active() {
					st.Background = pal.SegPill
					st.Shadows = []core.BoxShadow{{Offset: core.Point{Y: 1}, Blur: 4, Color: pal.ShadowPill}}
				} else if hov.Get() {
					st.Background = pal.CardHover
				}
				return st
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { a.costNotableTabSig.Set(tab) },
			Children: []core.Node{
				core.Text{
					ContentFunc: labelFn,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink3
						if active() || hov.Get() {
							col = pal.Ink1
						}
						return core.Style{FontSize: 10.5, FontWeight: core.FontWeightMedium, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
					},
				},
			},
		}
	}

	return core.View{
		TestID: "cost-canvas",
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
			// Header
			core.View{
				TestID:  "cost-header",
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				Style: core.Style{
					Direction:      core.Row,
					Padding:        core.Edges{Top: 2, Right: 4, Bottom: 0, Left: 4},
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            12,
					FlexShrink:     core.NoShrink,
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Gap: 3, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return a.tr().CostViewTitle },
								StyleFunc: func() core.Style {
									lm := a.layoutMetrics(cx)
									return core.Style{
										FontSize:      lm.headerTitleSize,
										FontWeight:    core.FontWeightSemibold,
										LetterSpacing: -0.3,
										Color:         a.palette(cx).Ink1,
									}
								},
							},
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									conv, vm, ok := a.currentScopeView()
									if !ok {
										return ""
									}
									return fmt.Sprintf("%s · %s", conv.Title, fmt.Sprintf(a.tr().SwimlaneLaneReqFmt, len(vm.requests)))
								},
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 11.5, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3}
								},
							},
						},
					},
					theme.GlassIconButton{
						TestID:    "cost-copy-report",
						Palette:   func() theme.Palette { return a.palette(cx) },
						SVG:       theme.IconCopy,
						Size:      28,
						IconSize:  13.5,
						Radius:    9,
						LabelFunc: func() string { return a.tr().CopyReportTip },
						OnPress:   func() { a.copyLiveReport(cx) },
					},
				},
			},
			// Row 1: Seamless 3-cell 1px Architectural Summary Ribbon
			core.View{
				TestID: "cost-summary-row",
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
				Children: []core.Node{
					summaryTile(
						func() string { return a.tr().StripTotalCost },
						func() string {
							_, vm, ok := a.currentScopeView()
							if !ok {
								return "$0.000"
							}
							return theme.FormatUSD(vm.metrics.SessionCostUSD)
						},
						func() string {
							conv, ok := a.currentConversation()
							if !ok {
								return ""
							}
							return fmt.Sprintf("%s %s · %s %s",
								a.tr().CostRoot, theme.FormatUSD(conv.Root.Metrics.SessionCostUSD),
								a.tr().CostSub, theme.FormatUSD(conv.SubagentsCostUSD),
							)
						},
						func(p theme.Palette) core.Color { return p.Ink1 },
					),
					vDiv(),
					summaryTile(
						func() string { return a.tr().StripCacheSaved },
						func() string {
							_, _, an, ok := a.currentAnalytics()
							if !ok {
								return "$0.00"
							}
							if an.CacheSavedUSD >= 100 {
								return theme.FormatUSD2(an.CacheSavedUSD)
							}
							return theme.FormatUSD(an.CacheSavedUSD)
						},
						func() string {
							_, vm, ok := a.currentScopeView()
							if !ok {
								return ""
							}
							return a.tr().InspHit + " " + theme.FormatPct(vm.metrics.WeightedCacheHitRate*100)
						},
						func(p theme.Palette) core.Color { return p.Green },
					),
					vDiv(),
					summaryTile(
						func() string { return a.tr().LatencySplitTitle },
						func() string {
							_, _, an, ok := a.currentAnalytics()
							if !ok {
								return "—"
							}
							return fmt.Sprintf("%.0f%% / %.0f%%", an.TTFTShare*100, (1-an.TTFTShare)*100)
						},
						func() string {
							_, _, an, ok := a.currentAnalytics()
							if !ok {
								return ""
							}
							dec := math.Max(0, (an.AvgTotalDur - an.AvgTTFT).Seconds())
							return fmt.Sprintf("TTFT %s · %s", theme.FormatSec(an.AvgTTFT.Seconds()), theme.FormatSec(dec))
						},
						func(p theme.Palette) core.Color { return p.Amber },
					),
				},
			},
			// Row 2: Scrollable Model Attribution Table + Notable Outlier Requests
			core.Scroll{
				TestID: "cost-body-scroll",
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
					Width:      core.Pct(100),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 10, Padding: core.Edges{Bottom: 10}},
						Children: []core.Node{
							// Per-Model Attribution Card
							theme.GlassCard{
								Palette: func() theme.Palette { return a.palette(cx) },
								Options: theme.CardOptions{
									TestID:  "cost-models-card",
									Radius:  8,
									Padding: core.Symmetric(12, 14),
									Gap:     8,
									StyleFunc: func() core.Style {
										return core.Style{Direction: core.Column, Width: core.Pct(100)}
									},
								},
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
												ContentFunc: func() string { return a.tr().ModelSplitTitle },
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 12.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink1}
												},
											},
											core.Text{
												ContentFunc: func() string { return a.tr().ClickModelToFilter },
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 10, Color: a.palette(cx).Ink3}
												},
											},
										},
									},
									// Table Header
									core.View{
										StyleFunc: func() core.Style {
											return core.Style{
												Direction:    core.Row,
												Width:        core.Pct(100),
												Padding:      core.Edges{Bottom: 5, Left: 6, Right: 6},
												Borders:      core.Edges{Bottom: 1},
												BorderColors: core.EdgeColors{Bottom: a.palette(cx).Divider},
												AlignItems:   core.AlignCenter,
												Gap:          8,
											}
										},
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string { return a.tr().CostModelCol },
												StyleFunc: func() core.Style {
													return core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), FontSize: 10, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink3}
												},
											},
											core.Text{
												ContentFunc: func() string { return a.tr().CostReqsCol },
												StyleFunc:   func() core.Style { return core.Style{Width: core.Pt(42), TextAlign: core.TextAlignRight, FontSize: 10, Color: a.palette(cx).Ink3} },
											},
											core.Text{
												ContentFunc: func() string { return a.tr().ColCacheHit },
												StyleFunc:   func() core.Style { return core.Style{Width: core.Pt(52), TextAlign: core.TextAlignRight, FontSize: 10, Color: a.palette(cx).Ink3} },
											},
											core.Text{
												Content:   "TTFT",
												StyleFunc: func() core.Style { return core.Style{Width: core.Pt(46), TextAlign: core.TextAlignRight, FontSize: 10, Color: a.palette(cx).Ink3} },
											},
											core.Text{
												Content:   "TPS",
												StyleFunc: func() core.Style { return core.Style{Width: core.Pt(48), TextAlign: core.TextAlignRight, FontSize: 10, Color: a.palette(cx).Ink3} },
											},
											core.Text{
												ContentFunc: func() string { return a.tr().CostSavedCol },
												StyleFunc:   func() core.Style { return core.Style{Width: core.Pt(58), TextAlign: core.TextAlignRight, FontSize: 10, Color: a.palette(cx).Ink3} },
											},
											core.Text{
												ContentFunc: func() string { return a.tr().CostSpendCol },
												StyleFunc:   func() core.Style { return core.Style{Width: core.Pt(108), TextAlign: core.TextAlignRight, FontSize: 10, Color: a.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap} },
											},
										},
									},
									core.Dynamic(func(cx *core.Scope) core.Node {
										_ = modelsKey.Get()
										_, _, an, ok := a.currentAnalytics()
										if !ok || len(an.Models) == 0 {
											return core.Text{
												ContentFunc: func() string { return a.tr().NoRequests },
												StyleFunc:   func() core.Style { return core.Style{FontSize: 11.5, Color: a.palette(cx).Ink3, Padding: core.All(10)} },
											}
										}
										rows := make([]core.Node, 0, len(an.Models))
										for i, m0 := range an.Models {
											m := m0
											idx := i
											hov := core.NewSignal(cx, false)
											rows = append(rows, core.View{
												TestID: fmt.Sprintf("cost-model-row-%d", idx),
												Role:   core.RoleButton,
												Label:  m.Name,
												StyleFunc: func() core.Style {
													pal := a.palette(cx)
													st := core.Style{
														Direction:    core.Column,
														Width:        core.Pct(100),
														Padding:      core.Symmetric(6, 6),
														CornerRadius: 8,
														Gap:          4,
														Cursor:       core.CursorPointer,
													}
													if hov.Get() {
														st.Background = pal.SegBg
													}
													return st
												},
												OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
												OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
												OnPress:      func(core.PressEvent) { a.FilterByModel(m.Name) },
												Children: []core.Node{
													core.View{
														Style: core.Style{Direction: core.Row, Width: core.Pct(100), AlignItems: core.AlignCenter, Gap: 8},
														Children: []core.Node{
															core.View{
																Style: core.Style{Direction: core.Row, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Overflow: core.Hidden, AlignItems: core.AlignCenter, Gap: 6},
																Children: []core.Node{
																	core.View{
																		StyleFunc: func() core.Style {
																			return core.Style{Width: core.Pt(7), Height: core.Pt(7), CornerRadius: 3.5, Background: ModelAccentColor(a.palette(cx), m.Name), FlexShrink: core.NoShrink}
																		},
																	},
																	core.Text{
																		MaxLines: 1,
																		Content:  m.Name,
																		StyleFunc: func() core.Style {
																			return core.Style{FontSize: 11.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink1, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
																		},
																	},
																},
															},
															core.Text{
																Content: fmt.Sprintf("%d", m.RequestCount),
																StyleFunc: func() core.Style {
																	return core.Style{Width: core.Pt(42), TextAlign: core.TextAlignRight, FontSize: 11, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink2}
																},
															},
															core.Text{
																Content: theme.FormatPct(m.AvgCacheHitPct),
																StyleFunc: func() core.Style {
																	return core.Style{Width: core.Pt(52), TextAlign: core.TextAlignRight, FontSize: 11, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink2}
																},
															},
															core.Text{
																Content: theme.FormatSec(m.AvgTTFT.Seconds()),
																StyleFunc: func() core.Style {
																	return core.Style{Width: core.Pt(46), TextAlign: core.TextAlignRight, FontSize: 11, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink2}
																},
															},
															core.Text{
																Content: fmt.Sprintf("%.0f", m.WeightedTPS),
																StyleFunc: func() core.Style {
																	return core.Style{Width: core.Pt(48), TextAlign: core.TextAlignRight, FontSize: 11, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink1}
																},
															},
															core.Text{
																Content: theme.FormatUSD(m.CacheSavedUSD),
																StyleFunc: func() core.Style {
																	return core.Style{Width: core.Pt(58), TextAlign: core.TextAlignRight, FontSize: 11, FontVariant: core.FontTabularNums, Color: a.palette(cx).Green}
																},
															},
															core.Text{
																Content: fmt.Sprintf("%s (%.0f%%)", theme.FormatUSD(m.CostUSD), m.CostShare*100),
																StyleFunc: func() core.Style {
																	return core.Style{
																		Width:       core.Pt(108),
																		TextAlign:   core.TextAlignRight,
																		FontSize:    11.5,
																		FontWeight:  core.FontWeightSemibold,
																		FontVariant: core.FontTabularNums,
																		Color:       a.palette(cx).Ink1,
																		WhiteSpace:  core.WhiteSpaceNoWrap,
																	}
																},
															},
														},
													},
													// Thin proportional spend bar
													core.Canvas{
														Style: core.Style{Width: core.Pct(100), Height: core.Pt(3.5)},
														Draw: func(d *core.Drawing, size core.Size) {
															pal := a.palette(cx)
															w, h := float32(size.Width), float32(size.Height)
															if w <= 0 || h <= 0 {
																return
															}
															d.SetFillColor(pal.Track)
															d.BeginPath().RoundRect(0, 0, w, h, h/2).Fill()
															if m.CostShare > 0 {
																fw := max(h, w*float32(m.CostShare))
																d.SetFillColor(ModelAccentColor(pal, m.Name))
																d.BeginPath().RoundRect(0, 0, fw, h, h/2).Fill()
															}
														},
													},
												},
											})
										}
										return core.View{
											Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 2},
											Children: rows,
										}
									}),
								},
							},
							// Notable & Outlier Requests Card
							theme.GlassCard{
								Palette: func() theme.Palette { return a.palette(cx) },
								Options: theme.CardOptions{
									TestID:  "cost-notable-card",
									Radius:  8,
									Padding: core.Symmetric(12, 14),
									Gap:     8,
									StyleFunc: func() core.Style {
										return core.Style{Direction: core.Column, Width: core.Pct(100)}
									},
								},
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
												ContentFunc: func() string { return a.tr().NotableReqsTitle },
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 12.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink1}
												},
											},
											core.View{
												StyleFunc: func() core.Style {
													return core.Style{
														Direction:    core.Row,
														Padding:      core.All(2),
														CornerRadius: 999,
														Background:   a.palette(cx).SegBg,
														Gap:          1,
													}
												},
												Children: []core.Node{
													tabPill("notable-tab-cost", "cost", func() string { return a.tr().ReqSortCost }),
													tabPill("notable-tab-slow", "slow", func() string { return a.tr().ReqSortSlow }),
													tabPill("notable-tab-cache", "cache", func() string { return a.tr().ReqSortLowCache }),
												},
											},
										},
									},
									core.Dynamic(func(cx *core.Scope) core.Node {
										_ = notableKey.Get()
										_, _, an, ok := a.currentAnalytics()
										if !ok {
											return nil
										}
										var list []model.RequestRecord
										switch a.costNotableTabSig.Get() {
										case "slow":
											list = an.TopSlowReqs
										case "cache":
											list = an.TopLowCacheReqs
										default:
											list = an.TopExpensiveReqs
										}
										if len(list) == 0 {
											return core.Text{
												ContentFunc: func() string { return a.tr().NoRequests },
												StyleFunc:   func() core.Style { return core.Style{FontSize: 11.5, Color: a.palette(cx).Ink3} },
											}
										}
										rows := make([]core.Node, 0, len(list))
										for _, r0 := range list {
											r := r0
											hov := core.NewSignal(cx, false)
											agName := a.tr().AgentName(r.AgentID, r.AgentName)
											rows = append(rows, core.View{
												TestID: fmt.Sprintf("notable-req-%d", r.Seq),
												Role:   core.RoleButton,
												Label:  fmt.Sprintf("#%d %s", r.Seq, agName),
												StyleFunc: func() core.Style {
													st := core.Style{
														Direction:      core.Row,
														Width:          core.Pct(100),
														Padding:        core.Symmetric(5, 8),
														CornerRadius:   8,
														JustifyContent: core.JustifySpaceBetween,
														AlignItems:     core.AlignCenter,
														Gap:            8,
														Cursor:         core.CursorPointer,
													}
													if hov.Get() {
														st.Background = a.palette(cx).SegBg
													}
													return st
												},
												OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
												OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
												OnPress:      func(core.PressEvent) { a.OpenInspector(r.Seq) },
												Children: []core.Node{
													core.View{
														Style: core.Style{Direction: core.Row, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), AlignItems: core.AlignCenter, Gap: 6},
														Children: []core.Node{
															core.Text{
																Content: fmt.Sprintf("#%d", r.Seq),
																StyleFunc: func() core.Style {
																	return core.Style{FontSize: 11, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3, FlexShrink: core.NoShrink}
																},
															},
															core.Text{
																MaxLines: 1,
																Content:  agName,
																StyleFunc: func() core.Style {
																	return core.Style{FontSize: 11.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink1}
																},
															},
															core.Text{
																MaxLines: 1,
																Content:  theme.ShortName(r.ModelDisplay, 16),
																StyleFunc: func() core.Style {
																	return core.Style{FontSize: 10, Color: a.palette(cx).Ink3}
																},
															},
														},
													},
													core.View{
														Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexShrink: core.NoShrink},
														Children: []core.Node{
															core.Text{
																Content: theme.FormatPct(r.CacheHitRate * 100),
																StyleFunc: func() core.Style {
																	pal := a.palette(cx)
																	col := pal.Ink2
																	if r.CacheHitRate < 0.50 {
																		col = pal.Amber
																	}
																	return core.Style{Width: core.Pt(44), TextAlign: core.TextAlignRight, FontSize: 11, FontVariant: core.FontTabularNums, Color: col}
																},
															},
															core.Text{
																Content: theme.FormatSec(r.TTFT.Seconds()),
																StyleFunc: func() core.Style {
																	pal := a.palette(cx)
																	col := pal.Ink2
																	if r.TTFT.Seconds() >= 10 {
																		col = pal.Amber
																	}
																	return core.Style{Width: core.Pt(44), TextAlign: core.TextAlignRight, FontSize: 11, FontVariant: core.FontTabularNums, Color: col}
																},
															},
															core.Text{
																Content: theme.FormatUSD(r.CostUSD),
																StyleFunc: func() core.Style {
																	return core.Style{Width: core.Pt(56), TextAlign: core.TextAlignRight, FontSize: 11.5, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink1}
																},
															},
														},
													},
												},
											})
										}
										return core.View{
											Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 2},
											Children: rows,
										}
									}),
								},
							},
						},
					},
				},
			},
		},
	}
}
