package desktop

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

func (a *App) filterRequestsByModel(reqs []model.RequestRecord) []model.RequestRecord {
	if a.modelFilterSig == nil {
		return reqs
	}
	mf := strings.TrimSpace(a.modelFilterSig.Get())
	if mf == "" {
		return reqs
	}
	out := make([]model.RequestRecord, 0, len(reqs))
	for _, r := range reqs {
		name := strings.TrimSpace(r.ModelDisplay)
		if name == "" {
			name = strings.TrimSpace(r.ModelSlug)
		}
		if name == mf {
			out = append(out, r)
		}
	}
	return out
}

func (a *App) curveWindowSlice(reqs []model.RequestRecord) []model.RequestRecord {
	reqs = a.filterRequestsByModel(reqs)
	depth := chartWindowLen
	if a.curveDepthSig != nil {
		depth = a.curveDepthSig.Get()
	}
	if depth <= 0 {
		return tailRequests(reqs, 120)
	}
	return tailRequests(reqs, depth)
}

func (a *App) isChartZoomed() bool {
	if a.zoomStartSeqSig == nil || a.zoomEndSeqSig == nil {
		return false
	}
	s, e := a.zoomStartSeqSig.Get(), a.zoomEndSeqSig.Get()
	return s > 0 && e >= s
}

func (a *App) resetChartZoom() {
	if a.zoomStartSeqSig != nil {
		a.zoomStartSeqSig.Set(0)
	}
	if a.zoomEndSeqSig != nil {
		a.zoomEndSeqSig.Set(0)
	}
	if a.brushDraggingSig != nil {
		a.brushDraggingSig.Set(false)
	}
}

func (a *App) visibleChartRequests(reqs []model.RequestRecord) []model.RequestRecord {
	slice := a.curveWindowSlice(reqs)
	if !a.isChartZoomed() || len(slice) < 2 {
		return slice
	}
	s, e := a.zoomStartSeqSig.Get(), a.zoomEndSeqSig.Get()
	out := make([]model.RequestRecord, 0, len(slice))
	for _, r := range slice {
		if r.Seq >= s && r.Seq <= e {
			out = append(out, r)
		}
	}
	if len(out) >= 2 {
		return out
	}
	return slice
}

func (a *App) metricStrokeColor(pal theme.Palette, metric MetricKind) core.Color {
	switch metric {
	case MetricTTFT:
		return pal.Amber
	case MetricCache:
		return pal.Green
	case MetricCost:
		return pal.Indigo
	default:
		return pal.Accent
	}
}

func overlayMetricFor(m MetricKind) MetricKind {
	switch m {
	case MetricTPS:
		return MetricTTFT
	case MetricTTFT:
		return MetricTPS
	case MetricCost:
		return MetricCache
	default:
		return MetricCost
	}
}

func (a *App) metricShortLabel(m MetricKind) string {
	tr := a.tr()
	switch m {
	case MetricCost:
		return tr.ColCost
	case MetricCache:
		return tr.ColCacheHit
	case MetricTTFT:
		return "TTFT"
	default:
		return tr.ColDecodeTPS
	}
}

func formatMetricShort(m MetricKind, r model.RequestRecord) string {
	switch m {
	case MetricCost:
		return theme.FormatUSD(r.CostUSD)
	case MetricCache:
		return theme.FormatPct(r.CacheHitRate * 100)
	case MetricTTFT:
		return theme.FormatSec(r.TTFT.Seconds())
	default:
		return theme.FormatTPS(r.DecodeTPS) + " t/s"
	}
}

func (a *App) showRequestContextMenu(cx *core.Scope, req model.RequestRecord, at core.Point) {
	tr := a.tr()
	items := []nsgodesktop.MenuItem{
		{
			Label: tr.CtxMenuInspectReq,
			OnSelect: func() {
				a.OpenInspector(req.Seq)
			},
		},
		{
			Label: tr.CtxMenuPinInCurve,
			OnSelect: func() {
				a.SetReqView(ReqViewCurve)
				a.pinnedReqSeqSig.Set(req.Seq)
				a.syncTargetsAndKick(false)
			},
		},
		{
			Label: tr.CtxMenuCopyReq,
			OnSelect: func() {
				a.copyRequestReport(cx, req)
			},
		},
	}
	if req.AgentID != "" {
		agID := req.AgentID
		items = append(items, nsgodesktop.MenuItem{Separator: true}, nsgodesktop.MenuItem{
			Label: tr.CtxMenuFocusAgent,
			OnSelect: func() {
				a.FocusAgent(agID)
			},
		})
	}
	nsgodesktop.PopupMenu(cx, items, at, nil)
}

