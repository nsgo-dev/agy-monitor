package desktop

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

// buildFlightHeroRibbon renders the v5.0 Obsidian Flight Deck edge-to-edge 5-cell
// seamless 1px-hairline hero metric bar (zero rounded cards, oversized tabular metrics).
func (a *App) buildFlightHeroRibbon(cx *core.Scope) core.Node {
	cell := func(
		testID string,
		metric MetricKind,
		selectable bool,
		labelFn func() string,
		tagFn func() (string, core.Color),
		valFn func() string,
		valColFn func(theme.Palette) core.Color,
		subFn func() string,
		accentFn func(theme.Palette) core.Color,
		onPress func(),
	) core.Node {
		hov := core.NewSignal(cx, false)
		isSel := func() bool { return selectable && a.metricSig.Get() == metric }
		return core.View{
			TestID:    testID,
			Role:      core.RoleButton,
			Selected:  isSel,
			LabelFunc: labelFn,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{
					Direction:  core.Column,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					Padding:    core.Edges{Top: 13, Right: 16, Bottom: 13, Left: 16},
					Gap:        4,
					Cursor:     core.CursorPointer,
					Position:   core.Relative,
				}
				if isSel() {
					st.Background = theme.WithAlpha(accentFn(pal), 0.045)
				} else if hov.Get() {
					st.Background = pal.CardHover
				}
				return st
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { onPress() },
			Children: []core.Node{
				// Top row: uppercase/crisp label + right status/share tag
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
							ContentFunc: labelFn,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:      10,
									FontWeight:    core.FontWeightSemibold,
									LetterSpacing: 0.4,
									Color:         a.palette(cx).Ink3,
									WhiteSpace:    core.WhiteSpaceNoWrap,
									FlexShrink:    core.Shrink(1),
									MinWidth:      core.Pt(0),
								}
							},
						},
						core.Show{
							When: func() bool {
								if tagFn == nil {
									return false
								}
								t, _ := tagFn()
								return t != ""
							},
							Then: func(cx *core.Scope) core.Node {
								return core.Text{
									MaxLines: 1,
									ContentFunc: func() string {
										t, _ := tagFn()
										return t
									},
									StyleFunc: func() core.Style {
										_, col := tagFn()
										return core.Style{
											FontSize:    9.5,
											FontWeight:  core.FontWeightSemibold,
											FontVariant: core.FontTabularNums,
											Color:       col,
											WhiteSpace:  core.WhiteSpaceNoWrap,
											FlexShrink:  core.NoShrink,
										}
									},
								}
							},
						},
					},
				},
				// Big bold tabular hero number
				core.Text{
					MaxLines:    1,
					ContentFunc: valFn,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink1
						if valColFn != nil {
							col = valColFn(pal)
						}
						return core.Style{
							FontSize:      24,
							FontWeight:    core.FontWeightBold,
							FontVariant:   core.FontTabularNums,
							LetterSpacing: -0.7,
							Color:         col,
							WhiteSpace:    core.WhiteSpaceNoWrap,
						}
					},
				},
				// Crisp subtitle
				core.Text{
					MaxLines:    1,
					ContentFunc: subFn,
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:    10.5,
							FontVariant: core.FontTabularNums,
							Color:       a.palette(cx).Ink2,
							WhiteSpace:  core.WhiteSpaceNoWrap,
						}
					},
				},
				// Razor-sharp 2px bottom indicator bar on active metric cell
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
									Background:    accentFn(a.palette(cx)),
									PointerEvents: core.PointerEventsNone,
								}
							},
						}
					},
				},
			},
		}
	}

	vLine := func() core.Node {
		return core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Width:      core.Pt(1),
					Height:     core.Pct(100),
					Background: a.palette(cx).Divider,
					FlexShrink: core.NoShrink,
				}
			},
		}
	}

	return core.View{
		TestID: "kpi-grid",
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			return core.Style{
				Direction:    core.Row,
				Width:        core.Pct(100),
				AlignItems:   core.AlignStretch,
				Background:   pal.ShellBg,
				Borders:      core.Edges{Bottom: 1},
				BorderColors: core.EdgeColors{Bottom: pal.Divider},
				FlexShrink:   core.NoShrink,
			}
		},
		Children: []core.Node{
			// 1. Session Spend + Live Burn Rate
			cell(
				"kpi-cost",
				MetricCost,
				true,
				func() string { return a.tr().StripTotalCost },
				func() (string, core.Color) {
					pal := a.palette(cx)
					conv, vm, ok := a.currentScopeView()
					if !ok || !vm.isTreeView || conv.TreeMetrics.SessionCostUSD <= 0 {
						return "", pal.Ink3
					}
					rootPct := conv.Root.Metrics.SessionCostUSD / conv.TreeMetrics.SessionCostUSD * 100
					subPct := 100 - rootPct
					if subPct < 0 {
						subPct = 0
					}
					return fmt.Sprintf("%s %.0f%% / %s %.0f%%", a.tr().CostRoot, rootPct, a.tr().CostSub, subPct), pal.Indigo
				},
				func() string {
					_ = a.animTickSig.Get()
					_, vm, ok := a.currentScopeView()
					if !ok {
						return "$0.000"
					}
					return theme.FormatUSD(vm.metrics.SessionCostUSD)
				},
				func(p theme.Palette) core.Color { return p.Ink1 },
				func() string {
					_, vm, an, ok := a.currentAnalytics()
					if !ok {
						return ""
					}
					if an.BurnActive && an.BurnRatePerHour >= 0.01 {
						return "↗ " + fmt.Sprintf(a.tr().StripBurnRateFmt, theme.FormatUSD2(an.BurnRatePerHour))
					}
					return a.tr().KPINodeTurnCost + " " + theme.FormatUSD(vm.metrics.TurnCostUSD)
				},
				func(p theme.Palette) core.Color { return p.Indigo },
				func() { a.SelectMetric(MetricCost) },
			),
			vLine(),
			// 2. Cache Saved + Hit Rate
			cell(
				"kpi-cache",
				MetricCache,
				true,
				func() string { return a.tr().StripCacheSaved },
				func() (string, core.Color) {
					pal := a.palette(cx)
					_, vm, ok := a.currentScopeView()
					if !ok {
						return "", pal.Green
					}
					return theme.FormatPct(vm.metrics.WeightedCacheHitRate*100) + " HIT", pal.Green
				},
				func() string {
					_, vm, an, ok := a.currentAnalytics()
					if !ok {
						return "0.0%"
					}
					if an.CacheSavedUSD >= 100 {
						return theme.FormatUSD2(an.CacheSavedUSD)
					}
					if an.CacheSavedUSD > 0 {
						return theme.FormatUSD(an.CacheSavedUSD)
					}
					return theme.FormatPct(vm.metrics.WeightedCacheHitRate * 100)
				},
				func(p theme.Palette) core.Color { return p.Green },
				func() string {
					_, vm, an, ok := a.currentAnalytics()
					if !ok {
						return ""
					}
					if an.CacheSavedUSD > 0 && vm.metrics.SessionCostUSD > 0 {
						eff := an.CacheSavedUSD / (an.CacheSavedUSD + vm.metrics.SessionCostUSD) * 100
						return fmt.Sprintf("%s · %s", fmt.Sprintf(a.tr().SwimlaneLaneReqFmt, len(vm.requests)), fmt.Sprintf(a.tr().CacheSavedEffFmt, eff))
					}
					return fmt.Sprintf(a.tr().SwimlaneLaneReqFmt, len(vm.requests))
				},
				func(p theme.Palette) core.Color { return p.Green },
				func() { a.SelectMetric(MetricCache) },
			),
			vLine(),
			// 3. Avg TTFT
			cell(
				"kpi-ttft",
				MetricTTFT,
				true,
				func() string { return a.tr().KPINodeTTFT },
				nil,
				func() string {
					_ = a.animTickSig.Get()
					_, vm, ok := a.currentScopeView()
					if !ok {
						return "0.00s"
					}
					return theme.FormatSec(vm.metrics.AvgTTFT.Seconds())
				},
				func(p theme.Palette) core.Color { return p.Ink1 },
				func() string {
					_, vm, ok := a.currentScopeView()
					if !ok || vm.metrics.LatestRequest == nil {
						return ""
					}
					return a.tr().SubLatest + " " + theme.FormatSec(vm.metrics.LatestRequest.TTFT.Seconds())
				},
				func(p theme.Palette) core.Color { return p.Amber },
				func() { a.SelectMetric(MetricTTFT) },
			),
			vLine(),
			// 4. Decode Throughput TPS
			cell(
				"kpi-tps",
				MetricTPS,
				true,
				func() string { return a.tr().KPINodeTPS },
				func() (string, core.Color) {
					pal := a.palette(cx)
					conv, ok := a.currentConversation()
					if ok && conv.Running {
						return "LIVE", pal.Accent
					}
					return "", pal.Ink3
				},
				func() string {
					_ = a.animTickSig.Get()
					_, vm, ok := a.currentScopeView()
					if !ok {
						return "0.0"
					}
					return theme.FormatTPS(vm.metrics.WeightedDecodeTPS) + " t/s"
				},
				func(p theme.Palette) core.Color { return p.Accent },
				func() string {
					_, vm, ok := a.currentScopeView()
					if !ok || vm.metrics.LatestRequest == nil {
						return ""
					}
					return a.tr().SubLatest + " " + theme.FormatTPS(vm.metrics.LatestRequest.DecodeTPS) + " t/s"
				},
				func(p theme.Palette) core.Color { return p.Accent },
				func() { a.SelectMetric(MetricTPS) },
			),
			vLine(),
			// 5. Active Peak Context (ZERO false dead-worker panic!)
			cell(
				"kpi-active-peak",
				MetricTPS,
				false,
				func() string { return a.tr().StripActivePeak },
				func() (string, core.Color) {
					pal := a.palette(cx)
					_, _, an, ok := a.currentAnalytics()
					wt := a.settingsSig.Get().ContextWarnThreshold
					if ok && an.HasActivePeak && wt > 0 && an.ActivePeakRatio >= wt {
						return "WARN", pal.Danger
					}
					return "NOMINAL", pal.Green
				},
				func() string {
					_, _, an, ok := a.currentAnalytics()
					if !ok || !an.HasActivePeak {
						return a.tr().StripBurnIdle
					}
					return theme.FormatPct(an.ActivePeakRatio * 100)
				},
				func(p theme.Palette) core.Color {
					_, _, an, ok := a.currentAnalytics()
					wt := a.settingsSig.Get().ContextWarnThreshold
					if ok && an.HasActivePeak && wt > 0 && an.ActivePeakRatio >= wt {
						return p.Danger
					}
					return p.Ink1
				},
				func() string {
					_, _, an, ok := a.currentAnalytics()
					if !ok || !an.HasActivePeak {
						return a.tr().StripActiveIdle
					}
					name := theme.ShortName(an.ActivePeakAgentName, 14)
					if an.HistWarnCount > 0 {
						return fmt.Sprintf("%s · %d %s", name, an.HistWarnCount, a.tr().FilterWarn)
					}
					return name
				},
				func(p theme.Palette) core.Color { return p.Danger },
				func() {
					_, _, an, ok := a.currentAnalytics()
					if ok && an.HasActivePeak && an.ActivePeakAgentID != "" {
						a.FocusAgent(an.ActivePeakAgentID)
						return
					}
					a.SetActiveView(ViewAgents)
				},
			),
		},
	}
}

