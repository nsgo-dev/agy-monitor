package desktop

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

// OpenInspector opens the right-side slide-over inspector drawer focused on reqSeq
// (if reqSeq <= 0, falls back to the pinned or latest request in the current scope).
func (a *App) OpenInspector(reqSeq int) {
	if a.inspectorOpenSig == nil {
		return
	}
	if reqSeq <= 0 {
		if pinned := a.pinnedReqSeqSig.Get(); pinned > 0 {
			reqSeq = pinned
		} else if _, vm, ok := a.currentScopeView(); ok && len(vm.requests) > 0 {
			reqSeq = vm.requests[len(vm.requests)-1].Seq
		}
	}
	a.inspectorReqSeqSig.Set(reqSeq)
	a.inspectorOpenSig.Set(true)
	a.sessionPopoverSig.Set(false)
	a.settingsPopoverSig.Set(false)
}

// OpenInspectorForCurrent opens the inspector for the pinned or latest request.
func (a *App) OpenInspectorForCurrent() {
	a.OpenInspector(0)
}

// OpenInspectorForAgent focuses agID and opens the inspector on its latest request.
func (a *App) OpenInspectorForAgent(agID string) {
	if agID != "" {
		a.FocusAgent(agID)
	}
	if conv, ok := a.currentConversation(); ok {
		for i := len(conv.Requests) - 1; i >= 0; i-- {
			if conv.Requests[i].AgentID == agID {
				a.OpenInspector(conv.Requests[i].Seq)
				return
			}
		}
	}
	a.OpenInspector(0)
}

// CloseInspector dismisses the right-side inspector drawer.
func (a *App) CloseInspector() {
	if a.inspectorOpenSig != nil {
		a.inspectorOpenSig.Set(false)
	}
}

func (a *App) drawerRequest() (model.ConversationSnapshot, []model.RequestRecord, int, model.RequestRecord, bool) {
	conv, vm, ok := a.currentScopeView()
	if !ok || len(vm.requests) == 0 {
		return model.ConversationSnapshot{}, nil, -1, model.RequestRecord{}, false
	}
	reqs := vm.requests
	targetSeq := a.inspectorReqSeqSig.Get()
	if targetSeq > 0 {
		for i, r := range reqs {
			if r.Seq == targetSeq {
				return conv, reqs, i, r, true
			}
		}
		// Fallback: search entire conversation if scope changed.
		for i, r := range conv.Requests {
			if r.Seq == targetSeq {
				return conv, conv.Requests, i, r, true
			}
		}
	}
	idx := len(reqs) - 1
	return conv, reqs, idx, reqs[idx], true
}

func (a *App) stepInspector(delta int) {
	_, reqs, idx, _, ok := a.drawerRequest()
	if !ok || len(reqs) == 0 {
		return
	}
	next := idx + delta
	if next < 0 {
		next = 0
	}
	if next >= len(reqs) {
		next = len(reqs) - 1
	}
	a.inspectorReqSeqSig.Set(reqs[next].Seq)
	a.pinnedReqSeqSig.Set(reqs[next].Seq)
}