func (a *App) buildTelemetryCard(cx *core.Scope) core.Node {
	return core.View{
		TestID: "telemetry-card",
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			return core.Style{
				Direction:  core.Column,
				Width:      core.Pct(100),
				Background: pal.ShellBg,
				Padding:    core.Edges{Top: 14, Right: 20, Bottom: 12, Left: 20},
				Gap:        8,
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinHeight:  core.Pt(160),
			}
		},
		Children: []core.Node{
			// Card Header: dynamic metric heading + inline model filter chips + Curve | List | Lanes.
			core.View{
				TestID: "telemetry-hdr",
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
							AlignItems: core.AlignCenter,
							Gap:        8,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
						},
						Children: []core.Node{
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									return metricTitle(a.tr(), a.metricSig.Get())
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   12,
										FontWeight: core.FontWeightSemibold,
										Color:      a.palette(cx).Ink1,
									}
								},
							},
							core.Show{
								When: func() bool {
									return a.modelFilterSig != nil && a.modelFilterSig.Get() != ""
								},
								Then: func(cx *core.Scope) core.Node {
									return theme.FloatingPill{
										TestID:  "curve-model-filter-pill",
										Palette: func() theme.Palette { return a.palette(cx) },
										DotColor: func() core.Color {
											return ModelAccentColor(a.palette(cx), a.modelFilterSig.Get())
										},
										ContentFunc: func() string {
											return theme.ShortName(a.modelFilterSig.Get(), 18) + " ×"
										},
										LabelFunc: func() string { return a.tr().AllModelsFilter },
										OnPress: func() {
											a.FilterByModel("")
										},
									}
								},
							},
							core.Show{
								When: func() bool {
									return a.reqViewSig.Get() == ReqViewCurve && a.isChartZoomed()
								},
								Then: func(cx *core.Scope) core.Node {
									return theme.FloatingPill{
										TestID:   "curve-zoom-reset",
										Palette:  func() theme.Palette { return a.palette(cx) },
										DotColor: func() core.Color { return a.palette(cx).Indigo },
										ContentFunc: func() string {
											return fmt.Sprintf(a.tr().CurveZoomRangeFmt, a.zoomStartSeqSig.Get(), a.zoomEndSeqSig.Get()) + " · " + a.tr().CurveZoomReset
										},
										LabelFunc: func() string { return a.tr().CurveZoomReset },
										OnPress: func() {
											a.resetChartZoom()
											a.syncTargetsAndKick(false)
										},
									}
								},
							},
							core.Show{
								When: func() bool {
									return a.reqViewSig.Get() == ReqViewCurve && a.pinnedReqSeqSig.Get() > 0 && !a.isChartZoomed()
								},
								Then: func(cx *core.Scope) core.Node {
									return theme.FloatingPill{
										TestID:      "curve-unpin-pill",
										Palette:     func() theme.Palette { return a.palette(cx) },
										DotColor:    func() core.Color { return a.palette(cx).Accent },
										ContentFunc: func() string { return a.tr().PinnedLive },
										LabelFunc:   func() string { return a.tr().PinnedLive },
										OnPress: func() {
											a.pinnedReqSeqSig.Set(0)
											a.hoverChartIdxSig.Set(-1)
											a.morpher.ClearCrosshair()
											a.syncTargetsAndKick(false)
										},
									}
								},
							},
						},
					},
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        6,
							FlexShrink: core.NoShrink,
						},
						Children: []core.Node{
							// Dual-metric overlay toggle (Curve view only).
							core.Show{
								When: func() bool { return a.reqViewSig.Get() == ReqViewCurve },
								Then: func(cx *core.Scope) core.Node {
									ovHov := core.NewSignal(cx, false)
									return core.View{
										TestID:    "curve-overlay-btn",
										Role:      core.RoleButton,
										Selected:  a.curveOverlaySig.Get,
										LabelFunc: func() string { return a.tr().CurveOverlay },
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											on := a.curveOverlaySig.Get()
											st := core.Style{
												Direction:    core.Row,
												AlignItems:   core.AlignCenter,
												Gap:          4,
												Padding:      core.Symmetric(3, 7),
												CornerRadius: 999,
												Cursor:       core.CursorPointer,
											}
											if on {
												st.Background = pal.AccentSoft
											} else if ovHov.Get() {
												st.Background = pal.SegBg
											}
											return st
										},
										OnMouseEnter: func(core.MouseEvent) { ovHov.Set(true) },
										OnMouseLeave: func(core.MouseEvent) { ovHov.Set(false) },
										OnPress: func(core.PressEvent) {
											a.curveOverlaySig.Update(func(v bool) bool { return !v })
										},
										Children: []core.Node{
											core.Icon{
												SVG: theme.IconLayers,
												StyleFunc: func() core.Style {
													pal := a.palette(cx)
													col := pal.Ink3
													if a.curveOverlaySig.Get() {
														col = pal.Accent
													}
													return core.Style{Width: core.Pt(11), Height: core.Pt(11), Color: col}
												},
											},
											core.Text{
												ContentFunc: func() string { return a.tr().CurveOverlay },
												StyleFunc: func() core.Style {
													pal := a.palette(cx)
													col := pal.Ink2
													if a.curveOverlaySig.Get() {
														col = pal.Accent
													}
													return core.Style{FontSize: 10, FontWeight: core.FontWeightMedium, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
												},
											},
										},
									}
								},
							},
							// Curve/Swimlane window depth selector (18 / 50 / All) OR Request list sort selector.
							core.Show{
								When: func() bool { return a.reqViewSig.Get() != ReqViewList },
								Then: func(cx *core.Scope) core.Node {
									depthPill := func(id string, d int, lbl func() string) core.Node {
										hov := core.NewSignal(cx, false)
										active := func() bool { return a.curveDepthSig.Get() == d }
										return core.View{
											TestID:    id,
											Role:      core.RoleButton,
											Selected:  active,
											LabelFunc: lbl,
											StyleFunc: func() core.Style {
												pal := a.palette(cx)
												st := core.Style{
													Padding:      core.Symmetric(3, 7),
													CornerRadius: 999,
													Cursor:       core.CursorPointer,
												}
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
											OnPress: func(core.PressEvent) {
												a.curveDepthSig.Set(d)
												a.resetChartZoom()
												a.hoverChartIdxSig.Set(-1)
												a.pinnedReqSeqSig.Set(0)
												a.morpher.ClearCrosshair()
												a.syncTargetsAndKick(false)
											},
											Children: []core.Node{
												core.Text{
													ContentFunc: lbl,
													StyleFunc: func() core.Style {
														pal := a.palette(cx)
														col := pal.Ink3
														if active() || hov.Get() {
															col = pal.Ink1
														}
														return core.Style{FontSize: 10, FontWeight: core.FontWeightMedium, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
													},
												},
											},
										}
									}
									return core.View{
										TestID: "curve-depth-bar",
										StyleFunc: func() core.Style {
											return core.Style{
												Direction:    core.Row,
												AlignItems:   core.AlignCenter,
												Gap:          1,
												Padding:      core.All(2),
												CornerRadius: 999,
												Background:   a.palette(cx).SegBg,
											}
										},
										Children: []core.Node{
											depthPill("depth-18", 18, func() string { return a.tr().Depth18 }),
											depthPill("depth-50", 50, func() string { return a.tr().Depth50 }),
											depthPill("depth-all", 0, func() string { return a.tr().DepthAll }),
										},
									}
								},
								Else: func(cx *core.Scope) core.Node {
									sortPill := func(id, mode string, lbl func() string) core.Node {
										hov := core.NewSignal(cx, false)
										active := func() bool { return a.reqSortSig.Get() == mode }
										return core.View{
											TestID:    id,
											Role:      core.RoleButton,
											Selected:  active,
											LabelFunc: lbl,
											StyleFunc: func() core.Style {
												pal := a.palette(cx)
												st := core.Style{
													Padding:      core.Symmetric(3, 7),
													CornerRadius: 999,
													Cursor:       core.CursorPointer,
												}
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
											OnPress:      func(core.PressEvent) { a.reqSortSig.Set(mode) },
											Children: []core.Node{
												core.Text{
													ContentFunc: lbl,
													StyleFunc: func() core.Style {
														pal := a.palette(cx)
														col := pal.Ink3
														if active() || hov.Get() {
															col = pal.Ink1
														}
														return core.Style{FontSize: 10, FontWeight: core.FontWeightMedium, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
													},
												},
											},
										}
									}
									return core.View{
										TestID: "req-sort-bar",
										StyleFunc: func() core.Style {
											return core.Style{
												Direction:    core.Row,
												AlignItems:   core.AlignCenter,
												Gap:          1,
												Padding:      core.All(2),
												CornerRadius: 999,
												Background:   a.palette(cx).SegBg,
											}
										},
										Children: []core.Node{
											sortPill("req-sort-latest", "latest", func() string { return a.tr().ReqSortLatest }),
											sortPill("req-sort-cost", "cost", func() string { return a.tr().ReqSortCost }),
											sortPill("req-sort-slow", "slow", func() string { return a.tr().ReqSortSlow }),
											sortPill("req-sort-lowcache", "lowcache", func() string { return a.tr().ReqSortLowCache }),
										},
									}
								},
							},
							theme.SegmentedPill{
								TestID:     "req-view-seg",
								ItemIDPref: "req-view",
								Palette:    func() theme.Palette { return a.palette(cx) },
								Count:      3,
								Width:      148,
								Height:     26,
								FontSize:   11,
								PaddingX:   6,
								Labels: func() []string {
									tr := a.tr()
									return []string{tr.ViewCurve, tr.ViewList, tr.ViewSwimlane}
								},
								Selected: func() int { return int(a.reqViewSig.Get()) },
								OnSelect: func(idx int) { a.SetReqView(ReqViewMode(idx)) },
							},
						},
					},
				},
			},
			a.buildFlightModelChips(cx),
			core.Show{
				When: func() bool { return a.reqViewSig.Get() == ReqViewCurve },
				Then: func(cx *core.Scope) core.Node { return a.buildCurvePane(cx) },
				Else: func(cx *core.Scope) core.Node {
					return core.Show{
						When: func() bool { return a.reqViewSig.Get() == ReqViewList },
						Then: func(cx *core.Scope) core.Node { return a.buildRequestListPane(cx) },
						Else: func(cx *core.Scope) core.Node { return a.buildSwimlaneView(cx) },
					}
				},
			},
		},
	}
}

func (a *App) inspectedRequest(reqs []model.RequestRecord) (req model.RequestRecord, idx int, slice []model.RequestRecord) {
	slice = a.visibleChartRequests(reqs)
	if len(slice) == 0 {
		return model.RequestRecord{}, -1, slice
	}
	if hov := a.hoverChartIdxSig.Get(); hov >= 0 && hov < len(slice) {
		return slice[hov], hov, slice
	}
	if pin := a.pinnedReqSeqSig.Get(); pin > 0 {
		for i, r := range slice {
			if r.Seq == pin {
				return r, i, slice
			}
		}
	}
	lastIdx := len(slice) - 1
	return slice[lastIdx], lastIdx, slice
}