// buildFlightSplitBody renders the v5.0 seamless 1px asymmetric split body:
//   - Left (~70%): Multi-Model Telemetry Scope (top) + Live Swarm 2x2 Grid or Single-Node Context Anatomy (bottom)
//   - Right (~30%): Pinned Real-Time Anomaly Radar + Live Request Stream Feed
func (a *App) buildFlightSplitBody(cx *core.Scope) core.Node {
	return core.View{
		TestID: "flight-split-body",
		Style: core.Style{
			Direction:  core.Row,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
			Width:      core.Pct(100),
			AlignItems: core.AlignStretch,
		},
		Children: []core.Node{
			// Left Main Column (Telemetry Scope + Swarm/Context Bay)
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{
						Direction:    core.Column,
						FlexGrow:     1,
						FlexShrink:   core.Shrink(1),
						MinWidth:     core.Pt(0),
						MinHeight:    core.Pt(0),
						Borders:      core.Edges{Right: 1},
						BorderColors: core.EdgeColors{Right: a.palette(cx).Divider},
					}
				},
				Children: []core.Node{
					a.buildTelemetryCard(cx),
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Width:        core.Pct(100),
								Borders:      core.Edges{Top: 1},
								BorderColors: core.EdgeColors{Top: a.palette(cx).Divider},
								FlexShrink:   core.NoShrink,
							}
						},
						Children: []core.Node{
							core.Show{
								When: func() bool {
									_, vm, ok := a.currentScopeView()
									return ok && vm.isTreeView
								},
								Then: func(cx *core.Scope) core.Node {
									return a.buildFlightSwarmBay(cx)
								},
								Else: func(cx *core.Scope) core.Node {
									return a.buildHeroContextCard(cx)
								},
							},
						},
					},
				},
			},
			// Right Live Stream Column (Anomaly Radar + Real-Time Request Feed)
			a.buildFlightLiveStreamCol(cx),
		},
	}
}

