package desktop

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func (a *App) legendAgentOf(conv model.ConversationSnapshot, vm scopeView) model.AgentNode {
	if vm.isTreeView {
		if ag, ok := conv.FindAgent(conv.PeakContext.AgentID); ok {
			return ag
		}
		return conv.Root
	}
	return vm.activeAgent
}

// prioritizedTreeAgents returns up to 8 key agents with Root, Peak Watermark, Active,
// and the highest-context workers surfaced at the top so a 99% danger subagent is never
// buried below the fold AND huge 300+ subagent sessions never mount hundreds of bars here.
func prioritizedTreeAgents(conv model.ConversationSnapshot) []model.AgentNode {
	const maxHeroAgents = 8
	all := conv.AllAgents()
	if len(all) <= 4 {
		return all
	}
	out := make([]model.AgentNode, 0, min(len(all), maxHeroAgents))
	seen := make(map[string]struct{}, maxHeroAgents)
	push := func(id string) {
		if id == "" || len(out) >= maxHeroAgents {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		if ag, found := conv.FindAgent(id); found {
			seen[ag.ID] = struct{}{}
			out = append(out, ag)
		}
	}
	push(conv.Root.ID)
	if conv.PeakContext.AgentID != "" {
		push(conv.PeakContext.AgentID)
	}
	if conv.ActiveAgentID != "" {
		push(conv.ActiveAgentID)
	}
	for _, ag := range all {
		if len(out) >= maxHeroAgents {
			break
		}
		if _, ok := seen[ag.ID]; !ok {
			seen[ag.ID] = struct{}{}
			out = append(out, ag)
		}
	}
	return out
}

func (a *App) buildHeroContextCard(cx *core.Scope) core.Node {
	// Structural memos prevent NSView teardown/rebuild on live metric updates!
	heroBarsKey := core.NewMemo(cx, func() string {
		conv, vm, ok := a.currentScopeView()
		if !ok {
			return ""
		}
		if vm.isTreeView {
			agents := prioritizedTreeAgents(conv)
			ids := make([]string, len(agents))
			for i, ag := range agents {
				ids[i] = ag.ID
			}
			legendID := a.legendAgentOf(conv, vm).ID
			return "tree|" + conv.ID + "|" + legendID + "|" + strings.Join(ids, ",")
		}
		return "single|" + conv.ID + "|" + vm.activeAgent.ID
	})

	heroLegendKey := core.NewMemo(cx, func() string {
		conv, vm, ok := a.currentScopeView()
		if !ok {
			return ""
		}
		segs := a.legendAgentOf(conv, vm).ContextSegments
		if len(segs) == 0 {
			return ""
		}
		keys := make([]string, len(segs))
		for i, sg := range segs {
			keys[i] = string(sg.Key)
		}
		return strings.Join(keys, ",")
	})

	peakHov := core.NewSignal(cx, false)

	heroRatio := func() float64 {
		conv, vm, ok := a.currentScopeView()
		if !ok {
			return 0
		}
		if vm.isTreeView {
			return conv.PeakContext.Ratio
		}
		return vm.activeAgent.ContextRatio
	}
	heroDanger := func() bool {
		wt := a.settingsSig.Get().ContextWarnThreshold
		return wt > 0 && heroRatio() >= wt
	}

	return core.View{
		TestID: "hero-context-card",
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			return core.Style{
				Direction:  core.Column,
				Width:      core.Pct(100),
				Background: pal.SidebarBg,
				Padding:    core.Edges{Top: 14, Right: 20, Bottom: 14, Left: 20},
				Gap:        8,
				FlexShrink: core.NoShrink,
			}
		},
		Children: []core.Node{
			// Full-width top header line: flush-left title + right peak watermark jump.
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
										SVG: theme.IconContext,
										StyleFunc: func() core.Style {
											col := a.palette(cx).Ink2
											if heroDanger() {
												col = a.palette(cx).Danger
											}
											return core.Style{Width: core.Pt(15), Height: core.Pt(15), Color: col, FlexShrink: core.NoShrink}
										},
									},
									core.Text{
										ContentFunc: func() string { return a.tr().ContextWindow },
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   12,
												FontWeight: core.FontWeightSemibold,
												Color:      a.palette(cx).Ink1,
												WhiteSpace: core.WhiteSpaceNoWrap,
											}
										},
									},
							// Inline hover readout pill when inspecting a colored segment.
							core.Show{
								When: func() bool {
									conv, vm, ok := a.currentScopeView()
									if !ok {
										return false
									}
									idx := a.hoverCtxSegIdxSig.Get()
									segs := a.legendAgentOf(conv, vm).ContextSegments
									return idx >= 0 && idx < len(segs)
								},
								Then: func(cx *core.Scope) core.Node {
									return core.View{
										TestID: "ctx-hover-pill",
										StyleFunc: func() core.Style {
											return core.Style{
												Direction:    core.Row,
												Padding:      core.Symmetric(2, 8),
												CornerRadius: 999,
												Background:   a.palette(cx).SegBg,
												Gap:          5,
												AlignItems:   core.AlignCenter,
												FlexShrink:   core.Shrink(1),
												MinWidth:     core.Pt(0),
											}
										},
										Children: []core.Node{
											core.View{
												StyleFunc: func() core.Style {
													conv, vm, ok := a.currentScopeView()
													if !ok {
														return core.Style{}
													}
													idx := a.hoverCtxSegIdxSig.Get()
													segs := a.legendAgentOf(conv, vm).ContextSegments
													col := a.palette(cx).Accent
													if idx >= 0 && idx < len(segs) {
														col = theme.SegmentColor(a.palette(cx), segs[idx].Key)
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
												MaxLines: 1,
												ContentFunc: func() string {
													conv, vm, ok := a.currentScopeView()
													if !ok {
														return ""
													}
													idx := a.hoverCtxSegIdxSig.Get()
													ag := a.legendAgentOf(conv, vm)
													if idx < 0 || idx >= len(ag.ContextSegments) {
														return ""
													}
													tr := a.tr()
													seg := ag.ContextSegments[idx]
													sharePct := 0.0
													if ag.ContextLimit > 0 {
														sharePct = float64(seg.Tokens) / float64(ag.ContextLimit) * 100
													}
													lbl := fmt.Sprintf("%s %s (%.1f%%)", tr.SegmentLabel(seg.Key), theme.FormatTokensK(seg.Tokens), sharePct)
													if len(seg.SubItems) > 1 {
														var sb strings.Builder
														sb.WriteString(lbl)
														for _, sub := range seg.SubItems {
															if sub.Tokens <= 0 {
																continue
															}
															sb.WriteString(" · ")
															sb.WriteString(tr.SegmentSubLabel(sub.Key))
															sb.WriteByte(' ')
															sb.WriteString(theme.FormatTokensK(sub.Tokens))
														}
														return sb.String()
													}
													return lbl
												},
												StyleFunc: func() core.Style {
													return core.Style{
														FontSize:    10.5,
														FontWeight:  core.FontWeightMedium,
														FontVariant: core.FontTabularNums,
														Color:       a.palette(cx).Ink1,
													}
												},
											},
										},
									}
								},
							},
						},
					},
					// Right: Clickable Peak Watermark (in Tree View) / Single-node percentage + token fraction.
					core.View{
						TestID: "hero-peak-btn",
						Role:   core.RoleButton,
						LabelFunc: func() string {
							conv, vm, ok := a.currentScopeView()
							if ok && vm.isTreeView && conv.PeakContext.AgentID != "" {
								return a.tr().PeakJumpTip
							}
							return a.tr().ContextWindow
						},
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							conv, vm, ok := a.currentScopeView()
							clickable := ok && vm.isTreeView && conv.PeakContext.AgentID != ""
							st := core.Style{
								Direction:    core.Row,
								Gap:          6,
								AlignItems:   core.AlignCenter,
								Padding:      core.Symmetric(2, 6),
								Margin:       core.Edges{Top: -2, Right: -6, Bottom: -2, Left: 0},
								CornerRadius: 8,
								FlexShrink:   core.NoShrink,
							}
							if clickable {
								st.Cursor = core.CursorPointer
								if peakHov.Get() {
									st.Background = pal.SegBg
								}
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { peakHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { peakHov.Set(false) },
						OnPress: func(core.PressEvent) {
							conv, vm, ok := a.currentScopeView()
							if ok && vm.isTreeView && conv.PeakContext.AgentID != "" {
								a.FocusAgent(conv.PeakContext.AgentID)
							}
						},
						Children: []core.Node{
							theme.ContextRingGauge{
								TestID:  "hero-ring-gauge",
								Palette: func() theme.Palette { return a.palette(cx) },
								Size:    20,
								Ratio: func() float32 {
									_ = a.animTickSig.Get()
									return float32(a.springs.Value("heroCtxPct", heroRatio()*100) / 100.0)
								},
								Warn: heroDanger,
							},
							core.Show{
								When: func() bool {
									_, vm, ok := a.currentScopeView()
									return ok && vm.isTreeView
								},
								Then: func(cx *core.Scope) core.Node {
									return core.Text{
										ContentFunc: func() string { return a.tr().PeakWatermark },
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   11,
												Color:      a.palette(cx).Ink3,
												Padding:    core.Edges{Bottom: 2.5},
												WhiteSpace: core.WhiteSpaceNoWrap,
											}
										},
									}
								},
							},
							core.Text{
								ContentFunc: func() string {
									_ = a.animTickSig.Get()
									conv, vm, ok := a.currentScopeView()
									if !ok {
										return "0.0%"
									}
									fallback := vm.activeAgent.ContextRatio * 100
									if vm.isTreeView {
										fallback = conv.PeakContext.Ratio * 100
									}
									return theme.FormatPct(a.springs.Value("heroCtxPct", fallback))
								},
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									lm := a.layoutMetrics(cx)
									conv, vm, ok := a.currentScopeView()
									peakRatio := 0.0
									if ok {
										if vm.isTreeView {
											peakRatio = conv.PeakContext.Ratio
										} else {
											peakRatio = vm.activeAgent.ContextRatio
										}
									}
									warnT := a.settingsSig.Get().ContextWarnThreshold
									col := pal.Ink1
									if warnT > 0 && peakRatio >= warnT {
										col = pal.Danger
									}
									return core.Style{
										FontSize:      lm.heroPctSize,
										FontWeight:    core.FontWeightSemibold,
										LetterSpacing: -0.3,
										FontVariant:   core.FontTabularNums,
										Color:         col,
										WhiteSpace:    core.WhiteSpaceNoWrap,
									}
								},
							},
							core.Text{
								ContentFunc: func() string {
									conv, vm, ok := a.currentScopeView()
									if !ok {
										return ""
									}
									if vm.isTreeView {
										return theme.ShortName(a.tr().AgentName(conv.PeakContext.AgentID, conv.PeakContext.AgentName), 22)
									}
									return fmt.Sprintf("%s / %s", theme.FormatTokensK(vm.activeAgent.ContextUsed), theme.FormatTokensK(vm.activeAgent.ContextLimit))
								},
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									conv, vm, ok := a.currentScopeView()
									col := pal.Ink2
									if ok && vm.isTreeView && conv.PeakContext.AgentID != "" && peakHov.Get() {
										col = pal.Accent
									}
									return core.Style{
										FontSize:    12,
										FontVariant: core.FontTabularNums,
										Color:       col,
										Padding:     core.Edges{Bottom: 2},
										WhiteSpace:  core.WhiteSpaceNoWrap,
									}
								},
							},
							core.Show{
								When: func() bool {
									conv, vm, ok := a.currentScopeView()
									return ok && vm.isTreeView && conv.PeakContext.AgentID != "" && peakHov.Get()
								},
								Then: func(cx *core.Scope) core.Node {
									return core.Icon{
										SVG: theme.IconChevronRight,
										StyleFunc: func() core.Style {
											return core.Style{
												Width:      core.Pt(11),
												Height:     core.Pt(11),
												Color:      a.palette(cx).Accent,
												Margin:     core.Edges{Bottom: 3},
												FlexShrink: core.NoShrink,
											}
										},
									}
								},
							},
						},
					},
				},
			},
			// Full-width flush-left segmented bars + legend.
			// Progress bar(s): keyed by structural memo so snapshot ticks update reactively in-place!
			core.Dynamic(func(cx *core.Scope) core.Node {
				key := heroBarsKey.Get()
				if key == "" {
					return nil
				}
				parts := strings.SplitN(key, "|", 4)
				if parts[0] == "tree" && len(parts) == 4 {
					legendID := parts[2]
					ids := strings.Split(parts[3], ",")
					rows := make([]core.Node, 0, len(ids))
					for idx, id := range ids {
						if id == "" {
							continue
						}
						rows = append(rows, a.buildTreeContextRow(cx, id, idx, legendID))
					}
					list := core.View{
						TestID: "hero-ctx-bars-tree",
						Style: core.Style{
							Direction: core.Column,
							Width:     core.Pct(100),
							Gap:       2,
						},
						Children: rows,
					}
					if len(ids) > 4 {
						return core.Scroll{
							TestID:   "hero-ctx-scroll",
							Style:    core.Style{Width: core.Pct(100), Height: core.Pt(108)},
							Children: []core.Node{list},
						}
					}
					return list
				}

				agID := ""
				if len(parts) >= 3 {
					agID = parts[2]
				}
				agentOf := func() (model.ConversationSnapshot, model.AgentNode, bool) {
					conv, ok := a.currentConversation()
					if !ok {
						return model.ConversationSnapshot{}, model.AgentNode{}, false
					}
					ag, found := conv.FindAgent(agID)
					return conv, ag, found
				}
				return theme.SegmentedContextBar{
					TestID:  "bar-single-" + agID,
					Palette: func() theme.Palette { return a.palette(cx) },
					TotalRatio: func() float32 {
						_, ag, ok := agentOf()
						if !ok {
							return 0
						}
						return float32(ag.ContextRatio)
					},
					Segments: func() []model.ContextSegment {
						_, ag, ok := agentOf()
						if !ok {
							return nil
						}
						return ag.ContextSegments
					},
					Height:  func() core.Points { return a.layoutMetrics(cx).heroBarH },
					Opacity: 1.0,
					Shimmer: func() bool {
						conv, ag, ok := agentOf()
						return ok && conv.Running && conv.ActiveAgentID == ag.ID && !cx.Env().ReduceMotion()
					},
					WarnBorder: func() bool {
						_, ag, ok := agentOf()
						if !ok {
							return false
						}
						wt := a.settingsSig.Get().ContextWarnThreshold
						return wt > 0 && ag.ContextRatio >= wt
					},
					HighlightIdx: a.hoverCtxSegIdxSig.Get,
					OnHoverSeg:   func(idx int) { a.hoverCtxSegIdxSig.Set(idx) },
					Tick:         a.shimmerPhase,
				}
			}),
			// Compact macOS-Storage-style legend row right below the bar (keyed by segment structure).
			core.Dynamic(func(cx *core.Scope) core.Node {
				key := heroLegendKey.Get()
				if key == "" {
					return nil
				}
				segKeys := strings.Split(key, ",")
				items := make([]core.Node, 0, len(segKeys))
				for i, sk := range segKeys {
					idx := i
					segKey := model.ContextSegmentKey(sk)
					items = append(items, core.View{
						TestID: fmt.Sprintf("ctx-leg-%d", idx),
						StyleFunc: func() core.Style {
							st := core.Style{
								Direction:    core.Row,
								Gap:          5,
								Padding:      core.Symmetric(2, 5),
								CornerRadius: 6,
								AlignItems:   core.AlignCenter,
								Cursor:       core.CursorPointer,
							}
							if a.hoverCtxSegIdxSig.Get() == idx {
								st.Background = a.palette(cx).SegBg
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { a.hoverCtxSegIdxSig.Set(idx) },
						OnMouseLeave: func(core.MouseEvent) {
							if a.hoverCtxSegIdxSig.Get() == idx {
								a.hoverCtxSegIdxSig.Set(-1)
							}
						},
						Children: []core.Node{
							core.View{
								StyleFunc: func() core.Style {
									return core.Style{
										Width:        core.Pt(7),
										Height:       core.Pt(7),
										CornerRadius: 3.5,
										Background:   theme.SegmentColor(a.palette(cx), segKey),
										FlexShrink:   core.NoShrink,
									}
								},
							},
							core.Text{
								ContentFunc: func() string { return a.tr().SegmentLabel(segKey) },
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									col := pal.Ink2
									w := core.FontWeightNormal
									if a.hoverCtxSegIdxSig.Get() == idx {
										col = pal.Ink1
										w = core.FontWeightSemibold
									}
									return core.Style{
										FontSize:   10.5,
										FontWeight: w,
										Color:      col,
										WhiteSpace: core.WhiteSpaceNoWrap,
									}
								},
							},
							core.Text{
								ContentFunc: func() string {
									conv, vm, ok := a.currentScopeView()
									if !ok {
										return ""
									}
									segs := a.legendAgentOf(conv, vm).ContextSegments
									if idx < len(segs) {
										return theme.FormatTokensK(segs[idx].Tokens)
									}
									return ""
								},
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									col := pal.Ink3
									w := core.FontWeightNormal
									if a.hoverCtxSegIdxSig.Get() == idx {
										col = pal.Ink1
										w = core.FontWeightSemibold
									}
									return core.Style{
										FontSize:    10.5,
										FontWeight:  w,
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
					TestID: "ctx-legend-row",
					Style: core.Style{
						Direction:  core.Row,
						Width:      core.Pct(100),
						Padding:    core.Edges{Top: 3},
						Margin:     core.Edges{Left: -5},
						Gap:        6,
						AlignItems: core.AlignCenter,
					},
					Children: items,
				}
			}),
		},
	}
}

func (a *App) buildTreeContextRow(cx *core.Scope, agID string, idx int, legendID string) core.Node {
	hovered := core.NewSignal(cx, false)
	barOpacity := float32(1.0)
	if idx > 0 {
		barOpacity = 0.86
	}
	isLegend := agID == legendID
	agentOf := func() (model.ConversationSnapshot, model.AgentNode, bool) {
		conv, ok := a.currentConversation()
		if !ok {
			return model.ConversationSnapshot{}, model.AgentNode{}, false
		}
		ag, found := conv.FindAgent(agID)
		return conv, ag, found
	}
	dispName := func() string {
		_, ag, ok := agentOf()
		if !ok {
			return agID
		}
		return a.tr().AgentName(agID, ag.Name)
	}

	return core.View{
		TestID:    "ctx-row-" + agID,
		Role:      core.RoleButton,
		LabelFunc: dispName,
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:    core.Column,
				Width:        core.Pct(100),
				Padding:      core.Symmetric(2, 6),
				Margin:       core.Symmetric(0, -6),
				CornerRadius: 8,
				Gap:          2,
				Cursor:       core.CursorPointer,
			}
			if hovered.Get() {
				if pal.Dark {
					st.Background = theme.WithAlpha(pal.Ink1, 0.07)
				} else {
					st.Background = theme.WithAlpha(pal.Ink1, 0.045)
				}
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
		OnPress:      func(core.PressEvent) { a.FocusAgent(agID) },
		OnContextMenu: func(e core.ContextMenuEvent) {
			a.showAgentContextMenu(cx, agID, e.PagePosition)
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
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        4,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
						},
						Children: []core.Node{
							core.Text{
								MaxLines:    1,
								ContentFunc: dispName,
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									col := pal.Ink2
									if hovered.Get() {
										col = pal.Accent
									}
									return core.Style{
										FontSize:   11,
										FontWeight: core.FontWeightMedium,
										Color:      col,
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
					core.Text{
						ContentFunc: func() string {
							_, ag, ok := agentOf()
							if !ok {
								return ""
							}
							return fmt.Sprintf("%s / %s · %.1f%%", theme.FormatTokensK(ag.ContextUsed), theme.FormatTokensK(ag.ContextLimit), ag.ContextRatio*100)
						},
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							wt := a.settingsSig.Get().ContextWarnThreshold
							_, ag, _ := agentOf()
							col := pal.Ink2
							if wt > 0 && ag.ContextRatio >= wt {
								col = pal.Danger
							}
							return core.Style{
								FontSize:    11,
								FontVariant: core.FontTabularNums,
								Color:       col,
								WhiteSpace:  core.WhiteSpaceNoWrap,
							}
						},
					},
				},
			},
			theme.SegmentedContextBar{
				TestID:  "bar-" + agID,
				Palette: func() theme.Palette { return a.palette(cx) },
				TotalRatio: func() float32 {
					_, ag, ok := agentOf()
					if !ok {
						return 0
					}
					return float32(ag.ContextRatio)
				},
				Segments: func() []model.ContextSegment {
					_, ag, ok := agentOf()
					if !ok {
						return nil
					}
					return ag.ContextSegments
				},
				Height:  func() core.Points { return 5 },
				Opacity: barOpacity,
				Shimmer: func() bool {
					conv, _, ok := agentOf()
					return ok && conv.Running && conv.ActiveAgentID == agID && !cx.Env().ReduceMotion()
				},
				WarnBorder: func() bool { return false },
				HighlightIdx: func() int {
					if isLegend {
						return a.hoverCtxSegIdxSig.Get()
					}
					return -1
				},
				OnHoverSeg: func(segIdx int) {
					if isLegend {
						a.hoverCtxSegIdxSig.Set(segIdx)
					}
				},
				Tick: a.shimmerPhase,
			},
		},
	}
}
