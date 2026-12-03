package desktop

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

const (
	sidebarWidth = core.Points(248)
	rootRowH     = core.Points(44)
	subRowH      = core.Points(40)
	treeRowGap   = core.Points(2)
)

func (a *App) buildSidebar(cx *core.Scope) core.Node {
	return core.View{
		TestID: "sidebar",
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			lm := a.layoutMetrics(cx)
			sideW := lm.sidebarW
			if sideW <= 0 {
				sideW = sidebarWidth
			}
			return theme.GlassSidebarStyle(pal, sideW)
		},
		Children: []core.Node{
			// Top section: brand, 4-view mission nav, parallel live sessions, quick active scope.
			core.View{
				TestID: "sidebar-top",
				Style: core.Style{
					Direction:  core.Column,
					Gap:        10,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
				},
				Children: []core.Node{
					a.buildSidebarHeader(cx),
					a.buildMissionNav(cx),
					core.Show{
						When: func() bool {
							_, ok := a.currentConversation()
							return ok
						},
						Then: func(cx *core.Scope) core.Node {
							return core.Scroll{
								TestID: "sidebar-body-scroll",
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
											Gap:       10,
											Padding:   core.Edges{Bottom: 8},
										},
										Children: []core.Node{
											a.buildParallelSessionsStrip(cx),
											a.buildQuickScopeSection(cx),
										},
									},
								},
							}
						},
						Else: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "sidebar-no-conv",
								Style:  core.Style{Padding: core.Symmetric(10, 6)},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().NoActiveSession },
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize: 11.5,
												Color:    a.palette(cx).Ink3,
											}
										},
									},
								},
							}
						},
					},
				},
			},
			a.buildSidebarFooter(cx),
		},
	}
}

func (a *App) buildMissionNav(cx *core.Scope) core.Node {
	navItem := func(testID string, view ActiveView, icon *core.SVG, label func() string, badge func() (string, bool)) core.Node {
		hov := core.NewSignal(cx, false)
		active := func() bool { return a.activeViewSig.Get() == view }
		return core.View{
			TestID:    testID,
			Role:      core.RoleButton,
			Selected:  active,
			LabelFunc: label,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					Padding:        core.Symmetric(7, 9),
					CornerRadius:   10,
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            8,
					Cursor:         core.CursorPointer,
				}
				if active() {
					st.Background = pal.AccentSoft
					st.BorderWidth = 0.75
					st.BorderColor = theme.WithAlpha(pal.Accent, 0.20)
				} else if hov.Get() {
					st.Background = pal.SegBg
				}
				return st
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress: func(core.PressEvent) {
				if view == ViewHistory {
					a.ToggleSubView(ViewHistory)
					return
				}
				a.SetActiveView(view)
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
					Children: []core.Node{
						core.Icon{
							SVG: icon,
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								col := pal.Ink3
								if active() {
									col = pal.Accent
								} else if hov.Get() {
									col = pal.Ink2
								}
								return core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: col, FlexShrink: core.NoShrink}
							},
						},
						core.Text{
							ContentFunc: label,
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								col := pal.Ink2
								w := core.FontWeightMedium
								if active() {
									col = pal.Ink1
									w = core.FontWeightSemibold
								} else if hov.Get() {
									col = pal.Ink1
								}
								return core.Style{FontSize: 12.5, FontWeight: w, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
							},
						},
					},
				},
				core.Show{
					When: func() bool {
						if badge == nil {
							return false
						}
						txt, _ := badge()
						return txt != ""
					},
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								_, accent := badge()
								bg := pal.SegBg
								if accent {
									bg = pal.AccentSoft
								}
								return core.Style{
									Padding:      core.Symmetric(1, 6),
									CornerRadius: 999,
									Background:   bg,
									FlexShrink:   core.NoShrink,
								}
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										txt, _ := badge()
										return txt
									},
									StyleFunc: func() core.Style {
										pal := a.palette(cx)
										_, accent := badge()
										col := pal.Ink3
										if accent {
											col = pal.Accent
										}
										return core.Style{
											FontSize:    10,
											FontWeight:  core.FontWeightSemibold,
											FontVariant: core.FontTabularNums,
											Color:       col,
											WhiteSpace:  core.WhiteSpaceNoWrap,
										}
									},
								},
							},
						}
					},
				},
			},
		}
	}

	return core.View{
		TestID: "mission-nav",
		StyleFunc: func() core.Style {
			return core.Style{
				Direction:    core.Column,
				Width:        core.Pct(100),
				Gap:          2,
				Padding:      core.Edges{Bottom: 8},
				Borders:      core.Edges{Bottom: 1},
				BorderColors: core.EdgeColors{Bottom: a.palette(cx).Divider},
			}
		},
		Children: []core.Node{
			navItem("nav-live", ViewLive, theme.IconGauge, func() string { return a.tr().NavOverview }, func() (string, bool) {
				_, _, an, ok := a.currentAnalytics()
				if !ok || len(an.Anomalies) == 0 {
					return "", false
				}
				return fmt.Sprintf("%d", len(an.Anomalies)), true
			}),
			navItem("nav-agents", ViewAgents, theme.IconTree, func() string { return a.tr().NavAgents }, func() (string, bool) {
				conv, _, an, ok := a.currentAnalytics()
				if !ok {
					return "", false
				}
				total := 1 + len(conv.Subagents)
				if an.ActiveCount > 0 {
					return fmt.Sprintf("%d/%d", an.ActiveCount, total), true
				}
				return fmt.Sprintf("%d", total), false
			}),
			navItem("nav-cost", ViewCost, theme.IconCost, func() string { return a.tr().NavCost }, func() (string, bool) {
				_, _, an, ok := a.currentAnalytics()
				if !ok || len(an.Models) == 0 {
					return "", false
				}
				return fmt.Sprintf("%d", len(an.Models)), false
			}),
			navItem("history-nav-btn", ViewHistory, theme.IconBarChart, func() string { return a.tr().NavHistory }, nil),
		},
	}
}