// buildFlightModelChips renders clickable inline model filter chips right inside the
// Telemetry Scope bay (All Models | Neon High 91% | Hydrogen 9% | Flash Lite | Full Attribution ›).
func (a *App) buildFlightModelChips(cx *core.Scope) core.Node {
	modelKey := core.NewMemo(cx, func() string {
		conv, _, an, ok := a.currentAnalytics()
		if !ok || len(an.Models) == 0 {
			return ""
		}
		lim := 4
		if len(an.Models) < lim {
			lim = len(an.Models)
		}
		names := make([]string, lim)
		for i := 0; i < lim; i++ {
			names[i] = an.Models[i].Name
		}
		return conv.ID + "|" + strings.Join(names, "|")
	})

	costLinkHov := core.NewSignal(cx, false)
	allHov := core.NewSignal(cx, false)

	return core.Show{
		When: func() bool {
			_, _, an, ok := a.currentAnalytics()
			return ok && len(an.Models) > 0
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "model-mini-split",
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            8,
					FlexShrink:     core.NoShrink,
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						key := modelKey.Get()
						if key == "" {
							return nil
						}
						parts := strings.Split(key, "|")
						if len(parts) < 2 {
							return nil
						}
						mNames := parts[1:]
						chips := make([]core.Node, 0, 1+len(mNames))
						// "All Models" reset chip
						chips = append(chips, core.View{
							TestID: "mini-model-all",
							Role:   core.RoleButton,
							Label:  a.tr().AllModelsFilter,
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								active := a.modelFilterSig.Get() == ""
								bg := core.Transparent
								bd := pal.Divider
								if active {
									bg = pal.CardActive
									bd = theme.WithAlpha(pal.Accent, 0.55)
								} else if allHov.Get() {
									bg = pal.CardHover
								}
								return core.Style{
									Padding:      core.Symmetric(3, 8),
									CornerRadius: 5,
									Background:   bg,
									BorderWidth:  1,
									BorderColor:  bd,
									Cursor:       core.CursorPointer,
									FlexShrink:   core.NoShrink,
								}
							},
							OnMouseEnter: func(core.MouseEvent) { allHov.Set(true) },
							OnMouseLeave: func(core.MouseEvent) { allHov.Set(false) },
							OnPress:      func(core.PressEvent) { a.FilterByModel("") },
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return a.tr().AllModelsFilter },
									StyleFunc: func() core.Style {
										pal := a.palette(cx)
										col := pal.Ink2
										if a.modelFilterSig.Get() == "" {
											col = pal.Ink1
										}
										return core.Style{FontSize: 10.5, FontWeight: core.FontWeightMedium, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
									},
								},
							},
						})
						for _, mName0 := range mNames {
							mName := mName0
							hov := core.NewSignal(cx, false)
							findM := func() (ModelAttribution, bool) {
								_, _, an, ok := a.currentAnalytics()
								if !ok {
									return ModelAttribution{}, false
								}
								for _, m := range an.Models {
									if m.Name == mName {
										return m, true
									}
								}
								return ModelAttribution{}, false
							}
							chips = append(chips, core.View{
								TestID: "mini-model-" + mName,
								Role:   core.RoleButton,
								Label:  mName,
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									active := a.modelFilterSig.Get() == mName
									bg := core.Transparent
									bd := pal.Divider
									if active {
										bg = pal.CardActive
										bd = theme.WithAlpha(pal.Accent, 0.65)
									} else if hov.Get() {
										bg = pal.CardHover
									}
									return core.Style{
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Gap:          5,
										Padding:      core.Symmetric(3, 8),
										CornerRadius: 5,
										Background:   bg,
										BorderWidth:  1,
										BorderColor:  bd,
										Cursor:       core.CursorPointer,
										FlexShrink:   core.Shrink(1),
										MinWidth:     core.Pt(0),
										Overflow:     core.Hidden,
									}
								},
								OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
								OnPress: func(core.PressEvent) {
									if a.modelFilterSig.Get() == mName {
										a.FilterByModel("")
									} else {
										a.FilterByModel(mName)
									}
								},
								Children: []core.Node{
									core.View{
										StyleFunc: func() core.Style {
											return core.Style{
												Width:        core.Pt(6),
												Height:       core.Pt(6),
												CornerRadius: 3,
												Background:   ModelAccentColor(a.palette(cx), mName),
												FlexShrink:   core.NoShrink,
											}
										},
									},
									core.Text{
										MaxLines: 1,
										ContentFunc: func() string {
											short := ShortModelChipName(mName)
											if m, ok := findM(); ok {
												return fmt.Sprintf("%s %.0f%%", short, m.CostShare*100)
											}
											return short
										},
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											col := pal.Ink2
											if a.modelFilterSig.Get() == mName {
												col = pal.Ink1
											}
											return core.Style{
												FontSize:    10.5,
												FontWeight:  core.FontWeightMedium,
												FontVariant: core.FontTabularNums,
												Color:       col,
												WhiteSpace:  core.WhiteSpaceNoWrap,
											}
										},
									},
								},
							})
						}
						return core.View{
							Style: core.Style{
								Direction:  core.Row,
								AlignItems: core.AlignCenter,
								Gap:        5,
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinWidth:   core.Pt(0),
								Overflow:   core.Hidden,
							},
							Children: chips,
						}
					}),
					core.View{
						TestID:    "radar-cost-btn",
						Role:      core.RoleButton,
						LabelFunc: func() string { return a.tr().NavCost },
						StyleFunc: func() core.Style {
							st := core.Style{Padding: core.Symmetric(2, 6), CornerRadius: 5, Cursor: core.CursorPointer, FlexShrink: core.NoShrink}
							if costLinkHov.Get() {
								st.Background = a.palette(cx).AccentSoft
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { costLinkHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { costLinkHov.Set(false) },
						OnPress:      func(core.PressEvent) { a.SetActiveView(ViewCost) },
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return a.tr().FullAttributionLink },
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Accent, WhiteSpace: core.WhiteSpaceNoWrap}
								},
							},
						},
					},
				},
			}
		},
	}
}