func (a *App) stepInspect(reqs []model.RequestRecord, delta int) {
	_, idx, slice := a.inspectedRequest(reqs)
	if len(slice) == 0 || idx < 0 {
		return
	}
	next := idx + delta
	if next < 0 {
		next = 0
	}
	if next >= len(slice) {
		next = len(slice) - 1
	}
	if next == len(slice)-1 {
		a.pinnedReqSeqSig.Set(0)
	} else {
		a.pinnedReqSeqSig.Set(slice[next].Seq)
	}
	a.syncTargetsAndKick(false)
}

func (a *App) buildCurvePane(cx *core.Scope) core.Node {
	plotW := core.NewSignal(cx, core.Points(0))

	updateHoverFromX := func(px float32) {
		_, vm, ok := a.currentScopeView()
		if !ok {
			return
		}
		slice := a.visibleChartRequests(vm.requests)
		n := len(slice)
		if n == 0 {
			return
		}
		const padL = float32(10)
		const padR = float32(44)
		innerW := float32(plotW.Get()) - padL - padR
		if innerW <= 0 {
			return
		}
		frac := (px - padL) / innerW
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		xs := make([]float32, n)
		for i := 0; i < n; i++ {
			if n == 1 {
				xs[i] = 0.5
			} else {
				xs[i] = float32(i) / float32(n-1)
			}
		}
		nearest := theme.NearestX(xs, frac)
		if nearest >= 0 && nearest < n {
			if a.hoverChartIdxSig.Get() != nearest {
				a.hoverChartIdxSig.Set(nearest)
				a.morpher.SetCrosshairTarget(float64(xs[nearest]), cx.Env().ReduceMotion())
				a.kickAnimLoop()
			}
		}
	}

	return core.View{
		TestID: "pane-curve",
		Style: core.Style{
			Direction:      core.Column,
			FlexGrow:       1,
			FlexShrink:     core.Shrink(1),
			MinHeight:      core.Pt(0),
			JustifyContent: core.JustifySpaceBetween,
			Gap:            6,
		},
		Children: []core.Node{
			// 60fps Morphing Curve Canvas with Brush-Zoom + Dual-Metric Overlay + Cursor Tooltip.
			core.View{
				TestID:    "morph-chart-box",
				LabelFunc: func() string { return metricTitle(a.tr(), a.metricSig.Get()) },
				Style: core.Style{
					Width:          core.Pct(100),
					FlexGrow:       1,
					FlexShrink:     core.Shrink(1),
					MinHeight:      core.Pt(46),
					Cursor:         core.CursorCrosshair,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				OnLayout: func(b core.Bounds) {
					plotW.Set(b.Size.Width)
				},
				OnMouseEnter: func(e core.MouseEvent) {
					updateHoverFromX(float32(e.Position.X))
				},
				OnMouseDown: func(e core.MouseButtonEvent) {
					if e.Clicks >= 2 && a.isChartZoomed() {
						a.resetChartZoom()
						a.syncTargetsAndKick(false)
						return
					}
					px := float32(e.Position.X)
					a.brushStartXSig.Set(px)
					a.brushEndXSig.Set(px)
					a.brushDraggingSig.Set(true)
				},
				OnMouseMove: func(e core.MouseEvent) {
					px := float32(e.Position.X)
					if a.brushDraggingSig.Get() {
						a.brushEndXSig.Set(px)
						return
					}
					updateHoverFromX(px)
				},
				OnMouseUp: func(e core.MouseButtonEvent) {
					if !a.brushDraggingSig.Get() {
						return
					}
					a.brushDraggingSig.Set(false)
					x1 := a.brushStartXSig.Get()
					x2 := float32(e.Position.X)
					if x1 > x2 {
						x1, x2 = x2, x1
					}
					if x2-x1 >= 18 {
						_, vm, ok := a.currentScopeView()
						if ok {
							slice := a.visibleChartRequests(vm.requests)
							n := len(slice)
							innerW := float32(plotW.Get()) - 54
							if n >= 3 && innerW > 10 {
								f1 := (x1 - 10) / innerW
								f2 := (x2 - 10) / innerW
								if f1 < 0 {
									f1 = 0
								}
								if f2 > 1 {
									f2 = 1
								}
								i1 := int(math.Round(float64(f1) * float64(n-1)))
								i2 := int(math.Round(float64(f2) * float64(n-1)))
								if i1 < 0 {
									i1 = 0
								}
								if i2 >= n {
									i2 = n - 1
								}
								if i2-i1 >= 1 {
									a.zoomStartSeqSig.Set(slice[i1].Seq)
									a.zoomEndSeqSig.Set(slice[i2].Seq)
									a.hoverChartIdxSig.Set(-1)
									a.syncTargetsAndKick(false)
									return
								}
							}
						}
					}
				},
				OnMouseLeave: func(core.MouseEvent) {
					if a.brushDraggingSig.Get() {
						a.brushDraggingSig.Set(false)
					}
					if a.hoverChartIdxSig.Get() != -1 {
						a.hoverChartIdxSig.Set(-1)
						a.syncTargetsAndKick(false)
					}
				},
				OnPress: func(e core.PressEvent) {
					_, vm, ok := a.currentScopeView()
					if !ok {
						return
					}
					slice := a.visibleChartRequests(vm.requests)
					hov := a.hoverChartIdxSig.Get()
					if hov >= 0 && hov < len(slice) {
						a.pinnedReqSeqSig.Set(slice[hov].Seq)
						a.syncTargetsAndKick(false)
					}
				},
				Children: []core.Node{
					core.Show{
						When: func() bool {
							_, vm, ok := a.currentScopeView()
							return ok && len(vm.requests) > 0
						},
						Then: func(cx *core.Scope) core.Node {
							return core.Canvas{
								Style: core.Style{
									Width:         core.Pct(100),
									Height:        core.Pct(100),
									PointerEvents: core.PointerEventsNone,
								},
								Draw: func(d *core.Drawing, size core.Size) {
									_ = a.animTickSig.Get()
									_ = a.snapRevSig.Get()
									overlayOn := a.curveOverlaySig.Get()
									brushing := a.brushDraggingSig.Get()
									brushX1 := a.brushStartXSig.Get()
									brushX2 := a.brushEndXSig.Get()
									_, vm, ok := a.currentScopeView()
									if !ok {
										return
									}
									slice := a.visibleChartRequests(vm.requests)
									n := len(slice)
									if n == 0 {
										return
									}
									const padL = float32(10)
									const padR = float32(44)
									const padT = float32(14)
									const padB = float32(12)
									inner := theme.ChartRect{
										X: padL,
										Y: padT,
										W: float32(size.Width) - padL - padR,
										H: float32(size.Height) - padT - padB,
									}
									if inner.W <= 4 || inner.H <= 4 {
										return
									}

									xs := make([]float32, n)
									for i := 0; i < n; i++ {
										if n == 1 {
											xs[i] = 0.5
										} else {
											xs[i] = float32(i) / float32(n-1)
										}
									}
									metric := a.metricSig.Get()
									var drawYs []float32
									var meanNorm float32
									vals := make([]float64, n)
									var sumV float64
									for i, r := range slice {
										vals[i] = metricValue(metric, r)
										sumV += vals[i]
									}
									meanV := sumV / float64(n)
									var ceiling float64
									if metric == MetricCache {
										ceiling = 100
									} else {
										_, ceiling = robustChartScale(vals)
									}
									if ceiling <= 0 {
										ceiling = 1
									}
									meanNorm = float32(meanV / ceiling)
									if meanNorm > 0.98 {
										meanNorm = 0.98
									} else if meanNorm < 0.02 {
										meanNorm = 0.02
									}

									if n <= chartWindowLen && a.curveDepthSig.Get() == chartWindowLen && !a.isChartZoomed() {
										drawYs = a.morpher.Tail(a.chartYs[:0], n)
									} else {
										drawYs = make([]float32, n)
										scaled := vals
										if metric != MetricCache {
											scaled, ceiling = robustChartScale(vals)
											if ceiling <= 0 {
												ceiling = 1
											}
										}
										for i, v := range scaled {
											ny := float32(v / ceiling)
											if ny < 0 {
												ny = 0
											} else if ny > 1 {
												ny = 1
											}
											drawYs[i] = ny
										}
									}
									_, activeIdx, _ := a.inspectedRequest(vm.requests)
									crossFrac, hasCross := a.morpher.CrosshairFrac()

									pal := a.palette(cx)
									strokeCol := a.metricStrokeColor(pal, metric)
									fillTop := theme.WithAlpha(strokeCol, 0.13)
									haloCol := theme.WithAlpha(strokeCol, 0.14)

									crossCol := theme.RGBA8(15, 23, 42, 0.14)
									dotRing := core.RGB(0xFFFFFF)
									if pal.Dark {
										crossCol = theme.RGBA8(255, 255, 255, 0.20)
										dotRing = core.RGB(0x161A23)
									}

									// Subtle horizontal reference guides + whisper-quiet mean benchmark line.
									theme.DrawChartGuides(d, inner, pal)
									if n >= 3 {
										meanY := theme.ChartY(inner, meanNorm)
										d.SetStrokeColor(theme.WithAlpha(strokeCol, 0.22))
										d.SetLineWidth(1)
										d.SetLineDash(4, 4)
										d.BeginPath().MoveTo(inner.X, meanY).LineTo(inner.X+inner.W, meanY).Stroke()
										d.SetLineDash()
									}

									// Optional dual-metric dashed overlay curve (e.g. TPS + TTFT, Cost + Cache).
									if overlayOn && n >= 2 {
										secMetric := overlayMetricFor(metric)
										secCol := a.metricStrokeColor(pal, secMetric)
										secVals := make([]float64, n)
										for i, r := range slice {
											secVals[i] = metricValue(secMetric, r)
										}
										secCeil := 100.0
										secScaled := secVals
										if secMetric != MetricCache {
											secScaled, secCeil = robustChartScale(secVals)
											if secCeil <= 0 {
												secCeil = 1
											}
										}
										secYs := make([]float32, n)
										for i, v := range secScaled {
											ny := float32(v / secCeil)
											if ny < 0 {
												ny = 0
											} else if ny > 1 {
												ny = 1
											}
											secYs[i] = ny
										}
										d.SetStrokeColor(theme.WithAlpha(secCol, 0.72))
										d.SetLineWidth(1.6)
										d.SetLineDash(4, 3)
										d.SetLineCap(core.CapRound)
										d.SetLineJoin(core.JoinRound)
										d.BeginPath()
										theme.TraceMonotoneLine(d, inner, xs, secYs)
										d.Stroke()
										d.SetLineDash()
									}

									// Soft area wash + smooth monotone curve.
									if n >= 2 {
										d.SetFillGradient(core.CanvasLinear(0, inner.Y, 0, inner.Y+inner.H,
											core.GradientStop{Offset: 0, Color: fillTop},
											core.GradientStop{Offset: 1, Color: theme.WithAlpha(strokeCol, 0)},
										))
										d.BeginPath()
										theme.TraceMonotoneArea(d, inner, xs, drawYs)
										d.Fill()

										d.SetStrokeColor(strokeCol)
										d.SetLineWidth(1.9)
										d.SetLineCap(core.CapRound)
										d.SetLineJoin(core.JoinRound)
										d.BeginPath()
										theme.TraceMonotoneLine(d, inner, xs, drawYs)
										d.Stroke()

										// When multiple models are mixed on the same curve (no model filter active),
										// draw subtle model-colored points so Flash/Pro/Claude peaks are immediately distinct.
										if a.modelFilterSig.Get() == "" && n <= 40 {
											firstModel := ""
											multiModel := false
											for _, r := range slice {
												m := strings.TrimSpace(r.ModelDisplay)
												if m == "" {
													m = r.ModelSlug
												}
												if firstModel == "" {
													firstModel = m
												} else if m != firstModel {
													multiModel = true
													break
												}
											}
											if multiModel {
												for i := 0; i < n; i++ {
													if i == activeIdx {
														continue
													}
													m := strings.TrimSpace(slice[i].ModelDisplay)
													if m == "" {
														m = slice[i].ModelSlug
													}
													px := theme.ChartX(inner, xs[i])
													py := theme.ChartY(inner, drawYs[i])
													d.SetFillColor(dotRing)
													d.BeginPath().Ellipse(px, py, 3.6, 3.6).Fill()
													d.SetFillColor(ModelAccentColor(pal, m))
													d.BeginPath().Ellipse(px, py, 2.4, 2.4).Fill()
												}
											}
										}
									}

									// Active brush-zoom glass selection rectangle.
									if brushing && math.Abs(float64(brushX2-brushX1)) >= 6 {
										lx, rx := brushX1, brushX2
										if lx > rx {
											lx, rx = rx, lx
										}
										if lx < inner.X {
											lx = inner.X
										}
										if rx > inner.X+inner.W {
											rx = inner.X + inner.W
										}
										if rx > lx+2 {
											d.SetFillColor(theme.WithAlpha(pal.Accent, 0.14))
											d.BeginPath().RoundRect(lx, inner.Y-2, rx-lx, inner.H+4, 6).Fill()
											d.SetStrokeColor(theme.WithAlpha(pal.Accent, 0.65))
											d.SetLineWidth(1.25)
											d.BeginPath().MoveTo(lx, inner.Y-2).LineTo(lx, inner.Y+inner.H+2).Stroke()
											d.BeginPath().MoveTo(rx, inner.Y-2).LineTo(rx, inner.Y+inner.H+2).Stroke()
										}
									}

									// Spring-gliding vertical crosshair + luminous active marker.
									if activeIdx >= 0 && activeIdx < len(xs) && !brushing {
										ax := theme.ChartX(inner, xs[activeIdx])
										ay := theme.ChartY(inner, drawYs[activeIdx])
										cxPt := ax
										if hasCross {
											cxPt = theme.ChartX(inner, float32(crossFrac))
										}
										d.SetStrokeColor(crossCol)
										d.SetLineWidth(1)
										d.BeginPath().MoveTo(cxPt, inner.Y-4).LineTo(cxPt, inner.Y+inner.H+4).Stroke()

										d.SetFillColor(haloCol)
										d.BeginPath().Ellipse(ax, ay, 9, 9).Fill()
										d.SetFillColor(dotRing)
										d.BeginPath().Ellipse(ax, ay, 5.8, 5.8).Fill()
										d.SetFillColor(strokeCol)
										d.BeginPath().Ellipse(ax, ay, 4.2, 4.2).Fill()
									}
								},
							}
						},
						Else: func(cx *core.Scope) core.Node {
							return core.Text{
								ContentFunc: func() string { return a.tr().NoRequests },
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 12, Color: a.palette(cx).Ink3}
								},
							}
						},
					},
					// Quiet right-aligned Y-axis scale ticks (max / mid).
					core.Show{
						When: func() bool {
							_, vm, ok := a.currentScopeView()
							return ok && len(vm.requests) > 0
						},
						Then: func(cx *core.Scope) core.Node {
							yTickText := func(half bool) string {
								_ = a.snapRevSig.Get()
								_, vm, ok := a.currentScopeView()
								if !ok || len(vm.requests) == 0 {
									return ""
								}
								metric := a.metricSig.Get()
								slice := a.visibleChartRequests(vm.requests)
								ceiling := 100.0
								if metric != MetricCache {
									vals := make([]float64, len(slice))
									for i, r := range slice {
										vals[i] = metricValue(metric, r)
									}
									_, ceiling = robustChartScale(vals)
								}
								v := ceiling
								if half {
									v = ceiling * 0.5
								}
								switch metric {
								case MetricCache:
									return fmt.Sprintf("%.0f%%", v)
								case MetricTTFT:
									return theme.FormatSec(v)
								case MetricCost:
									return theme.FormatUSD(v)
								default:
									if half {
										return fmt.Sprintf("%.0f", v)
									}
									return fmt.Sprintf("%.0f t/s", v)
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
							return core.View{
								TestID: "curve-y-ticks",
								Style: core.Style{
									Position:       core.Absolute,
									Top:            core.Pt(2),
									Right:          core.Pt(4),
									Bottom:         core.Pt(12),
									Direction:      core.Column,
									JustifyContent: core.JustifySpaceBetween,
									AlignItems:     core.AlignEnd,
									PointerEvents:  core.PointerEventsNone,
								},
								Children: []core.Node{
									core.Text{TestID: "curve-y-max", ContentFunc: func() string { return yTickText(false) }, StyleFunc: tickStyle},
									core.Text{TestID: "curve-y-mid", ContentFunc: func() string { return yTickText(true) }, StyleFunc: tickStyle},
									core.View{Style: core.Style{Height: core.Pt(8)}},
								},
							}
						},
					},
					// Dual-metric overlay legend pill (top-left, pointer-transparent).
					core.Show{
						When: func() bool {
							if !a.curveOverlaySig.Get() {
								return false
							}
							_, vm, ok := a.currentScopeView()
							return ok && len(vm.requests) > 1
						},
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "curve-overlay-legend",
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									return core.Style{
										Position:      core.Absolute,
										Top:           core.Pt(2),
										Left:          core.Pt(6),
										Direction:     core.Row,
										AlignItems:    core.AlignCenter,
										Gap:           10,
										Padding:       core.Symmetric(3, 8),
										CornerRadius:  999,
										Background:    theme.WithAlpha(pal.CardBg, 0.86),
										BorderWidth:   0.75,
										BorderColor:   pal.Divider,
										PointerEvents: core.PointerEventsNone,
									}
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 5},
										Children: []core.Node{
											core.View{
												StyleFunc: func() core.Style {
													return core.Style{
														Width:        core.Pt(10),
														Height:       core.Pt(2),
														CornerRadius: 1,
														Background:   a.metricStrokeColor(a.palette(cx), a.metricSig.Get()),
													}
												},
											},
											core.Text{
												ContentFunc: func() string { return a.metricShortLabel(a.metricSig.Get()) },
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 9.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink2, WhiteSpace: core.WhiteSpaceNoWrap}
												},
											},
										},
									},
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 5},
										Children: []core.Node{
											core.Canvas{
												Style: core.Style{Width: core.Pt(12), Height: core.Pt(4), FlexShrink: core.NoShrink},
												Draw: func(d *core.Drawing, size core.Size) {
													col := a.metricStrokeColor(a.palette(cx), overlayMetricFor(a.metricSig.Get()))
													d.SetStrokeColor(col)
													d.SetLineWidth(1.6)
													d.SetLineDash(3, 2)
													y := float32(size.Height) / 2
													d.BeginPath().MoveTo(0, y).LineTo(float32(size.Width), y).Stroke()
												},
											},
											core.Text{
												ContentFunc: func() string { return a.metricShortLabel(overlayMetricFor(a.metricSig.Get())) },
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 9.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap}
												},
											},
										},
									},
								},
							}
						},
					},
					// Floating glass hover readout pill when scrubbing the curve.
					core.Show{
						When: func() bool {
							if a.brushDraggingSig.Get() {
								return false
							}
							hov := a.hoverChartIdxSig.Get()
							if hov < 0 {
								return false
							}
							_, vm, ok := a.currentScopeView()
							return ok && hov < len(a.visibleChartRequests(vm.requests))
						},
						Then: func(cx *core.Scope) core.Node {
							return theme.FloatingPill{
								TestID:  "curve-hover-pill",
								Palette: func() theme.Palette { return a.palette(cx) },
								DotColor: func() core.Color {
									return a.metricStrokeColor(a.palette(cx), a.metricSig.Get())
								},
								ContentFunc: func() string {
									_, vm, ok := a.currentScopeView()
									if !ok {
										return ""
									}
									slice := a.visibleChartRequests(vm.requests)
									hov := a.hoverChartIdxSig.Get()
									if hov < 0 || hov >= len(slice) {
										return ""
									}
									r := slice[hov]
									m := a.metricSig.Get()
									base := fmt.Sprintf("#%d · %s", r.Seq, formatMetricShort(m, r))
									if a.curveOverlaySig.Get() {
										sec := overlayMetricFor(m)
										base += " / " + formatMetricShort(sec, r)
									}
									return base
								},
								StyleFunc: func() core.Style {
									_, vm, ok := a.currentScopeView()
									left := core.Points(12)
									if ok {
										slice := a.visibleChartRequests(vm.requests)
										n := len(slice)
										hov := a.hoverChartIdxSig.Get()
										w := plotW.Get()
										if n > 0 && hov >= 0 && hov < n && w > 0 {
											frac := core.Points(0.5)
											if n > 1 {
												frac = core.Points(hov) / core.Points(n-1)
											}
											cxPt := 10 + (w-54)*frac
											estW := core.Points(126)
											if a.curveOverlaySig.Get() {
												estW = 186
											}
											left = cxPt - estW/2
											if left < 6 {
												left = 6
											}
											if left > w-estW-46 {
												left = w - estW - 46
											}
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
			// Focused Request Scrubber / Inspector Bar.
			a.buildInspectorBar(cx),
		},
	}
}

func (a *App) buildInspectorBar(cx *core.Scope) core.Node {
	prevHov := core.NewSignal(cx, false)
	nextHov := core.NewSignal(cx, false)

	inspInfo := func() (model.ConversationSnapshot, scopeView, model.RequestRecord, int, []model.RequestRecord) {
		conv, vm, ok := a.currentScopeView()
		if !ok {
			return conv, vm, model.RequestRecord{}, -1, nil
		}
		req, idx, slice := a.inspectedRequest(vm.requests)
		return conv, vm, req, idx, slice
	}

	return core.View{
		TestID: "inspector-bar",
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
			// Left: < > stepper pill + "#id node" + token breakdown.
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					Gap:        8,
					AlignItems: core.AlignCenter,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
				},
				Children: []core.Node{
					core.View{
						TestID: "insp-stepper",
						StyleFunc: func() core.Style {
							return core.Style{
								Direction:    core.Row,
								Padding:      core.All(2),
								CornerRadius: 999,
								Background:   a.palette(cx).SegBg,
								Gap:          1,
								FlexShrink:   core.NoShrink,
							}
						},
						Children: []core.Node{
							core.View{
								TestID:    "prev-req-btn",
								Role:      core.RoleButton,
								LabelFunc: func() string { return a.tr().PrevRequest },
								Disabled: func() bool {
									_, _, _, idx, _ := inspInfo()
									return idx <= 0
								},
								StyleFunc: func() core.Style {
									_, _, _, idx, _ := inspInfo()
									st := core.Style{
										Width:          core.Pt(20),
										Height:         core.Pt(20),
										CornerRadius:   999,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifyCenter,
									}
									if prevHov.Get() && idx > 0 {
										st.Background = a.palette(cx).CardHover
									}
									if idx > 0 {
										st.Cursor = core.CursorPointer
									} else {
										st.Opacity = core.Alpha(0.35)
									}
									return st
								},
								OnMouseEnter: func(core.MouseEvent) { prevHov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { prevHov.Set(false) },
								OnPress: func(core.PressEvent) {
									_, vm, ok := a.currentScopeView()
									if ok {
										a.stepInspect(vm.requests, -1)
									}
								},
								Children: []core.Node{
									core.Icon{
										SVG: theme.IconChevronLeft,
										StyleFunc: func() core.Style {
											return core.Style{Width: core.Pt(11), Height: core.Pt(11), Color: a.palette(cx).Ink1}
										},
									},
								},
							},
							core.View{
								TestID:    "next-req-btn",
								Role:      core.RoleButton,
								LabelFunc: func() string { return a.tr().NextRequest },
								Disabled: func() bool {
									_, _, _, idx, slice := inspInfo()
									return idx < 0 || idx >= len(slice)-1
								},
								StyleFunc: func() core.Style {
									_, _, _, idx, slice := inspInfo()
									enabled := idx >= 0 && idx < len(slice)-1
									st := core.Style{
										Width:          core.Pt(20),
										Height:         core.Pt(20),
										CornerRadius:   999,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifyCenter,
									}
									if nextHov.Get() && enabled {
										st.Background = a.palette(cx).CardHover
									}
									if enabled {
										st.Cursor = core.CursorPointer
									} else {
										st.Opacity = core.Alpha(0.35)
									}
									return st
								},
								OnMouseEnter: func(core.MouseEvent) { nextHov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { nextHov.Set(false) },
								OnPress: func(core.PressEvent) {
									_, vm, ok := a.currentScopeView()
									if ok {
										a.stepInspect(vm.requests, 1)
									}
								},
								Children: []core.Node{
									core.Icon{
										SVG: theme.IconChevronRight,
										StyleFunc: func() core.Style {
											return core.Style{Width: core.Pt(11), Height: core.Pt(11), Color: a.palette(cx).Ink1}
										},
									},
								},
							},
						},
					},
					core.Show{
						When: func() bool {
							_, _, _, idx, _ := inspInfo()
							return idx >= 0
						},
						Then: func(cx *core.Scope) core.Node {
							return core.Group{
								core.Text{
									MaxLines: 1,
									ContentFunc: func() string {
										conv, vm, req, idx, _ := inspInfo()
										if idx < 0 {
											return ""
										}
										if vm.isTreeView {
											agName := req.AgentName
											if agName == "" {
												if ag, ok := conv.FindAgent(req.AgentID); ok {
													agName = ag.Name
												}
											}
											agName = a.tr().AgentName(req.AgentID, agName)
											maxName := 10
											if a.layoutMetrics(cx).scaleX > 0.25 {
												maxName = 24
											}
											return fmt.Sprintf("#%d %s", req.Seq, theme.ShortName(agName, maxName))
										}
										return fmt.Sprintf("#%d", req.Seq)
									},
									StyleFunc: func() core.Style {
										return core.Style{
											FontSize:    12,
											FontWeight:  core.FontWeightSemibold,
											FontVariant: core.FontTabularNums,
											Color:       a.palette(cx).Ink1,
											WhiteSpace:  core.WhiteSpaceNoWrap,
											FlexShrink:  core.NoShrink,
										}
									},
								},
								core.Text{
									MaxLines: 1,
									ContentFunc: func() string {
										_, _, req, idx, _ := inspInfo()
										if idx < 0 {
											return ""
										}
										tr := a.tr()
										if a.layoutMetrics(cx).scaleX < 0.15 && req.Seq >= 1000 {
											return fmt.Sprintf("%s / %s / %s",
												theme.FormatTokensK(req.InputTokens),
												theme.FormatTokensK(req.CacheReadTokens),
												theme.FormatTokensK(req.OutputTokens),
											)
										}
										return fmt.Sprintf("%s %s · %s %s · %s %s",
											tr.TokIn, theme.FormatTokensK(req.InputTokens),
											tr.TokCache, theme.FormatTokensK(req.CacheReadTokens),
											tr.TokOut, theme.FormatTokensK(req.OutputTokens),
										)
									},
									StyleFunc: func() core.Style {
										return core.Style{
											FontSize:    10.5,
											FontVariant: core.FontTabularNums,
											Color:       a.palette(cx).Ink3,
											FlexShrink:  core.Shrink(1),
											MinWidth:    core.Pt(0),
										}
									},
								},
							}
						},
					},
				},
			},
			// Right: Hit · TTFT · TPS · Cost.
			core.Show{
				When: func() bool {
					_, _, _, idx, _ := inspInfo()
					return idx >= 0
				},
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        10,
							AlignItems: core.AlignBaseline,
							FlexShrink: core.NoShrink,
						},
						Children: []core.Node{
							a.inspMetricPair(cx,
								func() string { return a.tr().InspHit },
								func() string {
									_, _, req, _, _ := inspInfo()
									return theme.FormatPct(req.CacheHitRate * 100)
								},
							),
							a.inspMetricPair(cx,
								func() string { return "TTFT" },
								func() string {
									_, _, req, _, _ := inspInfo()
									return theme.FormatSec(req.TTFT.Seconds())
								},
							),
							a.inspMetricPair(cx,
								func() string { return "TPS" },
								func() string {
									_, _, req, _, _ := inspInfo()
									return theme.FormatTPS(req.DecodeTPS)
								},
							),
							core.Text{
								ContentFunc: func() string {
									_, _, req, _, _ := inspInfo()
									return theme.FormatUSD(req.CostUSD)
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    12,
										FontWeight:  core.FontWeightSemibold,
										FontVariant: core.FontTabularNums,
										Color:       a.palette(cx).Ink1,
										WhiteSpace:  core.WhiteSpaceNoWrap,
									}
								},
							},
							func() core.Node {
								inspBtnHov := core.NewSignal(cx, false)
								return core.View{
									TestID:    "curve-inspect-btn",
									Role:      core.RoleButton,
									LabelFunc: func() string { return a.tr().InspectorTitle },
									StyleFunc: func() core.Style {
										pal := a.palette(cx)
										bg := pal.AccentSoft
										if inspBtnHov.Get() {
											bg = theme.WithAlpha(pal.Accent, 0.20)
										}
										return core.Style{
											Padding:      core.Symmetric(3, 9),
											CornerRadius: 999,
											Background:   bg,
											Cursor:       core.CursorPointer,
											FlexShrink:   core.NoShrink,
										}
									},
									OnMouseEnter: func(core.MouseEvent) { inspBtnHov.Set(true) },
									OnMouseLeave: func(core.MouseEvent) { inspBtnHov.Set(false) },
									OnPress: func(core.PressEvent) {
										_, _, req, idx, _ := inspInfo()
										if idx >= 0 {
											a.OpenInspector(req.Seq)
										} else {
											a.OpenInspectorForCurrent()
										}
									},
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string {
												return a.tr().InspectorOpenBtn + " ›"
											},
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   11,
													FontWeight: core.FontWeightSemibold,
													Color:      a.palette(cx).Accent,
													WhiteSpace: core.WhiteSpaceNoWrap,
												}
											},
										},
									},
								}
							}(),
						},
					}
				},
			},
		},
	}
}