func (a *App) buildParallelSessionsStrip(cx *core.Scope) core.Node {
	sessListKey := core.NewMemo(cx, func() string {
		snap := a.snapSig.Get()
		if len(snap.Conversations) == 0 {
			return ""
		}
		limit := 4
		if len(snap.Conversations) < limit {
			limit = len(snap.Conversations)
		}
		ids := make([]string, limit)
		for i := 0; i < limit; i++ {
			ids[i] = snap.Conversations[i].ID
		}
		return strings.Join(ids, ",")
	})

	return core.View{
		TestID: "parallel-sessions",
		StyleFunc: func() core.Style {
			return core.Style{
				Direction:    core.Column,
				Width:        core.Pct(100),
				Gap:          4,
				Padding:      core.Edges{Bottom: 8},
				Borders:      core.Edges{Bottom: 1},
				BorderColors: core.EdgeColors{Bottom: a.palette(cx).Divider},
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					Padding:        core.Symmetric(0, 4),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return a.tr().ParallelSessions },
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 10.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink3}
						},
					},
					a.buildSessionSwitcher(cx),
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				key := sessListKey.Get()
				if key == "" {
					return nil
				}
				ids := strings.Split(key, ",")
				rows := make([]core.Node, 0, len(ids))
				for _, cid0 := range ids {
					cid := cid0
					hov := core.NewSignal(cx, false)
					isSelected := func() bool {
						conv, ok := a.currentConversation()
						return ok && conv.ID == cid
					}
					findConv := func() (model.ConversationSnapshot, bool) {
						return a.snapSig.Get().FindConversation(cid)
					}
					rows = append(rows, core.View{
						TestID:   "side-sess-" + cid,
						Role:     core.RoleButton,
						Selected: isSelected,
						LabelFunc: func() string {
							if c, ok := findConv(); ok {
								return c.Title
							}
							return cid
						},
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							st := core.Style{
								Direction:      core.Row,
								Width:          core.Pct(100),
								Padding:        core.Symmetric(6, 8),
								CornerRadius:   9,
								JustifyContent: core.JustifySpaceBetween,
								AlignItems:     core.AlignCenter,
								Gap:            6,
								Cursor:         core.CursorPointer,
							}
							if isSelected() {
								st.Background = pal.SegPill
								st.BorderWidth = 0.75
								st.BorderColor = pal.RimEdge
								st.Shadows = []core.BoxShadow{{Offset: core.Point{Y: 1}, Blur: 4, Color: pal.ShadowPill}}
							} else if hov.Get() {
								st.Background = pal.SegBg
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
						OnPress:      func(core.PressEvent) { a.FocusConversation(cid, true) },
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
									theme.StatusDot{
										Size: 6,
										Color: func() core.Color {
											pal := a.palette(cx)
											if c, ok := findConv(); ok && c.Running {
												return pal.Accent
											}
											return pal.DotIdle
										},
										Breathing: func() bool {
											c, ok := findConv()
											return ok && c.Running
										},
										Phase: a.breathingPhase,
									},
									core.View{
										Style: core.Style{
											Direction:  core.Column,
											FlexGrow:   1,
											FlexShrink: core.Shrink(1),
											MinWidth:   core.Pt(0),
											Gap:        1,
										},
										Children: []core.Node{
											core.Text{
												MaxLines: 1,
												ContentFunc: func() string {
													if c, ok := findConv(); ok {
														return c.Title
													}
													return cid
												},
												StyleFunc: func() core.Style {
													w := core.FontWeightNormal
													if isSelected() {
														w = core.FontWeightSemibold
													}
													return core.Style{FontSize: 11.5, FontWeight: w, Color: a.palette(cx).Ink1}
												},
											},
											core.Text{
												MaxLines: 1,
												ContentFunc: func() string {
													c, ok := findConv()
													if !ok {
														return ""
													}
													if len(c.Subagents) == 0 {
														return a.tr().SingleAgent
													}
													return fmt.Sprintf(a.tr().RootAndSubs, len(c.Subagents))
												},
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 9.5, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3}
												},
											},
										},
									},
								},
							},
							core.Text{
								ContentFunc: func() string {
									if c, ok := findConv(); ok {
										return theme.FormatUSD(c.TreeMetrics.SessionCostUSD)
									}
									return ""
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    11,
										FontWeight:  core.FontWeightMedium,
										FontVariant: core.FontTabularNums,
										Color:       a.palette(cx).Ink2,
										WhiteSpace:  core.WhiteSpaceNoWrap,
										FlexShrink:  core.NoShrink,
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
	}
}

func (a *App) buildQuickScopeSection(cx *core.Scope) core.Node {
	// Show Whole Tree + Root + up to 4 live/top subagents in the sidebar;
	// full 500+ swarm exploration lives in the dedicated Agents view (⌘2).
	quickKey := core.NewMemo(cx, func() string {
		conv, _, an, ok := a.currentAnalytics()
		if !ok {
			return ""
		}
		var subIDs []string
		seen := make(map[string]bool, 6)
		addFrom := func(list []model.AgentNode) {
			for _, ag := range list {
				if ag.ID == conv.Root.ID || seen[ag.ID] {
					continue
				}
				seen[ag.ID] = true
				subIDs = append(subIDs, ag.ID)
				if len(subIDs) >= 4 {
					return
				}
			}
		}
		// Surface live active subagents first, then top up to 4 with most recent subagents.
		addFrom(an.ActiveFleet)
		if len(subIDs) < 4 {
			addFrom(an.RecentFleet)
		}
		// Ensure focused subagent stays visible if user drilled into an older one.
		sc := a.scopeSig.Get()
		if sc != scopeAll && sc != conv.Root.ID {
			found := false
			for _, id := range subIDs {
				if id == sc {
					found = true
					break
				}
			}
			if !found {
				if _, ok := conv.FindAgent(sc); ok {
					subIDs = append([]string{sc}, subIDs...)
				}
			}
		}
		return fmt.Sprintf("%s|%s|%d|%s", conv.ID, conv.Root.ID, len(conv.Subagents), strings.Join(subIDs, ","))
	})

	allBtnHov := core.NewSignal(cx, false)

	return core.View{
		TestID: "agent-tree-section",
		Style: core.Style{
			Direction: core.Column,
			Width:     core.Pct(100),
			Gap:       4,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Padding:        core.Symmetric(0, 4),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return a.tr().AgentStructure },
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 10.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink3}
						},
					},
					core.Text{
						ContentFunc: func() string {
							conv, ok := a.currentConversation()
							if !ok || len(conv.Subagents) == 0 {
								return a.tr().RootOnly
							}
							return fmt.Sprintf(a.tr().RootAndSubs, len(conv.Subagents))
						},
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 10, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3}
						},
					},
				},
			},
			core.Show{
				When: func() bool {
					conv, ok := a.currentConversation()
					return ok && len(conv.Subagents) > 0
				},
				Then: func(cx *core.Scope) core.Node {
					return a.buildCombinedNode(cx)
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				key := quickKey.Get()
				if key == "" {
					return nil
				}
				parts := strings.SplitN(key, "|", 4)
				if len(parts) < 4 {
					return nil
				}
				rootID := parts[1]
				var subCount int
				_, _ = fmt.Sscanf(parts[2], "%d", &subCount)
				var subIDs []string
				if parts[3] != "" {
					subIDs = strings.Split(parts[3], ",")
				}
				nodes := make([]core.Node, 0, 2+len(subIDs))
				nodes = append(nodes, a.buildAgentRow(cx, rootID, true, subCount == 0, 0))
				for _, id := range subIDs {
					nodes = append(nodes, a.buildAgentRow(cx, id, false, false, 8))
				}
				if subCount > len(subIDs) {
					total := 1 + subCount
					nodes = append(nodes, core.View{
						TestID:    "sidebar-all-agents-btn",
						Role:      core.RoleButton,
						LabelFunc: func() string { return fmt.Sprintf(a.tr().ViewAllAgentsFmt, total) },
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							st := core.Style{
								Direction:      core.Row,
								Width:          core.Pct(100),
								Padding:        core.Symmetric(5, 8),
								Margin:         core.Edges{Top: 2},
								CornerRadius:   8,
								JustifyContent: core.JustifyCenter,
								AlignItems:     core.AlignCenter,
								Cursor:         core.CursorPointer,
							}
							if allBtnHov.Get() {
								st.Background = pal.AccentSoft
							} else {
								st.Background = theme.ScaleAlpha(pal.SegBg, 0.7)
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { allBtnHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { allBtnHov.Set(false) },
						OnPress:      func(core.PressEvent) { a.SetActiveView(ViewAgents) },
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return fmt.Sprintf(a.tr().ViewAllAgentsFmt, total) },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    11,
										FontWeight:  core.FontWeightMedium,
										FontVariant: core.FontTabularNums,
										Color:       a.palette(cx).Accent,
									}
								},
							},
						},
					})
				}
				return core.View{
					Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 2},
					Children: nodes,
				}
			}),
		},
	}
}