// buildFlightSwarmBay renders the compact 2x2 active swarm worker tile grid inside the
// bottom left bay of the Flight Deck (click any tile to focus that agent).
func (a *App) buildFlightSwarmBay(cx *core.Scope) core.Node {
	fleetKey := core.NewMemo(cx, func() string {
		conv, _, an, ok := a.currentAnalytics()
		if !ok {
			return ""
		}
		mode := "active"
		if len(an.ActiveFleet) == 0 {
			mode = "recent"
		}
		ids := make([]string, 0, 4)
		seen := make(map[string]bool, 4)
		addFrom := func(list []model.AgentNode, target int) {
			for _, ag := range list {
				if seen[ag.ID] {
					continue
				}
				seen[ag.ID] = true
				ids = append(ids, ag.ID)
				if len(ids) >= target {
					return
				}
			}
		}
		addFrom(an.ActiveFleet, 4)
		if len(ids) < 4 {
			addFrom(an.RecentFleet, 4)
		}
		return conv.ID + "|" + mode + "|" + strings.Join(ids, ",")
	})

	allBtnHov := core.NewSignal(cx, false)

	return core.View{
		TestID: "hero-context-card",
		StyleFunc: func() core.Style {
			return core.Style{
				Direction:  core.Column,
				Width:      core.Pct(100),
				Background: a.palette(cx).SidebarBg,
				Padding:    core.Edges{Top: 12, Right: 20, Bottom: 14, Left: 20},
				Gap:        9,
				FlexShrink: core.NoShrink,
			}
		},
		Children: []core.Node{
			// Bay Header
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
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									_, _, an, ok := a.currentAnalytics()
									if ok && an.ActiveCount > 0 {
										return a.tr().ActiveFleetTitle + " · " + fmt.Sprintf(a.tr().RunningBadge, an.ActiveCount)
									}
									return a.tr().RecentFleetTitle
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:      10.5,
										FontWeight:    core.FontWeightSemibold,
										LetterSpacing: 0.4,
										Color:         a.palette(cx).Ink2,
										WhiteSpace:    core.WhiteSpaceNoWrap,
									}
								},
							},
						},
					},
					core.View{
						TestID:    "fleet-all-btn",
						Role:      core.RoleButton,
						LabelFunc: func() string { return a.tr().NavAgents },
						StyleFunc: func() core.Style {
							st := core.Style{Padding: core.Symmetric(2, 6), CornerRadius: 5, Cursor: core.CursorPointer}
							if allBtnHov.Get() {
								st.Background = a.palette(cx).AccentSoft
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { allBtnHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { allBtnHov.Set(false) },
						OnPress:      func(core.PressEvent) { a.SetActiveView(ViewAgents) },
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									conv, ok := a.currentConversation()
									if !ok {
										return ""
									}
									return fmt.Sprintf(a.tr().ViewAllAgentsFmt, 1+len(conv.Subagents))
								},
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Accent, WhiteSpace: core.WhiteSpaceNoWrap}
								},
							},
						},
					},
				},
			},
			// 2-Column Worker Tile Grid (up to 4 tiles: 2 rows x 2 cols)
			core.Dynamic(func(cx *core.Scope) core.Node {
				key := fleetKey.Get()
				if key == "" {
					return nil
				}
				parts := strings.SplitN(key, "|", 3)
				if len(parts) < 3 || parts[2] == "" {
					return core.Text{
						ContentFunc: func() string { return a.tr().NoActiveAgents },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3} },
					}
				}
				ids := strings.Split(parts[2], ",")
				rows := make([]core.Node, 0, 2)
				for i := 0; i < len(ids); i += 2 {
					pair := make([]core.Node, 0, 2)
					pair = append(pair, a.buildFlightWorkerTile(cx, ids[i]))
					if i+1 < len(ids) {
						pair = append(pair, a.buildFlightWorkerTile(cx, ids[i+1]))
					} else {
						pair = append(pair, core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}})
					}
					rows = append(rows, core.View{
						Style: core.Style{
							Direction: core.Row,
							Width:     core.Pct(100),
							Gap:       8,
						},
						Children: pair,
					})
				}
				return core.View{
					Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 8},
					Children: rows,
				}
			}),
		},
	}
}