func (a *App) inspMetricPair(cx *core.Scope, label, val func() string) core.Node {
	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			Gap:        4,
			AlignItems: core.AlignBaseline,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: label,
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize:   11.5,
						Color:      a.palette(cx).Ink3,
						WhiteSpace: core.WhiteSpaceNoWrap,
					}
				},
			},
			core.Text{
				ContentFunc: val,
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize:    12,
						FontWeight:  core.FontWeightSemibold,
						FontVariant: core.FontTabularNums,
						Color:       a.palette(cx).Ink1,
						WhiteSpace:  core.WhiteSpaceNoWrap,
					}
				},
			},
		},
	}
}

func (a *App) buildRequestListPane(cx *core.Scope) core.Node {
	var cachedConv model.ConversationSnapshot
	var cachedBySeq map[int]model.RequestRecord

	// Structural memo keyed only by visible ordered request sequence IDs so live
	// ticks never tear down and rebuild list rows!
	reqListKey := core.NewMemo(cx, func() string {
		conv, vm, ok := a.currentScopeView()
		if !ok || len(vm.requests) == 0 {
			cachedBySeq = nil
			return ""
		}
		tail := tailRequests(vm.requests, 48)
		items := make([]model.RequestRecord, len(tail))
		copy(items, tail)
		switch a.reqSortSig.Get() {
		case "cost":
			sort.SliceStable(items, func(i, j int) bool { return items[i].CostUSD > items[j].CostUSD })
		case "slow":
			sort.SliceStable(items, func(i, j int) bool { return items[i].TTFT > items[j].TTFT })
		case "lowcache":
			sort.SliceStable(items, func(i, j int) bool { return items[i].CacheHitRate < items[j].CacheHitRate })
		default:
			for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
				items[i], items[j] = items[j], items[i]
			}
		}
		if len(items) > 24 {
			items = items[:24]
		}
		cachedConv = conv
		m := make(map[int]model.RequestRecord, len(items))
		var b strings.Builder
		b.WriteString(conv.ID)
		b.WriteByte('|')
		for i, r := range items {
			m[r.Seq] = r
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, "%d", r.Seq)
		}
		cachedBySeq = m
		return b.String()
	})

	return core.View{
		TestID: "pane-list",
		Style: core.Style{
			Direction:  core.Column,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
			Gap:        4,
		},
		Children: []core.Node{
			// Table header.
			core.View{
				TestID: "req-list-hdr",
				StyleFunc: func() core.Style {
					return core.Style{
						Display:             core.DisplayGrid,
						GridTemplateColumns: "4fr 2fr 2fr 2fr 2fr",
						Padding:             core.Edges{Top: 0, Right: 8, Bottom: 6, Left: 8},
						Borders:             core.Edges{Bottom: 1},
						BorderColors:        core.EdgeColors{Bottom: a.palette(cx).Divider},
						FlexShrink:          core.NoShrink,
					}
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return a.tr().ColReqNode },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3} },
					},
					core.Text{
						ContentFunc: func() string { return a.tr().ColCacheHit },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3, TextAlign: core.TextAlignEnd} },
					},
					core.Text{
						Content:   "TTFT",
						StyleFunc: func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3, TextAlign: core.TextAlignEnd} },
					},
					core.Text{
						ContentFunc: func() string { return a.tr().ColDecodeTPS },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3, TextAlign: core.TextAlignEnd} },
					},
					core.Text{
						ContentFunc: func() string { return a.tr().ColCost },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: a.palette(cx).Ink3, TextAlign: core.TextAlignEnd} },
					},
				},
			},
			// Scrollable per-request rows (newest first, up to 24; structural-memoized).
			core.Scroll{
				TestID: "req-list-scroll",
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
					Width:      core.Pct(100),
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						key := reqListKey.Get()
						if key == "" {
							return core.View{
								Style: core.Style{
									Padding:        core.All(24),
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().NoRequests },
										StyleFunc:   func() core.Style { return core.Style{FontSize: 12, Color: a.palette(cx).Ink3} },
									},
								},
							}
						}
						parts := strings.SplitN(key, "|", 2)
						if len(parts) < 2 || parts[1] == "" {
							return nil
						}
						seqStrs := strings.Split(parts[1], ",")
						conv := cachedConv
						bySeq := cachedBySeq
						rows := make([]core.Node, 0, len(seqStrs))
						for i, ss := range seqStrs {
							var seq int
							_, _ = fmt.Sscanf(ss, "%d", &seq)
							if r, found := bySeq[seq]; found {
								rows = append(rows, a.buildRequestListRow(cx, conv, r, i > 0))
							}
						}
						return core.View{
							TestID:   "req-list-rows",
							Style:    core.Style{Direction: core.Column, Width: core.Pct(100)},
							Children: rows,
						}
					}),
				},
			},
		},
	}
}