func (a *App) buildSidebarHeader(cx *core.Scope) core.Node {
	badgeHovered := core.NewSignal(cx, false)

	return core.View{
		TestID:  "sidebar-hdr",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			bar := nsgodesktop.TitleBar(cx)
			topInset := core.Points(0)
			if bar.Left > 0 && bar.Top > 0 {
				// Keep clear of macOS traffic lights seated inside the floating sidebar.
				topInset = max(core.Points(0), bar.Top-18)
			}
			return core.Style{
				Direction:      core.Row,
				Padding:        core.Edges{Top: topInset, Right: 2, Bottom: 0, Left: 2},
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
			}
		},
		Children: []core.Node{
			// Brand-new miniature obsidian-sapphire Liquid Glass orbital emblem + brand mark.
			core.View{
				TestID: "brand-mark",
				Style: core.Style{
					Direction:  core.Row,
					Gap:        7,
					AlignItems: core.AlignCenter,
				},
				Children: []core.Node{
					theme.BrandEmblem{
						TestID:    "brand-dot",
						Size:      21,
						Breathing: func() bool { return a.snapSig.Get().RunningCount > 0 },
						Phase:     a.breathingPhase,
					},
					core.Text{
						Content: "Antigravity",
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:      13,
								FontWeight:    core.FontWeightSemibold,
								LetterSpacing: -0.2,
								Color:         a.palette(cx).Ink1,
								WhiteSpace:    core.WhiteSpaceNoWrap,
							}
						},
					},
				},
			},
			// Multi-conversation concurrency badge: ONLY visible when > 1 running conversation.
			core.Show{
				When: func() bool { return a.snapSig.Get().RunningCount > 1 },
				Then: func(cx *core.Scope) core.Node {
					badgeText := func() string {
						return fmt.Sprintf(a.tr().RunningBadge, a.snapSig.Get().RunningCount)
					}
					return core.View{
						TestID:    "concurrent-badge",
						Role:      core.RoleButton,
						LabelFunc: badgeText,
						StyleFunc: func() core.Style {
							_ = a.animTickSig.Get()
							pal := a.palette(cx)
							pulseAlpha := a.badgePulse.Alpha(cx.Now())
							st := core.Style{
								Direction:    core.Row,
								Gap:          5,
								AlignItems:   core.AlignCenter,
								Padding:      core.Symmetric(3, 8),
								CornerRadius: 999,
								Background:   pal.AccentSoft,
								Cursor:       core.CursorPointer,
							}
							if badgeHovered.Get() || a.sessionPopoverSig.Get() {
								st.Background = theme.WithAlpha(pal.Accent, 0.22)
							}
							if pulseAlpha > 0.01 {
								st.BorderWidth = 1
								st.BorderColor = theme.WithAlpha(pal.Accent, pulseAlpha*0.65)
							}
							return st
						},
						OnMouseEnter: func(core.MouseEvent) { badgeHovered.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { badgeHovered.Set(false) },
						OnPress: func(core.PressEvent) {
							open := !a.sessionPopoverSig.Get()
							a.sessionPopoverSig.Set(open)
							if open {
								a.settingsPopoverSig.Set(false)
							}
						},
						Children: []core.Node{
							theme.StatusDot{
								TestID:    "conc-dot",
								Size:      5.5,
								Color:     func() core.Color { return a.palette(cx).Accent },
								Breathing: func() bool { return true },
								Phase:     a.breathingPhase,
							},
							core.Text{
								ContentFunc: badgeText,
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    10.5,
										FontWeight:  core.FontWeightSemibold,
										FontVariant: core.FontTabularNums,
										Color:       a.palette(cx).Accent,
										WhiteSpace:  core.WhiteSpaceNoWrap,
									}
								},
							},
						},
					}
				},
			},
		},
	}
}