func (a *App) buildInspectorDrawer(cx *core.Scope) core.Node {
	return core.Show{
		When: func() bool { return a.inspectorOpenSig.Get() && !a.hudModeSig.Get() },
		Then: func(cx *core.Scope) core.Node {
			statTile := func(label func() string, val func() string, accent func() core.Color) core.Node {
				return core.View{
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						return core.Style{
							Direction:    core.Column,
							FlexGrow:     1,
							FlexShrink:   core.Shrink(1),
							MinWidth:     core.Pt(0),
							Padding:      core.Symmetric(6, 10),
							CornerRadius: 7,
							Background:   pal.SegBg,
							BorderWidth:  0.75,
							BorderColor:  pal.Divider,
							Gap:          2,
						}
					},
					Children: []core.Node{
						core.Text{
							ContentFunc: label,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:   10,
									FontWeight: core.FontWeightMedium,
									Color:      a.palette(cx).Ink3,
								}
							},
						},
						core.Text{
							ContentFunc: val,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:    14.5,
									FontWeight:  core.FontWeightBold,
									FontVariant: core.FontTabularNums,
									Color:       accent(),
								}
							},
						},
					},
				}
			}

			sectionCard := func(title func() string, children ...core.Node) core.Node {
				all := make([]core.Node, 0, 1+len(children))
				all = append(all, core.Text{
					ContentFunc: title,
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:   11,
							FontWeight: core.FontWeightSemibold,
							Color:      a.palette(cx).Ink2,
						}
					},
				})
				all = append(all, children...)
				return core.View{
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						return core.Style{
							Direction:    core.Column,
							Width:        core.Pct(100),
							Padding:      core.Symmetric(9, 11),
							CornerRadius: 12,
							Background:   pal.SegBg,
							BorderWidth:  0.75,
							BorderColor:  pal.Divider,
							Gap:          6,
						}
					},
					Children: all,
				}
			}

			kvRow := func(dot func() core.Color, label func() string, value func() string) core.Node {
				return core.View{
					Style: core.Style{
						Direction:      core.Row,
						Width:          core.Pct(100),
						JustifyContent: core.JustifySpaceBetween,
						AlignItems:     core.AlignCenter,
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{
								Direction:  core.Row,
								Gap:        6,
								AlignItems: core.AlignCenter,
							},
							Children: []core.Node{
								core.View{
									StyleFunc: func() core.Style {
										return core.Style{
											Width:        core.Pt(6.5),
											Height:       core.Pt(6.5),
											CornerRadius: 3.25,
											Background:   dot(),
										}
									},
								},
								core.Text{
									ContentFunc: label,
									StyleFunc: func() core.Style {
										return core.Style{FontSize: 11, Color: a.palette(cx).Ink2}
									},
								},
							},
						},
						core.Text{
							ContentFunc: value,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:    11.5,
									FontWeight:  core.FontWeightSemibold,
									FontVariant: core.FontTabularNums,
									Color:       a.palette(cx).Ink1,
								}
							},
						},
					},
				}
			}

			return core.View{
				TestID: "inspector-backdrop",
				StyleFunc: func() core.Style {
					scrim := theme.RGBA8(12, 16, 28, 0.22)
					if a.palette(cx).Dark {
						scrim = theme.RGBA8(0, 0, 0, 0.42)
					}
					return core.Style{
						Position:       core.Absolute,
						Top:            core.Pt(0),
						Left:           core.Pt(0),
						Right:          core.Pt(0),
						Bottom:         core.Pt(0),
						Direction:      core.Row,
						JustifyContent: core.JustifyEnd,
						Padding:        core.All(14),
						Background:     scrim,
					}
				},
				OnPress: func(core.PressEvent) { a.CloseInspector() },
				Children: []core.Node{
					core.View{
						TestID:  "inspector-drawer",
						OnPress: func(core.PressEvent) {}, // Absorb clicks inside drawer.
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							return core.Style{
								Direction:    core.Column,
								Width:        core.Pt(332),
								Height:       core.Pct(100),
								CornerRadius: 18,
								Padding:      core.All(14),
								Gap:          9,
								Background:   pal.PopoverBg,
								BorderWidth:  1,
								BorderColor:  pal.RimEdge,
								Shadows: []core.BoxShadow{
									{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
									{Offset: core.Point{X: -8, Y: 10}, Blur: 32, Color: pal.ShadowPopover},
								},
							}
						},
						Children: []core.Node{
							// Header row: title + request stepper + close button.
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
											core.Icon{
												SVG: theme.IconInspector,
												StyleFunc: func() core.Style {
													return core.Style{
														Width:      core.Pt(15),
														Height:     core.Pt(15),
														Color:      a.palette(cx).Accent,
														FlexShrink: core.NoShrink,
													}
												},
											},
											core.Text{
												MaxLines: 1,
												ContentFunc: func() string {
													_, _, _, req, ok := a.drawerRequest()
													if !ok {
														return a.tr().InspectorTitle
													}
													return fmt.Sprintf("#%d · %s", req.Seq, a.tr().InspectorTitle)
												},
												StyleFunc: func() core.Style {
													return core.Style{
														FontSize:    14,
														FontWeight:  core.FontWeightBold,
														FontVariant: core.FontTabularNums,
														Color:       a.palette(cx).Ink1,
													}
												},
											},
										},
									},
									core.View{
										Style: core.Style{
											Direction:  core.Row,
											Gap:        4,
											AlignItems: core.AlignCenter,
											FlexShrink: core.NoShrink,
										},
										Children: []core.Node{
											theme.GlassIconButton{
												TestID:    "inspector-prev",
												Palette:   func() theme.Palette { return a.palette(cx) },
												SVG:       theme.IconChevronLeft,
												Size:      24,
												IconSize:  12,
												Radius:    8,
												LabelFunc: func() string { return a.tr().PrevRequest },
												OnPress:   func() { a.stepInspector(-1) },
											},
											theme.GlassIconButton{
												TestID:    "inspector-next",
												Palette:   func() theme.Palette { return a.palette(cx) },
												SVG:       theme.IconChevronRight,
												Size:      24,
												IconSize:  12,
												Radius:    8,
												LabelFunc: func() string { return a.tr().NextRequest },
												OnPress:   func() { a.stepInspector(1) },
											},
											theme.GlassIconButton{
												TestID:    "inspector-close",
												Palette:   func() theme.Palette { return a.palette(cx) },
												SVG:       theme.IconClose,
												Size:      24,
												IconSize:  12,
												Radius:    8,
												LabelFunc: func() string { return a.tr().Done },
												OnPress:   func() { a.CloseInspector() },
											},
										},
									},
								},
							},
							// Agent + model subtitle pill row.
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
											conv, _, _, req, ok := a.drawerRequest()
											if !ok {
												return ""
											}
											name := req.AgentName
											if name == "" {
												if ag, found := conv.FindAgent(req.AgentID); found {
													name = a.tr().AgentName(ag.ID, ag.Name)
												} else {
													name = a.tr().MainAgent
												}
											}
											return name
										},
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   12,
												FontWeight: core.FontWeightSemibold,
												Color:      a.palette(cx).Ink1,
												FlexShrink: core.Shrink(1),
												MinWidth:   core.Pt(0),
											}
										},
									},
									core.View{
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											return core.Style{
												Padding:      core.Symmetric(2, 8),
												CornerRadius: 99,
												Background:   pal.AccentSoft,
												FlexShrink:   core.NoShrink,
											}
										},
										Children: []core.Node{
											core.Text{
												MaxLines: 1,
												ContentFunc: func() string {
													_, _, _, req, ok := a.drawerRequest()
													if !ok || req.ModelDisplay == "" {
														return "—"
													}
													return req.ModelDisplay
												},
												StyleFunc: func() core.Style {
													return core.Style{
														FontSize:   10.5,
														FontWeight: core.FontWeightMedium,
														Color:      a.palette(cx).Accent,
													}
												},
											},
										},
									},
								},
							},
							// Scrollable anatomy cards.
							core.Scroll{
								Style: core.Style{
									FlexGrow:   1,
									FlexShrink: core.Shrink(1),
									MinHeight:  core.Pt(0),
									Width:      core.Pct(100),
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{
											Direction: core.Column,
											Width:     core.Pct(100),
											Gap:       8,
										},
										Children: []core.Node{
											// 2x2 KPI grid.
											core.View{
												Style: core.Style{
													Direction: core.Row,
													Width:     core.Pct(100),
													Gap:       8,
												},
												Children: []core.Node{
													statTile(
														func() string { return a.tr().ColCost },
														func() string {
															_, _, _, req, ok := a.drawerRequest()
															if !ok {
																return "—"
															}
															return theme.FormatUSD(req.CostUSD)
														},
														func() core.Color { return a.palette(cx).Indigo },
													),
													statTile(
														func() string { return a.tr().ColCacheHit },
														func() string {
															_, _, _, req, ok := a.drawerRequest()
															if !ok {
																return "—"
															}
															return theme.FormatPct(req.CacheHitRate * 100)
														},
														func() core.Color { return a.palette(cx).Green },
													),
												},
											},
											core.View{
												Style: core.Style{
													Direction: core.Row,
													Width:     core.Pct(100),
													Gap:       8,
												},
												Children: []core.Node{
													statTile(
														func() string { return "TTFT" },
														func() string {
															_, _, _, req, ok := a.drawerRequest()
															if !ok {
																return "—"
															}
															return theme.FormatSec(req.TTFT.Seconds())
														},
														func() core.Color { return a.palette(cx).Amber },
													),
													statTile(
														func() string { return a.tr().ColDecodeTPS },
														func() string {
															_, _, _, req, ok := a.drawerRequest()
															if !ok {
																return "—"
															}
															return theme.FormatTPS(req.DecodeTPS) + " t/s"
														},
														func() core.Color { return a.palette(cx).Accent },
													),
												},
											},
											// Token breakdown card.
											sectionCard(
												func() string { return a.tr().InspectorContextSec },
												core.Canvas{
													Style: core.Style{
														Width:  core.Pct(100),
														Height: core.Pt(8),
													},
													Draw: func(d *core.Drawing, size core.Size) {
														_, _, _, req, ok := a.drawerRequest()
														if !ok || size.Width <= 0 || size.Height <= 0 {
															return
														}
														pal := a.palette(cx)
														w, h := float32(size.Width), float32(size.Height)
														total := float64(req.CacheReadTokens + req.InputTokens + req.OutputTokens)
														d.SetFillColor(pal.SegBg)
														d.BeginPath().RoundRect(0, 0, w, h, h/2).Fill()
														if total <= 0 {
															return
														}
														d.Save()
														d.BeginPath().RoundRect(0, 0, w, h, h/2).Clip()
														segs := []struct {
															v   float64
															col core.Color
														}{
															{float64(req.CacheReadTokens), pal.Accent},
															{float64(req.InputTokens), pal.Indigo},
															{float64(req.OutputTokens), pal.Amber},
														}
														x := float32(0)
														for _, sg := range segs {
															sw := float32(sg.v/total) * w
															if sw < 1.5 && sg.v > 0 {
																sw = 1.5
															}
															if sw > 0 {
																d.SetFillColor(sg.col)
																d.BeginPath().Rect(x, 0, sw, h).Fill()
																x += sw
															}
														}
														d.Restore()
													},
												},
												kvRow(
													func() core.Color { return a.palette(cx).Accent },
													func() string { return a.tr().TokCache },
													func() string {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return "—"
														}
														return theme.FormatTokensK(req.CacheReadTokens)
													},
												),
												kvRow(
													func() core.Color { return a.palette(cx).Indigo },
													func() string { return a.tr().TokNewInput },
													func() string {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return "—"
														}
														return theme.FormatTokensK(req.InputTokens)
													},
												),
												kvRow(
													func() core.Color { return a.palette(cx).Amber },
													func() string { return a.tr().TokOut },
													func() string {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return "—"
														}
														return theme.FormatTokensK(req.OutputTokens)
													},
												),
											),
											// Latency split waterfall card.
											sectionCard(
												func() string { return a.tr().InspectorLatencySec },
												core.Canvas{
													Style: core.Style{
														Width:  core.Pct(100),
														Height: core.Pt(8),
													},
													Draw: func(d *core.Drawing, size core.Size) {
														_, _, _, req, ok := a.drawerRequest()
														if !ok || size.Width <= 0 || size.Height <= 0 {
															return
														}
														pal := a.palette(cx)
														w, h := float32(size.Width), float32(size.Height)
														ttft := req.TTFT.Seconds()
														tot := req.TotalDuration.Seconds()
														if tot < ttft {
															tot = ttft
														}
														d.SetFillColor(pal.SegBg)
														d.BeginPath().RoundRect(0, 0, w, h, h/2).Fill()
														if tot <= 0 {
															return
														}
														d.Save()
														d.BeginPath().RoundRect(0, 0, w, h, h/2).Clip()
														tw := float32(math.Min(1, ttft/tot)) * w
														d.SetFillColor(pal.Amber)
														d.BeginPath().Rect(0, 0, tw, h).Fill()
														d.SetFillColor(pal.Accent)
														d.BeginPath().Rect(tw, 0, w-tw, h).Fill()
														d.Restore()
													},
												},
												kvRow(
													func() core.Color { return a.palette(cx).Amber },
													func() string { return a.tr().InspectorTTFTPart },
													func() string {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return "—"
														}
														return theme.FormatSec(req.TTFT.Seconds())
													},
												),
												kvRow(
													func() core.Color { return a.palette(cx).Accent },
													func() string { return a.tr().InspectorDecodePart },
													func() string {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return "—"
														}
														dec := (req.TotalDuration - req.TTFT).Seconds()
														if dec < 0 {
															dec = 0
														}
														return theme.FormatSec(dec)
													},
												),
												kvRow(
													func() core.Color { return a.palette(cx).Ink3 },
													func() string { return a.tr().InspectorTotalDur },
													func() string {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return "—"
														}
														tot := req.TotalDuration.Seconds()
														if tot <= 0 {
															tot = req.TTFT.Seconds()
														}
														return theme.FormatSec(tot)
													},
												),
											),
											// Cache efficiency & savings card.
											sectionCard(
												func() string { return a.tr().InspectorCacheSec },
												theme.LiquidProgressBar{
													Palette: func() theme.Palette { return a.palette(cx) },
													Ratio: func() float32 {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return 0
														}
														return float32(req.CacheHitRate)
													},
													Color:  func() core.Color { return a.palette(cx).Green },
													Height: 6,
												},
												kvRow(
													func() core.Color { return a.palette(cx).Green },
													func() string { return a.tr().InspectorCacheSaved },
													func() string {
														_, _, _, req, ok := a.drawerRequest()
														if !ok {
															return "$0.000"
														}
														if req.CacheSavedUSD > 0 {
															return theme.FormatUSD(req.CacheSavedUSD)
														}
														return "$0.000"
													},
												),
											),
										},
									},
								},
							},
							// Bottom action buttons: Focus Agent + Copy Request Details.
							core.View{
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									return core.Style{
										Direction:    core.Row,
										Width:        core.Pct(100),
										Padding:      core.Edges{Top: 8},
										Borders:      core.Edges{Top: 1},
										BorderColors: core.EdgeColors{Top: pal.Divider},
										Gap:          8,
									}
								},
								Children: []core.Node{
									core.View{
										TestID:    "inspector-focus-agent",
										Role:      core.RoleButton,
										LabelFunc: func() string { return a.tr().FocusThisAgent },
										StyleFunc: func() core.Style {
											return core.Style{
												FlexGrow:       1,
												Height:         core.Pt(32),
												CornerRadius:   7,
												Background:     a.palette(cx).Accent,
												JustifyContent: core.JustifyCenter,
												AlignItems:     core.AlignCenter,
												Cursor:         core.CursorPointer,
											}
										},
										OnPress: func(core.PressEvent) {
											_, _, _, req, ok := a.drawerRequest()
											if ok && req.AgentID != "" {
												a.FocusAgent(req.AgentID)
												a.CloseInspector()
											}
										},
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string { return a.tr().FocusThisAgent },
												StyleFunc: func() core.Style {
													col := core.RGB(0xFFFFFF)
													if a.palette(cx).Dark {
														col = core.RGB(0x07080B)
													}
													return core.Style{
														FontSize:   12,
														FontWeight: core.FontWeightSemibold,
														Color:      col,
													}
												},
											},
										},
									},
									core.View{
										TestID:    "inspector-copy-req",
										Role:      core.RoleButton,
										LabelFunc: func() string { return a.tr().InspectorCopyReq },
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											return core.Style{
												FlexGrow:       1,
												Height:         core.Pt(32),
												CornerRadius:   7,
												Background:     pal.CardBg,
												BorderWidth:    1,
												BorderColor:    pal.RimEdge,
												JustifyContent: core.JustifyCenter,
												AlignItems:     core.AlignCenter,
												Cursor:         core.CursorPointer,
											}
										},
										OnPress: func(core.PressEvent) {
											_, _, _, req, ok := a.drawerRequest()
											if ok {
												a.copyRequestReport(cx, req)
											}
										},
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string { return a.tr().InspectorCopyReq },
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
								},
							},
						},
					},
				},
			}
		},
	}
}