func (a *App) buildRequestListRow(cx *core.Scope, conv model.ConversationSnapshot, r model.RequestRecord, withTopDivider bool) core.Node {
	hovered := core.NewSignal(cx, false)
	seq := r.Seq

	rawAgName := r.AgentName
	modelDisplay := r.ModelDisplay
	if ag, ok := conv.FindAgent(r.AgentID); ok {
		if rawAgName == "" {
			rawAgName = ag.Name
		}
		if modelDisplay == "" {
			modelDisplay = ag.ModelDisplay
		}
	}
	agName := func() string { return a.tr().AgentName(r.AgentID, rawAgName) }
	isOpen := func() bool { return a.expandedReqSeqSig.Get() == seq }

	totalTok := float32(max(int64(1), r.InputTokens+r.CacheReadTokens+r.OutputTokens))
	pCR := float32(r.CacheReadTokens) / totalTok
	pIn := float32(r.InputTokens) / totalTok
	pOut := float32(r.OutputTokens) / totalTok

	return core.View{
		TestID: fmt.Sprintf("req-item-%d", seq),
		StyleFunc: func() core.Style {
			st := core.Style{Direction: core.Column, Width: core.Pct(100)}
			if withTopDivider {
				st.Borders = core.Edges{Top: 1}
				st.BorderColors = core.EdgeColors{Top: a.palette(cx).Divider}
			}
			return st
		},
		Children: []core.Node{
			core.View{
				TestID:    fmt.Sprintf("req-row-%d", seq),
				Role:      core.RoleButton,
				LabelFunc: func() string { return fmt.Sprintf("#%d %s", seq, agName()) },
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					st := core.Style{
						Display:             core.DisplayGrid,
						GridTemplateColumns: "4fr 2fr 2fr 2fr 2fr",
						Width:               core.Pct(100),
						Padding:             core.Symmetric(7, 8),
						CornerRadius:        10,
						AlignItems:          core.AlignCenter,
						Cursor:              core.CursorPointer,
					}
					if isOpen() {
						st.Background = pal.CardHover
					} else if hovered.Get() {
						st.Background = pal.SegBg
					}
					return st
				},
				OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
				OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
				OnContextMenu: func(e core.ContextMenuEvent) {
					a.showRequestContextMenu(cx, r, e.PagePosition)
				},
				OnPress: func(core.PressEvent) {
					if isOpen() {
						a.expandedReqSeqSig.Set(0)
					} else {
						a.expandedReqSeqSig.Set(seq)
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        5,
							AlignItems: core.AlignCenter,
							MinWidth:   core.Pt(0),
						},
						Children: []core.Node{
							core.Icon{
								SVGFunc: func() *core.SVG {
									if isOpen() {
										return theme.IconChevronDown
									}
									return theme.IconChevronRight
								},
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									col := pal.Ink3
									if isOpen() || hovered.Get() {
										col = pal.Accent
									}
									return core.Style{
										Width:      core.Pt(10),
										Height:     core.Pt(10),
										Color:      col,
										FlexShrink: core.NoShrink,
									}
								},
							},
							core.Text{
								Content: fmt.Sprintf("#%d", seq),
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    11.5,
										FontVariant: core.FontTabularNums,
										Color:       a.palette(cx).Ink3,
										WhiteSpace:  core.WhiteSpaceNoWrap,
									}
								},
							},
							core.Text{
								MaxLines:    1,
								ContentFunc: agName,
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   12,
										FontWeight: core.FontWeightMedium,
										Color:      a.palette(cx).Ink1,
									}
								},
							},
						},
					},
					core.Text{
						Content: theme.FormatPct(r.CacheHitRate * 100),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    12,
								FontWeight:  core.FontWeightMedium,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink1,
								TextAlign:   core.TextAlignEnd,
							}
						},
					},
					core.Text{
						Content: theme.FormatSec(r.TTFT.Seconds()),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    12,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink2,
								TextAlign:   core.TextAlignEnd,
							}
						},
					},
					core.Text{
						Content: theme.FormatTPS(r.DecodeTPS),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    12,
								FontWeight:  core.FontWeightSemibold,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink1,
								TextAlign:   core.TextAlignEnd,
							}
						},
					},
					core.Text{
						Content: theme.FormatUSD(r.CostUSD),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    12,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink2,
								TextAlign:   core.TextAlignEnd,
							}
						},
					},
				},
			},
			// Expandable inline token composition detail with 3-segment liquid bar.
			core.Show{
				When: isOpen,
				Then: func(cx *core.Scope) core.Node {
					dotText := func(col func() core.Color, label func() string) core.Node {
						return core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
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
										return core.Style{
											FontSize:    11,
											FontVariant: core.FontTabularNums,
											Color:       a.palette(cx).Ink2,
											WhiteSpace:  core.WhiteSpaceNoWrap,
										}
									},
								},
							},
						}
					}
					return core.View{
						TestID: fmt.Sprintf("req-detail-%d", seq),
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							bg := theme.WithAlpha(pal.Ink1, 0.03)
							if pal.Dark {
								bg = theme.WithAlpha(pal.Ink1, 0.05)
							}
							return core.Style{
								Direction:    core.Column,
								Width:        core.Pct(100),
								Margin:       core.Edges{Top: 2, Bottom: 6},
								Padding:      core.Edges{Top: 8, Right: 10, Bottom: 9, Left: 10},
								CornerRadius: 10,
								Background:   bg,
								Gap:          8,
								Transition: core.Transition{
									Duration: 180 * time.Millisecond,
									Easing:   core.EaseOut,
								},
							}
						},
						Children: []core.Node{
							core.Canvas{
								Style: core.Style{
									Width:        core.Pct(100),
									Height:       core.Pt(6.5),
									CornerRadius: 3.25,
									Overflow:     core.Hidden,
								},
								Draw: func(d *core.Drawing, size core.Size) {
									w, h := float32(size.Width), float32(size.Height)
									if w <= 0 || h <= 0 {
										return
									}
									pal := a.palette(cx)
									d.Save()
									d.BeginPath().RoundRect(0, 0, w, h, h/2).Clip()
									d.SetFillColor(pal.Track)
									d.BeginPath().Rect(0, 0, w, h).Fill()

									x := float32(0)
									if bw := w * pCR; bw > 0.5 {
										d.SetFillColor(pal.Accent)
										d.BeginPath().Rect(x, 0, bw, h).Fill()
										x += bw
									}
									if bw := w * pIn; bw > 0.5 {
										d.SetFillColor(theme.WithAlpha(pal.Ink2, 0.55))
										d.BeginPath().Rect(x, 0, bw, h).Fill()
										x += bw
									}
									if bw := w * pOut; bw > 0.5 {
										d.SetFillColor(pal.Amber)
										d.BeginPath().Rect(x, 0, bw, h).Fill()
									}
									d.Restore()
								},
							},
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
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
										Children: []core.Node{
											dotText(
												func() core.Color { return a.palette(cx).Accent },
												func() string { return a.tr().TokCache + " " + theme.FormatTokensK(r.CacheReadTokens) },
											),
											dotText(
												func() core.Color { return theme.WithAlpha(a.palette(cx).Ink2, 0.55) },
												func() string { return a.tr().TokNewInput + " " + theme.FormatTokensK(r.InputTokens) },
											),
											dotText(
												func() core.Color { return a.palette(cx).Amber },
												func() string { return a.tr().TokOut + " " + theme.FormatTokensK(r.OutputTokens) },
											),
										},
									},
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink},
										Children: []core.Node{
											core.Text{
												Content: modelDisplay,
												StyleFunc: func() core.Style {
													return core.Style{
														FontSize:   11,
														Color:      a.palette(cx).Ink3,
														WhiteSpace: core.WhiteSpaceNoWrap,
														FlexShrink: core.NoShrink,
													}
												},
											},
											func() core.Node {
												reqInspHov := core.NewSignal(cx, false)
												return core.View{
													TestID:    fmt.Sprintf("req-inspect-%d", seq),
													Role:      core.RoleButton,
													LabelFunc: func() string { return a.tr().InspectorTitle },
													StyleFunc: func() core.Style {
														pal := a.palette(cx)
														bg := pal.SegBg
														if reqInspHov.Get() {
															bg = pal.CardHover
														}
														return core.Style{
															Padding:      core.Symmetric(2, 8),
															CornerRadius: 999,
															Background:   bg,
															BorderWidth:  0.75,
															BorderColor:  pal.Divider,
															Cursor:       core.CursorPointer,
															FlexShrink:   core.NoShrink,
														}
													},
													OnMouseEnter: func(core.MouseEvent) { reqInspHov.Set(true) },
													OnMouseLeave: func(core.MouseEvent) { reqInspHov.Set(false) },
													OnPress:      func(core.PressEvent) { a.OpenInspector(seq) },
													Children: []core.Node{
														core.Text{
															ContentFunc: func() string { return a.tr().InspectorOpenBtn + " ›" },
															StyleFunc: func() core.Style {
																return core.Style{
																	FontSize:   10.5,
																	FontWeight: core.FontWeightMedium,
																	Color:      a.palette(cx).Ink1,
																	WhiteSpace: core.WhiteSpaceNoWrap,
																}
															},
														},
													},
												}
											}(),
											core.Show{
												When: func() bool { return r.AgentID != "" && a.scopeSig.Get() != r.AgentID },
												Then: func(cx *core.Scope) core.Node {
													focHov := core.NewSignal(cx, false)
													targetAgentID := r.AgentID
													return core.View{
														TestID:    fmt.Sprintf("req-focus-%d", seq),
														Role:      core.RoleButton,
														LabelFunc: func() string { return a.tr().FocusThisAgent },
														StyleFunc: func() core.Style {
															pal := a.palette(cx)
															bg := pal.AccentSoft
															if focHov.Get() {
																bg = theme.WithAlpha(pal.Accent, 0.24)
															}
															return core.Style{
																Direction:    core.Row,
																AlignItems:   core.AlignCenter,
																Gap:          3,
																Padding:      core.Symmetric(2, 7),
																CornerRadius: 999,
																Background:   bg,
																Cursor:       core.CursorPointer,
															}
														},
														OnMouseEnter: func(core.MouseEvent) { focHov.Set(true) },
														OnMouseLeave: func(core.MouseEvent) { focHov.Set(false) },
														OnPress:      func(core.PressEvent) { a.FocusAgent(targetAgentID) },
														Children: []core.Node{
															core.Text{
																ContentFunc: func() string { return a.tr().FocusThisAgent },
																StyleFunc: func() core.Style {
																	return core.Style{FontSize: 10.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Accent, WhiteSpace: core.WhiteSpaceNoWrap}
																},
															},
															core.Icon{
																SVG: theme.IconChevronRight,
																StyleFunc: func() core.Style {
																	return core.Style{Width: core.Pt(9.5), Height: core.Pt(9.5), Color: a.palette(cx).Accent}
																},
															},
														},
													}
												},
											},
										},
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