func (a *App) buildCombinedNode(cx *core.Scope) core.Node {
	hovered := core.NewSignal(cx, false)
	isActive := func() bool {
		return a.activeViewSig.Get() == ViewLive && a.scopeSig.Get() == scopeAll
	}

	return core.View{
		TestID:    "node-combined",
		Role:      core.RoleButton,
		Selected:  isActive,
		LabelFunc: func() string { return a.tr().WholeTree },
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(9, 11),
				CornerRadius:   13,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            8,
				Cursor:         core.CursorPointer,
			}
			if isActive() {
				st.Background = pal.SegPill
				st.BorderWidth = 1
				st.BorderColor = pal.RimEdge
				st.Shadows = []core.BoxShadow{
					{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
					{Offset: core.Point{Y: 2}, Blur: 10, Color: pal.ShadowPill},
				}
			} else if hovered.Get() {
				st.Background = pal.CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
		OnPress:      func(core.PressEvent) { a.FocusAgent(scopeAll) },
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					Gap:        9,
					AlignItems: core.AlignCenter,
				},
				Children: []core.Node{
					core.Icon{
						SVG: theme.IconTree,
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := pal.Ink2
							if isActive() {
								col = pal.Accent
							}
							return core.Style{
								Width:      core.Pt(15),
								Height:     core.Pt(15),
								FlexShrink: core.NoShrink,
								Color:      col,
							}
						},
					},
					core.Text{
						MaxLines:    1,
						ContentFunc: func() string { return a.tr().WholeTree },
						StyleFunc: func() core.Style {
							return core.Style{
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinWidth:   core.Pt(0),
								FontSize:   12,
								FontWeight: core.FontWeightSemibold,
								Color:      a.palette(cx).Ink1,
							}
						},
					},
				},
			},
			core.Text{
				ContentFunc: func() string {
					if conv, ok := a.currentConversation(); ok {
						return theme.FormatUSD(conv.TreeMetrics.SessionCostUSD)
					}
					return theme.FormatUSD(0)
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
		},
	}
}

func (a *App) filteredSubagents(conv model.ConversationSnapshot) []model.AgentNode {
	if len(conv.Subagents) == 0 {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(a.agentQuerySig.Get()))
	filter := a.agentFilterSig.Get()
	sortBy := a.agentSortSig.Get()
	warnT := a.settingsSig.Get().ContextWarnThreshold
	if warnT <= 0 {
		warnT = 0.80
	}

	out := make([]model.AgentNode, 0, len(conv.Subagents))
	for _, sub := range conv.Subagents {
		switch filter {
		case "active":
			if !sub.Active && !(conv.Running && conv.ActiveAgentID == sub.ID) {
				continue
			}
		case "warn":
			if sub.ContextRatio < warnT {
				continue
			}
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(sub.Name), q) &&
				!strings.Contains(strings.ToLower(sub.ModelDisplay), q) &&
				!strings.Contains(strings.ToLower(sub.ID), q) {
				continue
			}
		}
		out = append(out, sub)
	}

	switch sortBy {
	case "cost":
		sort.SliceStable(out, func(i, j int) bool {
			return out[i].Metrics.SessionCostUSD > out[j].Metrics.SessionCostUSD
		})
	case "ctx":
		sort.SliceStable(out, func(i, j int) bool {
			return out[i].ContextRatio > out[j].ContextRatio
		})
	}
	return out
}

func (a *App) buildSidebarSplitter(cx *core.Scope) core.Node {
	hovered := core.NewSignal(cx, false)
	return core.View{
		TestID:    "sidebar-splitter",
		LabelFunc: func() string { return a.tr().SidebarSplitterTip },
		StyleFunc: func() core.Style {
			lm := a.layoutMetrics(cx)
			w := lm.layoutGap
			if w < 10 {
				w = 10
			}
			return core.Style{
				Width:          core.Pt(w),
				Height:         core.Pct(100),
				FlexShrink:     core.NoShrink,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Cursor:         core.CursorColResize,
			}
		},
		OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
		OnMouseDown: func(e core.MouseButtonEvent) {
			if e.Clicks >= 2 {
				a.sidebarWidthSig.Set(sidebarWidth)
				a.sidebarDraggingSig.Set(false)
				a.updateSettingsField(func(s *model.Settings) {
					s.SidebarWidth = 0
				})
				return
			}
			a.sidebarDragStartX = e.PagePosition.X
			a.sidebarDragStartW = a.sidebarWidthSig.Get()
			a.sidebarDraggingSig.Set(true)
		},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					dragging := a.sidebarDraggingSig.Get()
					hov := hovered.Get()
					col := core.Transparent
					w := core.Points(3)
					h := core.Points(38)
					if dragging {
						col = pal.Accent
						w = 3.5
						h = 68
					} else if hov {
						col = theme.WithAlpha(pal.Accent, 0.55)
						h = 52
					}
					return core.Style{
						Width:        core.Pt(w),
						Height:       core.Pt(h),
						CornerRadius: 2,
						Background:   col,
					}
				},
			},
		},
	}
}

func (a *App) showAgentContextMenu(cx *core.Scope, agID string, at core.Point) {
	tr := a.tr()
	isWarnFilter := a.agentFilterSig.Get() == "warn"
	filterLabel := tr.CtxMenuFilterWarn
	if isWarnFilter {
		filterLabel = tr.CtxMenuShowAllAgents
	}
	items := []nsgodesktop.MenuItem{
		{
			Label: tr.CtxMenuFocusAgent,
			OnSelect: func() {
				a.FocusAgent(agID)
			},
		},
		{
			Label: tr.CtxMenuInspectAgent,
			OnSelect: func() {
				a.OpenInspectorForAgent(agID)
			},
		},
		{
			Label: tr.CtxMenuCopyAgent,
			OnSelect: func() {
				a.copyAgentReport(cx, agID)
			},
		},
		{Separator: true},
		{
			Label: filterLabel,
			OnSelect: func() {
				if isWarnFilter {
					a.agentFilterSig.Set("all")
				} else {
					a.agentFilterSig.Set("warn")
				}
			},
		},
		{
			Label: tr.CtxMenuWholeTree,
			OnSelect: func() {
				a.FocusAgent(scopeAll)
			},
		},
	}
	nsgodesktop.PopupMenu(cx, items, at, nil)
}

