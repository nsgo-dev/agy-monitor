package desktop

import (
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func (a *App) buildKPIGrid(cx *core.Scope) core.Node {
	type kpiDef struct {
		kind       MetricKind
		icon       *core.SVG
		title      func() string
		mainVal    func() string
		subLabel   func() string
		subVal     func() string
		subSrc     func() string
		accentCol  func() core.Color
		healthCol  func() core.Color
		sparkVals  func() []float64
	}

	shortSrc := func() string {
		_, vm, ok := a.currentScopeView()
		if !ok || !vm.isTreeView || vm.latestSource == "" {
			return ""
		}
		return "· " + theme.ShortName(a.tr().AgentName(vm.latestReq.AgentID, vm.latestSource), 12)
	}

	sparkSeries := func(kind MetricKind) []float64 {
		_ = a.snapRevSig.Get()
		_, vm, ok := a.currentScopeView()
		if !ok || len(vm.requests) < 2 {
			return nil
		}
		slice := tailRequests(vm.requests, 12)
		vals := make([]float64, len(slice))
		for i, r := range slice {
			vals[i] = metricValue(kind, r)
		}
		return vals
	}

	defs := []kpiDef{
		{
			kind: MetricCost,
			icon: theme.IconCost,
			title: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().KPITreeTurnCost, a.tr().KPINodeTurnCost)
			},
			mainVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				return theme.FormatUSD(a.springs.Value("turnCost", vm.metrics.TurnCostUSD))
			},
			subLabel: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().KPITreeSessionCost, a.tr().KPINodeSessionCost)
			},
			subVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				return theme.FormatUSD(a.springs.Value("sessionCost", vm.metrics.SessionCostUSD))
			},
			subSrc:    func() string { return "" },
			accentCol: func() core.Color { return a.palette(cx).Indigo },
			healthCol: func() core.Color { return a.palette(cx).Indigo },
			sparkVals: func() []float64 { return sparkSeries(MetricCost) },
		},
		{
			kind: MetricCache,
			icon: theme.IconCache,
			title: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().KPITreeCache, a.tr().KPINodeCache)
			},
			mainVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				fb := vm.latestReq.CacheHitRate * 100
				if vm.isTreeView {
					fb = vm.metrics.WeightedCacheHitRate * 100
				}
				return theme.FormatPct(a.springs.Value("cacheMain", fb))
			},
			subLabel: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().SubLatest, a.tr().SubTotal)
			},
			subVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				fb := vm.metrics.WeightedCacheHitRate * 100
				if vm.isTreeView {
					fb = vm.latestReq.CacheHitRate * 100
				}
				return theme.FormatPct(a.springs.Value("cacheSub", fb))
			},
			subSrc:    shortSrc,
			accentCol: func() core.Color { return a.palette(cx).Green },
			healthCol: func() core.Color {
				pal := a.palette(cx)
				_, vm, ok := a.currentScopeView()
				if !ok {
					return pal.Ink3
				}
				rate := vm.metrics.WeightedCacheHitRate
				if !vm.isTreeView {
					rate = vm.latestReq.CacheHitRate
				}
				if rate >= 0.80 {
					return pal.Green
				}
				if rate >= 0.45 {
					return pal.Accent
				}
				return pal.Amber
			},
			sparkVals: func() []float64 { return sparkSeries(MetricCache) },
		},
		{
			kind: MetricTTFT,
			icon: theme.IconClock,
			title: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().KPITreeTTFT, a.tr().KPINodeTTFT)
			},
			mainVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				fb := vm.latestReq.TTFT.Seconds()
				if vm.isTreeView {
					fb = vm.metrics.AvgTTFT.Seconds()
				}
				return theme.FormatSec(a.springs.Value("ttftMain", fb))
			},
			subLabel: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().SubLatest, a.tr().SubAvg)
			},
			subVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				fb := vm.metrics.AvgTTFT.Seconds()
				if vm.isTreeView {
					fb = vm.latestReq.TTFT.Seconds()
				}
				return theme.FormatSec(a.springs.Value("ttftSub", fb))
			},
			subSrc:    shortSrc,
			accentCol: func() core.Color { return a.palette(cx).Amber },
			healthCol: func() core.Color {
				pal := a.palette(cx)
				_, vm, ok := a.currentScopeView()
				if !ok {
					return pal.Ink3
				}
				sec := vm.metrics.AvgTTFT.Seconds()
				if !vm.isTreeView {
					sec = vm.latestReq.TTFT.Seconds()
				}
				if sec <= 1.5 {
					return pal.Green
				}
				if sec <= 4.0 {
					return pal.Amber
				}
				return pal.Danger
			},
			sparkVals: func() []float64 { return sparkSeries(MetricTTFT) },
		},
		{
			kind: MetricTPS,
			icon: theme.IconBolt,
			title: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().KPITreeTPS, a.tr().KPINodeTPS)
			},
			mainVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				fb := vm.latestReq.DecodeTPS
				if vm.isTreeView {
					fb = vm.metrics.WeightedDecodeTPS
				}
				return theme.FormatTPS(a.springs.Value("tpsMain", fb))
			},
			subLabel: func() string {
				_, vm, _ := a.currentScopeView()
				return ternary(vm.isTreeView, a.tr().SubLatest, a.tr().SubAvgTPS)
			},
			subVal: func() string {
				_ = a.animTickSig.Get()
				_, vm, _ := a.currentScopeView()
				if vm.isTreeView {
					return theme.FormatTPS(a.springs.Value("tpsSub", vm.latestReq.DecodeTPS))
				}
				return theme.FormatTPS(a.springs.Value("tpsSub", vm.metrics.WeightedDecodeTPS)) + " t/s"
			},
			subSrc:    shortSrc,
			accentCol: func() core.Color { return a.palette(cx).Accent },
			healthCol: func() core.Color { return a.palette(cx).Accent },
			sparkVals: func() []float64 { return sparkSeries(MetricTPS) },
		},
	}

	tiles := make([]core.Node, 0, len(defs))
	for _, d := range defs {
		def := d
		tiles = append(tiles, theme.GlassCard{
			Palette: func() theme.Palette { return a.palette(cx) },
			Options: theme.CardOptions{
				TestID:      "kpi-" + string(def.kind),
				LabelFunc:   def.title,
				Radius:      20,
				Selected:    func() bool { return a.metricSig.Get() == def.kind },
				Interactive: true,
				OnPress:     func() { a.SelectMetric(def.kind) },
				StyleFunc: func() core.Style {
					lm := a.layoutMetrics(cx)
					return core.Style{
						Padding: core.Edges{Top: lm.kpiPadY - 2, Right: lm.kpiPadX, Bottom: lm.kpiPadY - 4, Left: lm.kpiPadX},
						Gap:     6 + 2*lm.scale,
					}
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
							MaxLines:    1,
							ContentFunc: def.title,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:   11.5,
									FontWeight: core.FontWeightMedium,
									Color:      a.palette(cx).Ink2,
									FlexShrink: core.Shrink(1),
									MinWidth:   core.Pt(0),
								}
							},
						},
						core.Icon{
							SVG: def.icon,
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								col := pal.Ink3
								if a.metricSig.Get() == def.kind {
									col = def.accentCol()
								}
								return core.Style{
									Width:      core.Pt(13.5),
									Height:     core.Pt(13.5),
									Color:      col,
									FlexShrink: core.NoShrink,
								}
							},
						},
					},
				},
				core.View{
					Style: core.Style{
						Direction:  core.Column,
						Gap:        2,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
					},
					Children: []core.Node{
						core.Text{
							MaxLines:    1,
							ContentFunc: def.mainVal,
							StyleFunc: func() core.Style {
								lm := a.layoutMetrics(cx)
								return core.Style{
									FontSize:      lm.kpiValueSize,
									FontWeight:    core.FontWeightSemibold,
									LetterSpacing: -0.4,
									FontVariant:   core.FontTabularNums,
									Color:         a.palette(cx).Ink1,
								}
							},
						},
						core.View{
							Style: core.Style{
								Direction:  core.Row,
								Gap:        3,
								AlignItems: core.AlignBaseline,
								FlexShrink: core.Shrink(1),
								MinWidth:   core.Pt(0),
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: def.subLabel,
									StyleFunc: func() core.Style {
										return core.Style{
											FontSize:   11,
											Color:      a.palette(cx).Ink2,
											WhiteSpace: core.WhiteSpaceNoWrap,
										}
									},
								},
								core.Text{
									ContentFunc: def.subVal,
									StyleFunc: func() core.Style {
										return core.Style{
											FontSize:    11,
											FontWeight:  core.FontWeightMedium,
											FontVariant: core.FontTabularNums,
											Color:       a.palette(cx).Ink1,
											WhiteSpace:  core.WhiteSpaceNoWrap,
										}
									},
								},
								core.Show{
									When: func() bool { return def.subSrc() != "" },
									Then: func(cx *core.Scope) core.Node {
										return core.Text{
											MaxLines:    1,
											ContentFunc: def.subSrc,
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   10,
													Color:      a.palette(cx).Ink3,
													FlexShrink: core.Shrink(1),
													MinWidth:   core.Pt(0),
												}
											},
										}
									},
								},
							},
						},
					},
				},
				// Whisper-light architectural Mini Sparkline; vibrant accent + dot only when selected.
				theme.MiniSparkline{
					TestID:  "spark-" + string(def.kind),
					Values:  def.sparkVals,
					ShowDot: func() bool { return a.metricSig.Get() == def.kind },
					Color: func() core.Color {
						if a.metricSig.Get() == def.kind {
							return def.accentCol()
						}
						if a.palette(cx).Dark {
							return theme.RGBA8(148, 163, 184, 0.24)
						}
						return theme.RGBA8(100, 116, 139, 0.26)
					},
					Height: 14,
				},
			},
		})
	}

	return core.View{
		TestID: "kpi-grid",
		StyleFunc: func() core.Style {
			lm := a.layoutMetrics(cx)
			return core.Style{
				Display:             core.DisplayGrid,
				GridTemplateColumns: "repeat(4, minmax(0, 1fr))",
				Gap:                 lm.sectionGap,
				FlexShrink:          core.NoShrink,
			}
		},
		Children: tiles,
	}
}

func ternary(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