func (a *App) buildFlightWorkerTile(cx *core.Scope, agID string) core.Node {
	hov := core.NewSignal(cx, false)
	agentOf := func() (model.ConversationSnapshot, model.AgentNode, bool) {
		conv, ok := a.currentConversation()
		if !ok {
			return model.ConversationSnapshot{}, model.AgentNode{}, false
		}
		ag, found := conv.FindAgent(agID)
		return conv, ag, found
	}

	return core.View{
		TestID: "ctx-row-" + agID,
		Role:   core.RoleButton,
		LabelFunc: func() string {
			_, ag, ok := agentOf()
			if !ok {
				return agID
			}
			return a.tr().AgentName(ag.ID, ag.Name)
		},
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			bd := pal.Divider
			if hov.Get() {
				bd = theme.WithAlpha(pal.Accent, 0.55)
			}
			return core.Style{
				Direction:    core.Column,
				FlexGrow:     1,
				FlexShrink:   core.Shrink(1),
				MinWidth:     core.Pt(0),
				Padding:      core.Symmetric(8, 11),
				CornerRadius: 6,
				Background:   pal.ShellBg,
				BorderWidth:  1,
				BorderColor:  bd,
				Gap:          5,
				Cursor:       core.CursorPointer,
			}
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress:      func(core.PressEvent) { a.FocusAgent(agID) },
		OnContextMenu: func(e core.ContextMenuEvent) {
			a.showAgentContextMenu(cx, agID, e.PagePosition)
		},
		Children: []core.Node{
			// Top: Status dot + Name + Cost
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
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
							Overflow:   core.Hidden,
							AlignItems: core.AlignCenter,
							Gap:        6,
						},
						Children: []core.Node{
							theme.StatusDot{
								Size: 6,
								Color: func() core.Color {
									pal := a.palette(cx)
									conv, ag, ok := agentOf()
									if !ok {
										return pal.DotIdle
									}
									isAct := ag.Active || (conv.Running && conv.ActiveAgentID == ag.ID)
									wt := a.settingsSig.Get().ContextWarnThreshold
									if isAct && wt > 0 && ag.ContextRatio >= wt {
										return pal.Danger
									}
									if isAct {
										return ModelAccentColor(pal, ag.ModelDisplay)
									}
									return pal.DotIdle
								},
								Breathing: func() bool {
									conv, ag, ok := agentOf()
									return ok && (ag.Active || (conv.Running && conv.ActiveAgentID == ag.ID))
								},
								Phase: a.breathingPhase,
							},
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									_, ag, ok := agentOf()
									if !ok {
										return agID
									}
									return a.tr().AgentName(ag.ID, ag.Name)
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   11.5,
										FontWeight: core.FontWeightSemibold,
										Color:      a.palette(cx).Ink1,
										FlexGrow:   1,
										FlexShrink: core.Shrink(1),
										MinWidth:   core.Pt(0),
									}
								},
							},
						},
					},
					core.Text{
						ContentFunc: func() string {
							_, ag, ok := agentOf()
							if !ok {
								return ""
							}
							if ag.Metrics.SessionCostUSD >= 100 {
								return theme.FormatUSD2(ag.Metrics.SessionCostUSD)
							}
							return theme.FormatUSD(ag.Metrics.SessionCostUSD)
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    11,
								FontWeight:  core.FontWeightSemibold,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink1,
								WhiteSpace:  core.WhiteSpaceNoWrap,
								FlexShrink:  core.NoShrink,
							}
						},
					},
				},
			},
			// Middle: 3px precision context bar
			core.Canvas{
				Style: core.Style{Width: core.Pct(100), Height: core.Pt(3)},
				Draw: func(d *core.Drawing, size core.Size) {
					conv, ag, ok := agentOf()
					if !ok || size.Width <= 0 || size.Height <= 0 {
						return
					}
					pal := a.palette(cx)
					w, h := float32(size.Width), float32(size.Height)
					d.SetFillColor(pal.Track)
					d.BeginPath().RoundRect(0, 0, w, h, h/2).Fill()
					r := float32(ag.ContextRatio)
					if r <= 0 {
						return
					}
					if r > 1 {
						r = 1
					}
					isAct := ag.Active || (conv.Running && conv.ActiveAgentID == ag.ID)
					wt := a.settingsSig.Get().ContextWarnThreshold
					col := ModelAccentColor(pal, ag.ModelDisplay)
					if isAct && wt > 0 && ag.ContextRatio >= wt {
						col = pal.Danger
					} else if !isAct {
						col = theme.WithAlpha(pal.Ink3, 0.5)
					}
					d.SetFillColor(col)
					d.BeginPath().RoundRect(0, 0, max(h, w*r), h, h/2).Fill()
				},
			},
			// Bottom: CTX % + token usage & TPS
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
							_, ag, ok := agentOf()
							if !ok {
								return ""
							}
							return fmt.Sprintf("CTX %.1f%% · %s/%s", ag.ContextRatio*100, theme.FormatCompactTokens(ag.ContextUsed), theme.FormatCompactTokens(ag.ContextLimit))
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    10,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink3,
								WhiteSpace:  core.WhiteSpaceNoWrap,
								FlexShrink:  core.Shrink(1),
								MinWidth:    core.Pt(0),
							}
						},
					},
					core.Text{
						ContentFunc: func() string {
							_, ag, ok := agentOf()
							if !ok || ag.Metrics.WeightedDecodeTPS <= 0 {
								return "—"
							}
							return fmt.Sprintf("%.0f t/s", ag.Metrics.WeightedDecodeTPS)
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    10,
								FontWeight:  core.FontWeightMedium,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink2,
								WhiteSpace:  core.WhiteSpaceNoWrap,
								FlexShrink:  core.NoShrink,
							}
						},
					},
				},
			},
		},
	}
}