func (a *App) buildAgentTopologyTree(cx *core.Scope) core.Node {
	// Partition filtered subagents into running (active), danger (warn), and normal,
	// capped to sidebarPageLimitSig so even 400+ subagent sessions stay instant.
	sidebarPlan := func(conv model.ConversationSnapshot) (activeIDs []string, warnIDs []string, normalIDs []string, totalNormal int, hasSubs bool) {
		hasSubs = len(conv.Subagents) > 0
		subs := a.filteredSubagents(conv)
		if len(subs) == 0 {
			return nil, nil, nil, 0, hasSubs
		}
		warnT := a.settingsSig.Get().ContextWarnThreshold
		if warnT <= 0 {
			warnT = 0.80
		}
		limit := a.sidebarPageLimitSig.Get()
		if limit <= 0 {
			limit = 24
		}
		hasWarn := false
		for _, sub := range subs {
			if sub.ContextRatio >= warnT {
				hasWarn = true
				break
			}
		}
		useGroups := hasWarn || len(conv.Subagents) > 8
		for _, sub := range subs {
			isRunningSub := sub.Active || (conv.Running && conv.ActiveAgentID == sub.ID)
			if useGroups && sub.ContextRatio >= warnT {
				warnIDs = append(warnIDs, sub.ID)
			} else if useGroups && isRunningSub {
				activeIDs = append(activeIDs, sub.ID)
			} else {
				normalIDs = append(normalIDs, sub.ID)
			}
		}
		totalNormal = len(normalIDs)
		if len(normalIDs) > limit {
			normalIDs = normalIDs[:limit]
		}
		return activeIDs, warnIDs, normalIDs, totalNormal, hasSubs
	}

	sidebarTreeKey := core.NewMemo(cx, func() string {
		conv, ok := a.currentConversation()
		if !ok {
			return ""
		}
		activeIDs, warnIDs, normalIDs, totalNormal, hasSubs := sidebarPlan(conv)
		activeCol := "0"
		if a.activeGroupCollapsedSig.Get() {
			activeCol = "1"
		}
		warnCol := "0"
		if a.warnGroupCollapsedSig.Get() {
			warnCol = "1"
		}
		allCol := "0"
		if a.allGroupCollapsedSig.Get() {
			allCol = "1"
		}
		hasSubsStr := "0"
		if hasSubs {
			hasSubsStr = "1"
		}
		return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%d|%s|%s|%s",
			conv.ID, conv.Root.ID, hasSubsStr, activeCol, warnCol, allCol, totalNormal,
			strings.Join(activeIDs, ","), strings.Join(warnIDs, ","), strings.Join(normalIDs, ","),
		)
	})

	groupHeader := func(testID string, collapsed func() bool, accentKind string, labelFunc func() string, onToggle func()) core.Node {
		hov := core.NewSignal(cx, false)
		return core.View{
			TestID:    testID,
			Role:      core.RoleButton,
			LabelFunc: labelFunc,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					Padding:        core.Symmetric(3, 6),
					Margin:         core.Edges{Top: 6, Bottom: 1},
					CornerRadius:   7,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Cursor:         core.CursorPointer,
				}
				if hov.Get() {
					st.Background = pal.SegBg
				}
				return st
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { onToggle() },
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Direction:  core.Row,
						Gap:        5,
						AlignItems: core.AlignCenter,
					},
					Children: []core.Node{
						core.Icon{
							SVGFunc: func() *core.SVG {
								if collapsed() {
									return theme.IconChevronRight
								}
								return theme.IconChevronDown
							},
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								col := pal.Ink3
								switch accentKind {
								case "warn":
									col = pal.Danger
								case "active":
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
							ContentFunc: labelFunc,
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								col := pal.Ink2
								if accentKind == "active" {
									col = pal.Accent
								}
								return core.Style{
									FontSize:    10.5,
									FontWeight:  core.FontWeightSemibold,
									FontVariant: core.FontTabularNums,
									Color:       col,
								}
							},
						},
					},
				},
			},
		}
	}

	microPill := func(id string, active func() bool, label func() string, onPress func()) core.Node {
		hov := core.NewSignal(cx, false)
		return core.View{
			TestID:    id,
			Role:      core.RoleButton,
			Selected:  active,
			LabelFunc: label,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{
					Padding:      core.Symmetric(2, 5),
					CornerRadius: 6,
					Cursor:       core.CursorPointer,
				}
				if active() {
					st.Background = pal.SegBg
				} else if hov.Get() {
					st.Background = theme.ScaleAlpha(pal.SegBg, 0.7)
				}
				return st
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { onPress() },
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink3
						w := core.FontWeightNormal
						if active() {
							col = pal.Ink1
							w = core.FontWeightSemibold
						} else if hov.Get() {
							col = pal.Ink2
						}
						return core.Style{
							FontSize:   9.5,
							FontWeight: w,
							Color:      col,
							WhiteSpace: core.WhiteSpaceNoWrap,
						}
					},
				},
			},
		}
	}

	return core.View{
		TestID: "agent-tree-section",
		Style: core.Style{
			Direction:  core.Column,
			Gap:        6,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Padding:        core.Symmetric(0, 4),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return a.tr().AgentStructure },
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   10.5,
								FontWeight: core.FontWeightMedium,
								Color:      a.palette(cx).Ink3,
								WhiteSpace: core.WhiteSpaceNoWrap,
							}
						},
					},
					core.Text{
						ContentFunc: func() string {
							tr := a.tr()
							conv, ok := a.currentConversation()
							if !ok || len(conv.Subagents) == 0 {
								return tr.RootOnly
							}
							shown := len(a.filteredSubagents(conv))
							if shown != len(conv.Subagents) {
								return fmt.Sprintf("%d / %d", shown, len(conv.Subagents))
							}
							return fmt.Sprintf(tr.RootAndSubs, len(conv.Subagents))
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    10.5,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink3,
								WhiteSpace:  core.WhiteSpaceNoWrap,
							}
						},
					},
				},
			},
			// Compact Liquid Glass search + filter/sort bar (shown whenever subagents exist).
			core.Show{
				When: func() bool {
					conv, ok := a.currentConversation()
					return ok && len(conv.Subagents) > 0
				},
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						TestID: "agent-filter-bar",
						Style: core.Style{
							Direction: core.Column,
							Width:     core.Pct(100),
							Gap:       5,
						},
						Children: []core.Node{
							// Frosted glass search input.
							core.View{
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									return core.Style{
										Direction:    core.Row,
										Width:        core.Pct(100),
										Padding:      core.Symmetric(5, 8),
										CornerRadius: 10,
										Background:   pal.SegBg,
										BorderWidth:  0.75,
										BorderColor:  pal.Divider,
										AlignItems:   core.AlignCenter,
										Gap:          6,
									}
								},
								Children: []core.Node{
									core.Icon{
										SVG: theme.IconSearch,
										StyleFunc: func() core.Style {
											return core.Style{Width: core.Pt(11.5), Height: core.Pt(11.5), Color: a.palette(cx).Ink3, FlexShrink: core.NoShrink}
										},
									},
									core.Input{
										TestID:          "agent-search",
										Role:            core.RoleSearchField,
										Value:           a.agentQuerySig.Get,
										PlaceholderFunc: func() string { return a.tr().SearchAgents },
										OnChange:        func(text string) { a.agentQuerySig.Set(text) },
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											return core.Style{
												FlexGrow:         1,
												FlexShrink:       core.Shrink(1),
												MinWidth:         core.Pt(0),
												FontSize:         11,
												Color:            pal.Ink1,
												PlaceholderColor: pal.Ink3,
												Background:       core.Transparent,
											}
										},
									},
									core.Show{
										When: func() bool { return a.agentQuerySig.Get() != "" },
										Then: func(cx *core.Scope) core.Node {
											return core.View{
												TestID:  "agent-search-clear",
												Role:    core.RoleButton,
												Label:   "Clear",
												Style:   core.Style{Cursor: core.CursorPointer, Padding: core.All(1)},
												OnPress: func(core.PressEvent) { a.agentQuerySig.Set("") },
												Children: []core.Node{
													core.Icon{
														SVG: theme.IconClose,
														StyleFunc: func() core.Style {
															return core.Style{Width: core.Pt(10), Height: core.Pt(10), Color: a.palette(cx).Ink3}
														},
													},
												},
											}
										},
									},
								},
							},
							// Filter (All / Active / ≥80%) + Sort (Order / Cost↓ / Ctx↓) micro-pills.
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									Width:          core.Pct(100),
									JustifyContent: core.JustifySpaceBetween,
									AlignItems:     core.AlignCenter,
									Gap:            2,
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Direction: core.Row, Gap: 2, AlignItems: core.AlignCenter},
										Children: []core.Node{
											microPill("filter-all", func() bool { return a.agentFilterSig.Get() == "all" }, func() string { return a.tr().FilterAll }, func() { a.agentFilterSig.Set("all") }),
											microPill("filter-active", func() bool { return a.agentFilterSig.Get() == "active" }, func() string { return a.tr().FilterActive }, func() { a.agentFilterSig.Set("active") }),
											microPill("filter-warn", func() bool { return a.agentFilterSig.Get() == "warn" }, func() string { return a.tr().FilterWarn }, func() { a.agentFilterSig.Set("warn") }),
										},
									},
									core.View{
										Style: core.Style{Direction: core.Row, Gap: 2, AlignItems: core.AlignCenter},
										Children: []core.Node{
											microPill("sort-default", func() bool { return a.agentSortSig.Get() == "default" }, func() string { return a.tr().SortDefault }, func() { a.agentSortSig.Set("default") }),
											microPill("sort-cost", func() bool { return a.agentSortSig.Get() == "cost" }, func() string { return a.tr().SortCost }, func() { a.agentSortSig.Set("cost") }),
											microPill("sort-ctx", func() bool { return a.agentSortSig.Get() == "ctx" }, func() string { return a.tr().SortCtx }, func() { a.agentSortSig.Set("ctx") }),
										},
									},
								},
							},
						},
					}
				},
			},
			// Scrollable tree wrapped with a soft bottom fade scrim so clipped rows melt cleanly.
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
					Width:      core.Pct(100),
					Overflow:   core.Hidden,
				},
				Children: []core.Node{
					core.Scroll{
						TestID: "tree-scroll",
						Style: core.Style{
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							MinHeight:  core.Pt(0),
							Width:      core.Pct(100),
							Height:     core.Pct(100),
						},
						Children: []core.Node{
							core.View{
								TestID: "tree-wrap",
								Style: core.Style{
									Direction: core.Column,
									Width:     core.Pct(100),
									Padding:   core.Edges{Bottom: 12},
									Gap:       treeRowGap,
								},
								Children: []core.Node{
									// Curved parent-child connector lines behind the rows (flat mode only, capped to visible slice).
									core.Canvas{
										Style: core.Style{
											Position:      core.Absolute,
											Top:           core.Pt(0),
											Left:          core.Pt(0),
											Right:         core.Pt(0),
											Bottom:        core.Pt(0),
											PointerEvents: core.PointerEventsNone,
										},
										Draw: func(d *core.Drawing, size core.Size) {
											conv, ok := a.currentConversation()
											if !ok {
												return
											}
											activeIDs, warnIDs, normalIDs, _, _ := sidebarPlan(conv)
											// Only draw tree trunk in flat (no group header) mode.
											if len(activeIDs) > 0 || len(warnIDs) > 0 || len(normalIDs) == 0 {
												return
											}
											pal := a.palette(cx)
											selectedScope := a.scopeSig.Get()
											activeID := conv.ActiveAgentID
											running := conv.Running
											reduce := cx.Env().ReduceMotion()

											const startX = float32(14)
											const startY = float32(rootRowH - 6)
											const endX = float32(22)

											var dashOffset float32
											animateDash := running && !reduce && len(normalIDs) <= 24
											if animateDash {
												dashOffset = a.flowDashOffset()
											}

											nSubs := len(normalIDs)
											lastEndY := float32(rootRowH+treeRowGap) + float32(nSubs-1)*float32(subRowH+treeRowGap) + float32(subRowH)/2

											// Draw shared vertical trunk once.
											d.SetStrokeColor(pal.TreeStroke)
											d.SetLineWidth(1.35)
											d.SetLineCap(core.CapRound)
											d.SetLineDash()
											d.BeginPath().MoveTo(startX, startY).LineTo(startX, lastEndY-8).Stroke()

											for i, subID := range normalIDs {
												rowTop := float32(rootRowH+treeRowGap) + float32(i)*float32(subRowH+treeRowGap)
												endY := rowTop + float32(subRowH)/2

												d.SetStrokeColor(pal.TreeStroke)
												d.SetLineWidth(1.35)
												d.SetLineDash()
												d.BeginPath().
													MoveTo(startX, endY-8).
													QuadTo(startX, endY, startX+8, endY).
													LineTo(endX, endY).
													Stroke()

												isBranchHot := (running && subID == activeID) || subID == selectedScope
												if isBranchHot {
													if animateDash {
														d.SetStrokeColor(pal.Accent)
														d.SetLineWidth(1.75)
														d.SetLineDash(4, 20)
														d.SetLineDashOffset(dashOffset)
													} else {
														d.SetStrokeColor(theme.WithAlpha(pal.Accent, 0.72))
														d.SetLineWidth(1.65)
														d.SetLineDash()
													}
													d.BeginPath().
														MoveTo(startX, startY).
														LineTo(startX, endY-8).
														QuadTo(startX, endY, startX+8, endY).
														LineTo(endX, endY).
														Stroke()
												}
											}
										},
									},
									// Structural-memoized agent rows: ZERO NSView teardown on live metric ticks!
									core.Dynamic(func(cx *core.Scope) core.Node {
										key := sidebarTreeKey.Get()
										if key == "" {
											return nil
										}
										parts := strings.SplitN(key, "|", 10)
										if len(parts) < 10 {
											return nil
										}
										rootID := parts[1]
										hasSubs := parts[2] == "1"
										activeCollapsed := parts[3] == "1"
										warnCollapsed := parts[4] == "1"
										allCollapsed := parts[5] == "1"
										var totalNormal int
										_, _ = fmt.Sscanf(parts[6], "%d", &totalNormal)
										var activeIDs, warnIDs, normalIDs []string
										if parts[7] != "" {
											activeIDs = strings.Split(parts[7], ",")
										}
										if parts[8] != "" {
											warnIDs = strings.Split(parts[8], ",")
										}
										if parts[9] != "" {
											normalIDs = strings.Split(parts[9], ",")
										}

										nodes := make([]core.Node, 0, 5+len(activeIDs)+len(warnIDs)+len(normalIDs))
										nodes = append(nodes, a.buildAgentRow(cx, rootID, true, !hasSubs, 0))

										if hasSubs && len(activeIDs) == 0 && len(warnIDs) == 0 && len(normalIDs) == 0 {
											nodes = append(nodes, core.Text{
												TestID:      "agent-no-match",
												ContentFunc: func() string { return a.tr().NoMatchingAgents },
												StyleFunc: func() core.Style {
													return core.Style{
														FontSize: 11,
														Color:    a.palette(cx).Ink3,
														Padding:  core.Edges{Top: 10, Left: 22},
													}
												},
											})
											return core.Group(nodes)
										}

										grouped := len(activeIDs) > 0 || len(warnIDs) > 0
										if len(activeIDs) > 0 {
											aCount := len(activeIDs)
											nodes = append(nodes, groupHeader(
												"sidebar-group-active",
												a.activeGroupCollapsedSig.Get,
												"active",
												func() string { return fmt.Sprintf(a.tr().SidebarGroupActiveFmt, aCount) },
												func() { a.activeGroupCollapsedSig.Update(func(v bool) bool { return !v }) },
											))
											if !activeCollapsed {
												for _, id := range activeIDs {
													nodes = append(nodes, a.buildAgentRow(cx, id, false, false, 6))
												}
											}
										}
										if len(warnIDs) > 0 {
											wCount := len(warnIDs)
											nodes = append(nodes, groupHeader(
												"sidebar-group-warn",
												a.warnGroupCollapsedSig.Get,
												"warn",
												func() string { return fmt.Sprintf(a.tr().SidebarGroupWarnFmt, wCount) },
												func() { a.warnGroupCollapsedSig.Update(func(v bool) bool { return !v }) },
											))
											if !warnCollapsed {
												for _, id := range warnIDs {
													nodes = append(nodes, a.buildAgentRow(cx, id, false, false, 6))
												}
											}
										}
										if grouped && totalNormal > 0 {
											nCount := totalNormal
											nodes = append(nodes, groupHeader(
												"sidebar-group-all",
												a.allGroupCollapsedSig.Get,
												"",
												func() string { return fmt.Sprintf(a.tr().SidebarGroupAllFmt, nCount) },
												func() { a.allGroupCollapsedSig.Update(func(v bool) bool { return !v }) },
											))
										}

										if !grouped || !allCollapsed {
											indent := core.Points(20)
											if grouped {
												indent = 6
											}
											for _, id := range normalIDs {
												nodes = append(nodes, a.buildAgentRow(cx, id, false, false, indent))
											}
											remaining := totalNormal - len(normalIDs)
											if remaining > 0 {
												rem := remaining
												nodes = append(nodes, core.View{
													TestID: "sidebar-pagination",
													Style: core.Style{
														Direction:      core.Row,
														Width:          core.Pct(100),
														Padding:        core.Edges{Top: 4, Left: indent},
														Gap:            6,
														AlignItems:     core.AlignCenter,
														JustifyContent: core.JustifySpaceBetween,
													},
													Children: []core.Node{
														microPill(
															"sidebar-show-more",
															func() bool { return false },
															func() string { return fmt.Sprintf(a.tr().SidebarShowMoreFmt, rem) },
															func() { a.sidebarPageLimitSig.Update(func(n int) int { return n + 40 }) },
														),
														microPill(
															"sidebar-show-all",
															func() bool { return false },
															func() string { return a.tr().SidebarShowAll },
															func() { a.sidebarPageLimitSig.Set(totalNormal + 100) },
														),
													},
												})
											}
										}
										return core.Group(nodes)
									}),
								},
							},
						},
					},
					// Soft 14pt bottom scroll fade scrim (only when list actually scrolls).
					core.Show{
						When: func() bool {
							conv, ok := a.currentConversation()
							return ok && len(a.filteredSubagents(conv)) >= 5
						},
						Then: func(cx *core.Scope) core.Node {
							return core.Canvas{
								Style: core.Style{
									Position:      core.Absolute,
									Left:          core.Pt(0),
									Right:         core.Pt(0),
									Bottom:        core.Pt(0),
									Height:        core.Pt(14),
									PointerEvents: core.PointerEventsNone,
								},
								Draw: func(d *core.Drawing, size core.Size) {
									w, h := float32(size.Width), float32(size.Height)
									if w <= 0 || h <= 0 {
										return
									}
									fadeCol := a.palette(cx).SidebarBg
									d.SetFillGradient(core.CanvasLinear(0, 0, 0, h,
										core.GradientStop{Offset: 0, Color: theme.WithAlpha(fadeCol, 0)},
										core.GradientStop{Offset: 1, Color: fadeCol},
									))
									d.BeginPath().Rect(0, 0, w, h).Fill()
								},
							}
						},
					},
				},
			},
		},
	}
}