// buildFlightLiveStreamCol renders the signature right-hand Live Stream Column of Concept A:
//   - Pinned top Real-Time Anomaly Radar banner (zero stale dead-worker false red alarms!)
//   - Real-time scrolling Live Request Stream (latest 18 requests, click any row -> Request Inspector Drawer)
func (a *App) buildFlightLiveStreamCol(cx *core.Scope) core.Node {
	anomalyKey := core.NewMemo(cx, func() string {
		conv, _, an, ok := a.currentAnalytics()
		if !ok {
			return ""
		}
		if len(an.Anomalies) == 0 {
			return conv.ID + "|ok"
		}
		parts := make([]string, len(an.Anomalies))
		for i, item := range an.Anomalies {
			parts[i] = fmt.Sprintf("%s:%s:%d:%s", item.Kind, item.AgentID, item.ReqSeq, item.MetricVal)
		}
		return conv.ID + "|" + strings.Join(parts, ";")
	})

	isFeedAnomaly := func(r model.RequestRecord) bool {
		promptTok := r.InputTokens + r.CacheReadTokens
		return (r.CacheHitRate < 0.50 && promptTok >= 10_000) || r.TTFT.Seconds() >= 10.0 || r.CostUSD >= 0.50
	}

	filterFeedReqs := func(reqs []model.RequestRecord) []model.RequestRecord {
		reqs = a.filterRequestsByModel(reqs)
		if a.feedFilterSig == nil || a.feedFilterSig.Get() != "anomaly" {
			return reqs
		}
		out := make([]model.RequestRecord, 0, 16)
		for _, r := range reqs {
			if isFeedAnomaly(r) {
				out = append(out, r)
			}
		}
		return out
	}

	feedKey := core.NewMemo(cx, func() string {
		conv, vm, ok := a.currentScopeView()
		if !ok {
			return ""
		}
		mode := "all"
		if a.feedFilterSig != nil {
			mode = a.feedFilterSig.Get()
		}
		reqs := filterFeedReqs(vm.requests)
		n := len(reqs)
		if n == 0 {
			return conv.ID + "|" + mode + "|empty"
		}
		lim := 18
		if n < lim {
			lim = n
		}
		seqs := make([]string, lim)
		for i := 0; i < lim; i++ {
			seqs[i] = fmt.Sprintf("%d", reqs[n-1-i].Seq)
		}
		return conv.ID + "|" + mode + "|" + strings.Join(seqs, ",")
	})

	feedPill := func(id, mode string, labelFn func() string) core.Node {
		hov := core.NewSignal(cx, false)
		isAct := func() bool { return a.feedFilterSig != nil && a.feedFilterSig.Get() == mode }
		return core.View{
			TestID:    id,
			Role:      core.RoleButton,
			Selected:  isAct,
			LabelFunc: labelFn,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				bg := core.Transparent
				if isAct() {
					if mode == "anomaly" {
						bg = pal.AmberSoft
					} else {
						bg = pal.CardActive
					}
				} else if hov.Get() {
					bg = pal.CardHover
				}
				return core.Style{
					Padding:      core.Symmetric(2, 6),
					CornerRadius: 4,
					Background:   bg,
					Cursor:       core.CursorPointer,
				}
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { a.feedFilterSig.Set(mode) },
			Children: []core.Node{
				core.Text{
					ContentFunc: labelFn,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink3
						w := core.FontWeightMedium
						if isAct() {
							w = core.FontWeightSemibold
							if mode == "anomaly" {
								col = pal.Amber
							} else {
								col = pal.Ink1
							}
						} else if hov.Get() {
							col = pal.Ink2
						}
						return core.Style{FontSize: 9.5, FontWeight: w, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
					},
				},
			},
		}
	}

	return core.View{
		TestID: "live-stream-col",
		StyleFunc: func() core.Style {
			sz := a.winSizeSig.Get()
			w := core.Points(308)
			if sz.Width > 0 && sz.Width < 980 {
				w = 264
			}
			return core.Style{
				Direction:  core.Column,
				Width:      core.Pt(w),
				FlexShrink: core.NoShrink,
				Height:     core.Pct(100),
				MinHeight:  core.Pt(0),
				Background: a.palette(cx).ShellBg,
			}
		},
		Children: []core.Node{
			// 1. Pinned Top Real-Time Anomaly Radar Strip
			core.View{
				TestID: "anomaly-radar",
				StyleFunc: func() core.Style {
					return core.Style{
						Direction:    core.Column,
						Width:        core.Pct(100),
						Borders:      core.Edges{Bottom: 1},
						BorderColors: core.EdgeColors{Bottom: a.palette(cx).Divider},
						FlexShrink:   core.NoShrink,
					}
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						_ = anomalyKey.Get()
						_, _, an, ok := a.currentAnalytics()
						if !ok || len(an.Anomalies) == 0 {
							return core.View{
								TestID: "anomaly-nominal",
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									return core.Style{
										Direction:      core.Row,
										Width:          core.Pct(100),
										Padding:        core.Symmetric(11, 14),
										Background:     theme.WithAlpha(pal.Green, 0.065),
										JustifyContent: core.JustifySpaceBetween,
										AlignItems:     core.AlignCenter,
										Gap:            6,
									}
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
										Children: []core.Node{
											core.View{
												StyleFunc: func() core.Style {
													return core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3, Background: a.palette(cx).Green, FlexShrink: core.NoShrink}
												},
											},
											core.Text{
												MaxLines:    1,
												ContentFunc: func() string { return a.tr().AnomalyAllNominal },
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 11, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Green}
												},
											},
										},
									},
									core.Text{
										ContentFunc: func() string {
											_, _, an2, ok2 := a.currentAnalytics()
											if ok2 && an2.HistWarnCount > 0 {
												return fmt.Sprintf("(%d %s)", an2.HistWarnCount, a.tr().FilterWarn)
											}
											return "0"
										},
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 10, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap, FlexShrink: core.NoShrink}
										},
									},
								},
							}
						}
						lim := 2
						if len(an.Anomalies) < lim {
							lim = len(an.Anomalies)
						}
						rows := make([]core.Node, 0, lim)
						for i := 0; i < lim; i++ {
							item := an.Anomalies[i]
							hov := core.NewSignal(cx, false)
							rows = append(rows, core.View{
								TestID: fmt.Sprintf("anomaly-row-%d", i),
								Role:   core.RoleButton,
								Label:  item.Title + " " + item.Detail,
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									baseCol := pal.Amber
									if item.Severity == AnomalyCritical {
										baseCol = pal.Danger
									} else if item.Severity == AnomalyInfo {
										baseCol = pal.Indigo
									}
									bg := theme.WithAlpha(baseCol, 0.08)
									if hov.Get() {
										bg = theme.WithAlpha(baseCol, 0.15)
									}
									return core.Style{
										Direction:      core.Row,
										Width:          core.Pct(100),
										Padding:        core.Symmetric(8, 14),
										Background:     bg,
										JustifyContent: core.JustifySpaceBetween,
										AlignItems:     core.AlignCenter,
										Gap:            8,
										Cursor:         core.CursorPointer,
									}
								},
								OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
								OnPress: func(core.PressEvent) {
									if item.ReqSeq > 0 {
										a.OpenInspector(item.ReqSeq)
									} else if item.AgentID != "" {
										a.FocusAgent(item.AgentID)
									}
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Direction: core.Row, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Overflow: core.Hidden, AlignItems: core.AlignCenter, Gap: 6},
										Children: []core.Node{
											core.View{
												StyleFunc: func() core.Style {
													pal := a.palette(cx)
													col := pal.Amber
													if item.Severity == AnomalyCritical {
														col = pal.Danger
													} else if item.Severity == AnomalyInfo {
														col = pal.Indigo
													}
													return core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3, Background: col, FlexShrink: core.NoShrink}
												},
											},
											core.Text{
												MaxLines: 1,
												Content:  item.Title + " · " + item.Detail,
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink1, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
												},
											},
										},
									},
									core.Text{
										Content: item.MetricVal,
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											col := pal.Amber
											if item.Severity == AnomalyCritical {
												col = pal.Danger
											}
											return core.Style{FontSize: 11, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums, Color: col, WhiteSpace: core.WhiteSpaceNoWrap, FlexShrink: core.NoShrink}
										},
									},
								},
							})
						}
						return core.View{
							Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 0},
							Children: rows,
						}
					}),
				},
			},
			// 2. Live Request Stream Header
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{
						Direction:      core.Row,
						Width:          core.Pct(100),
						Padding:        core.Symmetric(8, 14),
						JustifyContent: core.JustifySpaceBetween,
						AlignItems:     core.AlignCenter,
						Borders:        core.Edges{Bottom: 1},
						BorderColors:   core.EdgeColors{Bottom: a.palette(cx).Divider},
						FlexShrink:     core.NoShrink,
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
						Children: []core.Node{
							core.Text{
								Content: "LIVE STREAM",
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:      10,
										FontWeight:    core.FontWeightSemibold,
										LetterSpacing: 0.6,
										Color:         a.palette(cx).Ink3,
									}
								},
							},
							core.Text{
								ContentFunc: func() string {
									_, vm, ok := a.currentScopeView()
									if !ok {
										return ""
									}
									return fmt.Sprintf(a.tr().SwimlaneLaneReqFmt, len(vm.requests))
								},
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3}
								},
							},
						},
					},
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          2,
								Padding:      core.All(2),
								CornerRadius: 5,
								Background:   a.palette(cx).SidebarBg,
								BorderWidth:  1,
								BorderColor:  a.palette(cx).Divider,
							}
						},
						Children: []core.Node{
							feedPill("feed-filter-all", "all", func() string { return a.tr().FeedFilterAll }),
							feedPill("feed-filter-anomaly", "anomaly", func() string { return a.tr().FeedFilterAnomaly }),
						},
					},
				},
			},
			// 3. Scrollable Live Request Feed (latest 18 requests)
			core.Scroll{
				TestID: "live-feed-list",
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
					Width:      core.Pct(100),
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						_ = feedKey.Get()
						_, vm, ok := a.currentScopeView()
						if !ok {
							return nil
						}
						reqs := filterFeedReqs(vm.requests)
						if len(reqs) == 0 {
							msgFn := func() string { return a.tr().NoRequests }
							if a.feedFilterSig != nil && a.feedFilterSig.Get() == "anomaly" {
								msgFn = func() string { return a.tr().FeedNoAnomalies }
							}
							return core.Text{
								ContentFunc: msgFn,
								StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3, Padding: core.All(14)} },
							}
						}
						lim := 18
						if len(reqs) < lim {
							lim = len(reqs)
						}
						rows := make([]core.Node, 0, lim)
						for i := 0; i < lim; i++ {
							r := reqs[len(reqs)-1-i]
							rows = append(rows, a.buildFlightFeedRow(cx, r))
						}
						return core.View{
							Style:    core.Style{Direction: core.Column, Width: core.Pct(100)},
							Children: rows,
						}
					}),
				},
			},
		},
	}
}