func (a *App) buildAgentRow(cx *core.Scope, agID string, isRoot bool, soloRoot bool, leftMargin core.Points) core.Node {
	hovered := core.NewSignal(cx, false)

	h := subRowH
	dotSize := core.Points(6)
	titleWeight := core.FontWeightMedium
	if isRoot {
		h = rootRowH
		leftMargin = 0
		dotSize = 7.5
		titleWeight = core.FontWeightSemibold
	}

	agentOf := func() (model.ConversationSnapshot, model.AgentNode, bool) {
		conv, ok := a.currentConversation()
		if !ok {
			return model.ConversationSnapshot{}, model.AgentNode{}, false
		}
		ag, found := conv.FindAgent(agID)
		return conv, ag, found
	}

	isHot := func() bool {
		conv, _, ok := agentOf()
		return ok && conv.Running && conv.ActiveAgentID == agID
	}

	isSelected := func() bool {
		if a.activeViewSig.Get() != ViewLive {
			return false
		}
		sc := a.scopeSig.Get()
		if isRoot {
			return sc == agID || (soloRoot && sc == scopeAll)
		}
		return sc == agID
	}

	isDanger := func() bool {
		_, ag, ok := agentOf()
		if !ok {
			return false
		}
		wt := a.settingsSig.Get().ContextWarnThreshold
		return wt > 0 && ag.ContextRatio >= wt
	}

	dispName := func() string {
		_, ag, ok := agentOf()
		if !ok {
			return agID
		}
		return a.tr().AgentName(agID, ag.Name)
	}

	var subNode core.Node
	if isRoot {
		subNode = core.View{
			Style: core.Style{
				Direction:  core.Row,
				Width:      core.Pct(100),
				AlignItems: core.AlignCenter,
				Gap:        3,
				MinWidth:   core.Pt(0),
			},
			Children: []core.Node{
				core.Text{
					MaxLines: 1,
					ContentFunc: func() string {
						_, ag, ok := agentOf()
						if !ok {
							return ""
						}
						return ag.ModelDisplay
					},
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:   10.5,
							Color:      a.palette(cx).Ink3,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
						}
					},
				},
				core.Text{
					ContentFunc: func() string {
						_, ag, ok := agentOf()
						if !ok {
							return ""
						}
						return fmt.Sprintf("· %.1f%%", ag.ContextRatio*100)
					},
					StyleFunc: func() core.Style {
						col := a.palette(cx).Ink3
						if isDanger() {
							col = a.palette(cx).Danger
						}
						return core.Style{
							FontSize:    10.5,
							FontVariant: core.FontTabularNums,
							Color:       col,
							WhiteSpace:  core.WhiteSpaceNoWrap,
							FlexShrink:  core.NoShrink,
						}
					},
				},
			},
		}
	} else {
		subNode = core.Text{
			MaxLines: 1,
			ContentFunc: func() string {
				_, ag, ok := agentOf()
				if !ok {
					return ""
				}
				return fmt.Sprintf("%.1f%% · %.0f t/s", ag.ContextRatio*100, math.Round(ag.Metrics.WeightedDecodeTPS))
			},
			StyleFunc: func() core.Style {
				col := a.palette(cx).Ink3
				if isDanger() {
					col = a.palette(cx).Danger
				}
				return core.Style{
					FontSize:    10.5,
					FontVariant: core.FontTabularNums,
					Color:       col,
				}
			},
		}
	}

	return core.View{
		TestID:    "agent-" + agID,
		Role:      core.RoleButton,
		Selected:  isSelected,
		LabelFunc: dispName,
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:      core.Row,
				Height:         core.Pt(h),
				Padding:        core.Symmetric(0, 10),
				Margin:         core.Edges{Left: leftMargin},
				CornerRadius:   10,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Cursor:         core.CursorPointer,
			}
			if isSelected() {
				st.Background = pal.SegPill
				st.Shadows = []core.BoxShadow{
					{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
					{Offset: core.Point{Y: 2}, Blur: 10, Color: pal.ShadowPill},
				}
			} else if hovered.Get() {
				st.Background = pal.CardHover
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
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
							Gap:        8,
							AlignItems: core.AlignCenter,
						},
						Children: []core.Node{
							theme.StatusDot{
								TestID: "ad-" + agID,
								Size:   dotSize,
								Color: func() core.Color {
									pal := a.palette(cx)
									if isDanger() {
										return pal.Danger
									}
									if isSelected() || isHot() {
										return pal.Accent
									}
									return pal.Ink3
								},
								Breathing: isHot,
								Phase:     a.breathingPhase,
							},
							core.View{
								Style: core.Style{
									Direction:  core.Column,
									FlexGrow:   1,
									FlexShrink: core.Shrink(1),
									MinWidth:   core.Pt(0),
									Gap:        1,
								},
								Children: []core.Node{
									core.Text{
										MaxLines:    1,
										ContentFunc: dispName,
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   12,
												FontWeight: titleWeight,
												Color:      a.palette(cx).Ink1,
											}
										},
									},
									subNode,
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
							return theme.FormatUSD(ag.Metrics.SessionCostUSD)
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    11.5,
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

func (a *App) buildSidebarFooter(cx *core.Scope) core.Node {
	return core.View{
		TestID: "sidebar-footer",
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			return core.Style{
				Direction:      core.Row,
				Padding:        core.Edges{Top: 10, Right: 2, Bottom: 0, Left: 4},
				Borders:        core.Edges{Top: 1},
				BorderColors:   core.EdgeColors{Top: pal.Divider},
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            6,
			}
		},
		Children: []core.Node{
			core.Text{
				MaxLines: 1,
				ContentFunc: func() string {
					if conv, ok := a.currentConversation(); ok {
						return theme.ShortWorkspacePath(conv.Workspace)
					}
					return ""
				},
				StyleFunc: func() core.Style {
					return core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
						FontSize:   11,
						Color:      a.palette(cx).Ink3,
					}
				},
			},
			// Right: compact [HUD] [Settings] icon buttons (History lives in primary Mission Nav).
			core.View{
				TestID: "sidebar-footer-actions",
				Style: core.Style{
					Direction:  core.Row,
					Gap:        3,
					AlignItems: core.AlignCenter,
					FlexShrink: core.NoShrink,
				},
				Children: []core.Node{
					theme.GlassIconButton{
						TestID:    "sidebar-hud-btn",
						Palette:   func() theme.Palette { return a.palette(cx) },
						SVG:       theme.IconHUD,
						Size:      26,
						IconSize:  13.5,
						Radius:    8,
						LabelFunc: func() string { return a.tr().HUDToggleTip },
						OnPress:   func() { a.ToggleHUDMode(cx) },
					},
					a.buildSettingsPopover(cx),
				},
			},
		},
	}
}