func (a *App) buildFlightFeedRow(cx *core.Scope, r model.RequestRecord) core.Node {
	hov := core.NewSignal(cx, false)
	agName := a.tr().AgentName(r.AgentID, r.AgentName)
	lowCache := r.CacheHitRate < 0.50 && (r.InputTokens+r.CacheReadTokens) >= 10_000
	slowTTFT := r.TTFT.Seconds() >= 10.0
	isSelected := func() bool {
		if a.inspectorOpenSig != nil && a.inspectorOpenSig.Get() && a.inspectorReqSeqSig.Get() == r.Seq {
			return true
		}
		return a.pinnedReqSeqSig != nil && a.pinnedReqSeqSig.Get() == r.Seq
	}

	return core.View{
		TestID: fmt.Sprintf("feed-req-%d", r.Seq),
		Role:   core.RoleButton,
		Label:  fmt.Sprintf("#%d %s", r.Seq, agName),
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			sel := isSelected()
			st := core.Style{
				Direction:    core.Column,
				Width:        core.Pct(100),
				Padding:      core.Edges{Top: 9, Right: 14, Bottom: 9, Left: 14},
				Gap:          3,
				Borders:      core.Edges{Bottom: 1},
				BorderColors: core.EdgeColors{Bottom: pal.Divider},
				Cursor:       core.CursorPointer,
			}
			if sel {
				st.Background = theme.WithAlpha(pal.Accent, 0.085)
				st.Borders.Left = 2
				st.BorderColors.Left = pal.Accent
				st.Padding.Left = 12
			} else if hov.Get() {
				st.Background = pal.CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress:      func(core.PressEvent) { a.OpenInspector(r.Seq) },
		OnContextMenu: func(e core.ContextMenuEvent) {
			a.showRequestContextMenu(cx, r, e.PagePosition)
		},
		Children: []core.Node{
			// Row 1: #seq + Agent Name + right-aligned Decode TPS (colored by model)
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
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
							Overflow:   core.Hidden,
							AlignItems: core.AlignCenter,
							Gap:        5,
						},
						Children: []core.Node{
							core.Text{
								Content: fmt.Sprintf("#%d", r.Seq),
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10.5, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap, FlexShrink: core.NoShrink}
								},
							},
							core.Text{
								MaxLines: 1,
								Content:  agName,
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 11.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink1, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
								},
							},
						},
					},
					core.Text{
						Content: fmt.Sprintf("%.0f t/s", r.DecodeTPS),
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := ModelAccentColor(pal, r.ModelDisplay)
							if slowTTFT || lowCache {
								col = pal.Amber
							}
							return core.Style{
								FontSize:    11,
								FontWeight:  core.FontWeightSemibold,
								FontVariant: core.FontTabularNums,
								Color:       col,
								WhiteSpace:  core.WhiteSpaceNoWrap,
								FlexShrink:  core.NoShrink,
							}
						},
					},
				},
			},
			// Row 2: HIT % · TTFT + Cost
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
						Content:  fmt.Sprintf("HIT %s · TTFT %s", theme.FormatPct(r.CacheHitRate*100), theme.FormatSec(r.TTFT.Seconds())),
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := pal.Ink3
							if slowTTFT || lowCache {
								col = pal.Amber
							}
							return core.Style{FontSize: 10, FontVariant: core.FontTabularNums, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
						},
					},
					core.Text{
						Content: theme.FormatUSD(r.CostUSD),
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 10, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink2, WhiteSpace: core.WhiteSpaceNoWrap}
						},
					},
				},
			},
		},
	}
}
