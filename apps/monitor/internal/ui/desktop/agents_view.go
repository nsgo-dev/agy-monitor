package desktop

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func (a *App) buildAgentsView(cx *core.Scope) core.Node {
	modeIdx := func() int {
		switch a.agentsModeSig.Get() {
		case "list":
			return 1
		case "lanes":
			return 2
		default:
			return 0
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
					Padding:      core.Symmetric(3, 8),
					CornerRadius: 7,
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
			OnPress:      func(core.PressEvent) { onPress() },
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink3
						w := core.FontWeightNormal
						if active() {
							col = pal.Accent
							w = core.FontWeightSemibold
						} else if hov.Get() {
							col = pal.Ink1
						}
						return core.Style{FontSize: 10.5, FontWeight: w, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
					},
				},
			},
		}
	}

	return core.View{
		TestID: "agents-canvas",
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
			// Header: Title + Fleet stats + 3-way view mode switch (Squads | List | Lanes)
			core.View{
				TestID:  "agents-header",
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
								ContentFunc: func() string { return a.tr().AgentsViewTitle },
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
									conv, _, an, ok := a.currentAnalytics()
									if !ok {
										return ""
									}
									return fmt.Sprintf("%s · %s",
										conv.Title,
										fmt.Sprintf(a.tr().SquadStatsFmt, 1+len(conv.Subagents), an.ActiveCount),
									)
								},
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 11.5, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3}
								},
							},
						},
					},
					theme.SegmentedPill{
						TestID:     "agents-mode-seg",
						ItemIDPref: "agents-mode",
						Palette:    func() theme.Palette { return a.palette(cx) },
						Selected:   modeIdx,
						Count:      3,
						Height:     28,
						FontSize:   11.5,
						PaddingX:   10,
						Labels: func() []string {
							tr := a.tr()
							return []string{tr.AgentsModeSquads, tr.AgentsModeList, tr.AgentsModeLanes}
						},
						OnSelect: func(i int) {
							switch i {
							case 1:
								a.agentsModeSig.Set("list")
							case 2:
								a.agentsModeSig.Set("lanes")
							default:
								a.agentsModeSig.Set("squads")
							}
						},
					},
				},
			},
			// Search / Filter / Sort bar (hidden in full-height Lanes mode)
			core.Show{
				When: func() bool { return a.agentsModeSig.Get() != "lanes" },
				Then: func(cx *core.Scope) core.Node {
					return theme.GlassCard{
						Palette: func() theme.Palette { return a.palette(cx) },
						Options: theme.CardOptions{
							TestID:  "agent-filter-bar",
							Radius:  8,
							Padding: core.Symmetric(7, 10),
							StyleFunc: func() core.Style {
								return core.Style{
									Direction:      core.Row,
									Width:          core.Pct(100),
									JustifyContent: core.JustifySpaceBetween,
									AlignItems:     core.AlignCenter,
									Gap:            10,
									FlexShrink:     core.NoShrink,
								}
							},
						},
						Children: []core.Node{
							core.View{
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									return core.Style{
										Direction:    core.Row,
										FlexGrow:     1,
										FlexShrink:   core.Shrink(1),
										MinWidth:     core.Pt(120),
										Padding:      core.Symmetric(4, 8),
										CornerRadius: 8,
										Background:   pal.SegBg,
										AlignItems:   core.AlignCenter,
										Gap:          6,
									}
								},
								Children: []core.Node{
									core.Icon{
										SVG: theme.IconSearch,
										StyleFunc: func() core.Style {
											return core.Style{Width: core.Pt(12), Height: core.Pt(12), Color: a.palette(cx).Ink3, FlexShrink: core.NoShrink}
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
												FontSize:         11.5,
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
							core.View{
								Style: core.Style{Direction: core.Row, Gap: 3, AlignItems: core.AlignCenter, FlexShrink: core.NoShrink},
								Children: []core.Node{
									microPill("filter-all", func() bool { return a.agentFilterSig.Get() == "all" }, func() string { return a.tr().FilterAll }, func() { a.agentFilterSig.Set("all") }),
									microPill("filter-active", func() bool { return a.agentFilterSig.Get() == "active" }, func() string { return a.tr().FilterActive }, func() { a.agentFilterSig.Set("active") }),
									microPill("filter-warn", func() bool { return a.agentFilterSig.Get() == "warn" }, func() string { return a.tr().FilterWarn }, func() { a.agentFilterSig.Set("warn") }),
								},
							},
							core.View{
								Style: core.Style{Direction: core.Row, Gap: 3, AlignItems: core.AlignCenter, FlexShrink: core.NoShrink},
								Children: []core.Node{
									microPill("sort-default", func() bool { return a.agentSortSig.Get() == "default" }, func() string { return a.tr().SortDefault }, func() { a.agentSortSig.Set("default") }),
									microPill("sort-cost", func() bool { return a.agentSortSig.Get() == "cost" }, func() string { return a.tr().SortCost }, func() { a.agentSortSig.Set("cost") }),
									microPill("sort-ctx", func() bool { return a.agentSortSig.Get() == "ctx" }, func() string { return a.tr().SortCtx }, func() { a.agentSortSig.Set("ctx") }),
								},
							},
						},
					}
				},
			},
			// Main Content Body
			core.Show{
				When: func() bool { return a.agentsModeSig.Get() == "lanes" },
				Then: func(cx *core.Scope) core.Node {
					return theme.GlassCard{
						Palette: func() theme.Palette { return a.palette(cx) },
						Options: theme.CardOptions{
							TestID:  "agents-lanes-card",
							Radius:  15,
							Padding: core.All(14),
							StyleFunc: func() core.Style {
								return core.Style{
									Direction:  core.Column,
									FlexGrow:   1,
									FlexShrink: core.Shrink(1),
									MinHeight:  core.Pt(0),
									Width:      core.Pct(100),
								}
							},
						},
						Children: []core.Node{
							a.buildSwimlaneView(cx),
						},
					}
				},
				Else: func(cx *core.Scope) core.Node {
					return core.Show{
						When: func() bool {
							return a.agentsModeSig.Get() == "squads" &&
								strings.TrimSpace(a.agentQuerySig.Get()) == "" &&
								a.agentFilterSig.Get() == "all" &&
								a.agentSortSig.Get() == "default"
						},
						Then: func(cx *core.Scope) core.Node {
							return a.buildRoleSquadsPane(cx)
						},
						Else: func(cx *core.Scope) core.Node {
							return a.buildFlatAgentsPane(cx)
						},
					}
				},
			},
		},
	}
}

func (a *App) buildRoleSquadsPane(cx *core.Scope) core.Node {
	squadsKey := core.NewMemo(cx, func() string {
		conv, _, an, ok := a.currentAnalytics()
		if !ok {
			return ""
		}
		expanded := a.expandedSquadSig.Get()
		names := make([]string, len(an.RoleSquads))
		for i, sq := range an.RoleSquads {
			names[i] = fmt.Sprintf("%s:%d:%d", sq.RoleName, sq.TotalCount, sq.ActiveCount)
		}
		return conv.ID + "|" + expanded + "|" + strings.Join(names, ",")
	})

	return core.Scroll{
		TestID: "agents-squads-scroll",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
			Width:      core.Pct(100),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = squadsKey.Get()
				conv, _, an, ok := a.currentAnalytics()
				if !ok {
					return nil
				}
				items := make([]core.Node, 0, 1+len(an.RoleSquads))
				// Coordinator Root Card always pinned first.
				items = append(items, a.buildAgentDetailRowCard(cx, conv.Root, conv, true))

				expanded := a.expandedSquadSig.Get()
				for i, sq0 := range an.RoleSquads {
					sq := sq0
					isExp := expanded == sq.RoleName || (expanded == "" && i == 0 && len(an.RoleSquads) <= 4)
					items = append(items, a.buildSquadCard(cx, conv, sq, isExp))
				}
				return core.View{
					TestID:   "agents-squads-list",
					Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 8, Padding: core.Edges{Bottom: 10}},
					Children: items,
				}
			}),
		},
	}
}

func (a *App) buildSquadCard(cx *core.Scope, conv model.ConversationSnapshot, sq RoleSquad, expanded bool) core.Node {
	hov := core.NewSignal(cx, false)
	costShare := 0.0
	if conv.TreeMetrics.SessionCostUSD > 0 {
		costShare = sq.TotalCostUSD / conv.TreeMetrics.SessionCostUSD
	}

	children := make([]core.Node, 0, 2)
	children = append(children, core.View{
		TestID: "squad-hdr-" + sq.RoleName,
		Role:   core.RoleButton,
		Label:  sq.RoleName,
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(9, 12),
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            10,
				Cursor:         core.CursorPointer,
			}
			if hov.Get() {
				st.Background = theme.ScaleAlpha(pal.SegBg, 0.7)
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress: func(core.PressEvent) {
			if expanded {
				a.expandedSquadSig.Set("__none__")
			} else {
				a.expandedSquadSig.Set(sq.RoleName)
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					AlignItems: core.AlignCenter,
					Gap:        8,
				},
				Children: []core.Node{
					core.Icon{
						SVG: func() *core.SVG {
							if expanded {
								return theme.IconChevronDown
							}
							return theme.IconChevronRight
						}(),
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(12), Height: core.Pt(12), Color: a.palette(cx).Ink3, FlexShrink: core.NoShrink}
						},
					},
					core.Text{
						MaxLines: 1,
						Content:  sq.RoleName,
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 12.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink1}
						},
					},
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Padding:      core.Symmetric(1.5, 6),
								CornerRadius: 999,
								Background:   a.palette(cx).SegBg,
								FlexShrink:   core.NoShrink,
							}
						},
						Children: []core.Node{
							core.Text{
								Content: fmt.Sprintf("%d", sq.TotalCount),
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink2}
								},
							},
						},
					},
					core.Show{
						When: func() bool { return sq.ActiveCount > 0 },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								StyleFunc: func() core.Style {
									return core.Style{
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Gap:          4,
										Padding:      core.Symmetric(1.5, 6),
										CornerRadius: 999,
										Background:   a.palette(cx).AccentSoft,
										FlexShrink:   core.NoShrink,
									}
								},
								Children: []core.Node{
									theme.StatusDot{
										Size:      5,
										Color:     func() core.Color { return a.palette(cx).Accent },
										Breathing: func() bool { return true },
										Phase:     a.breathingPhase,
									},
									core.Text{
										Content: fmt.Sprintf(a.tr().RunningBadge, sq.ActiveCount),
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 9.5, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: a.palette(cx).Accent}
										},
									},
								},
							}
						},
					},
				},
			},
			// Right metrics: Avg TPS + Cost share + Total Cost
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: core.NoShrink},
				Children: []core.Node{
					core.Text{
						Content: func() string {
							if sq.AvgTPS <= 0 {
								return "—"
							}
							return fmt.Sprintf("%.0f t/s", sq.AvgTPS)
						}(),
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 11, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap}
						},
					},
					core.Text{
						Content: fmt.Sprintf("%.0f%%", costShare*100),
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 11, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3, Width: core.Pt(30), TextAlign: core.TextAlignRight}
						},
					},
					core.Text{
						Content: theme.FormatUSD(sq.TotalCostUSD),
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink1, Width: core.Pt(72), TextAlign: core.TextAlignRight, WhiteSpace: core.WhiteSpaceNoWrap}
						},
					},
				},
			},
		},
	})

	if expanded && len(sq.Agents) > 0 {
		lim := 20
		if len(sq.Agents) < lim {
			lim = len(sq.Agents)
		}
		memberRows := make([]core.Node, 0, lim)
		for i := 0; i < lim; i++ {
			memberRows = append(memberRows, a.buildAgentTableRow(cx, sq.Agents[i], conv))
		}
		children = append(children, core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Direction:    core.Column,
					Width:        core.Pct(100),
					Padding:      core.Edges{Top: 4, Right: 10, Bottom: 8, Left: 10},
					Borders:      core.Edges{Top: 1},
					BorderColors: core.EdgeColors{Top: a.palette(cx).Divider},
					Gap:          3,
				}
			},
			Children: memberRows,
		})
	}

	return theme.GlassCard{
		Palette: func() theme.Palette { return a.palette(cx) },
		Options: theme.CardOptions{
			Radius:  8,
			Padding: core.All(0),
			StyleFunc: func() core.Style {
				return core.Style{Direction: core.Column, Width: core.Pct(100), Overflow: core.Hidden}
			},
		},
		Children: children,
	}
}

func (a *App) buildFlatAgentsPane(cx *core.Scope) core.Node {
	listKey := core.NewMemo(cx, func() string {
		conv, ok := a.currentConversation()
		if !ok {
			return ""
		}
		subs := a.filteredSubagents(conv)
		limit := a.sidebarPageLimitSig.Get()
		if limit <= 0 {
			limit = 30
		}
		shown := len(subs)
		if shown > limit {
			shown = limit
		}
		ids := make([]string, shown)
		for i := 0; i < shown; i++ {
			ids[i] = subs[i].ID
		}
		return fmt.Sprintf("%s|%d|%s", conv.ID, len(subs), strings.Join(ids, ","))
	})

	return theme.GlassCard{
		Palette: func() theme.Palette { return a.palette(cx) },
		Options: theme.CardOptions{
			TestID:  "agents-flat-card",
			Radius:  15,
			Padding: core.Symmetric(8, 10),
			StyleFunc: func() core.Style {
				return core.Style{
					Direction:  core.Column,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
					Width:      core.Pct(100),
				}
			},
		},
		Children: []core.Node{
			core.Scroll{
				TestID: "agents-flat-scroll",
				Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Width: core.Pct(100)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						key := listKey.Get()
						conv, ok := a.currentConversation()
						if !ok || key == "" {
							return nil
						}
						subs := a.filteredSubagents(conv)
						limit := a.sidebarPageLimitSig.Get()
						if limit <= 0 {
							limit = 30
						}
						rows := make([]core.Node, 0, min(len(subs), limit)+2)
						if strings.TrimSpace(a.agentQuerySig.Get()) == "" && a.agentFilterSig.Get() == "all" {
							rows = append(rows, a.buildAgentTableRow(cx, conv.Root, conv))
						}
						if len(subs) == 0 {
							rows = append(rows, core.Text{
								TestID:      "agent-no-match",
								ContentFunc: func() string { return a.tr().NoMatchingAgents },
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 12, Color: a.palette(cx).Ink3, Padding: core.All(16)}
								},
							})
						} else {
							n := len(subs)
							if n > limit {
								n = limit
							}
							for i := 0; i < n; i++ {
								rows = append(rows, a.buildAgentTableRow(cx, subs[i], conv))
							}
							if rem := len(subs) - n; rem > 0 {
								remCopy := rem
								moreHov := core.NewSignal(cx, false)
								rows = append(rows, core.View{
									TestID:    "agents-show-more",
									Role:      core.RoleButton,
									LabelFunc: func() string { return fmt.Sprintf(a.tr().SidebarShowMoreFmt, remCopy) },
									StyleFunc: func() core.Style {
										st := core.Style{
											Padding:        core.Symmetric(6, 12),
											Margin:         core.Edges{Top: 6},
											CornerRadius:   8,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifyCenter,
											Cursor:         core.CursorPointer,
											Background:     a.palette(cx).SegBg,
										}
										if moreHov.Get() {
											st.Background = a.palette(cx).AccentSoft
										}
										return st
									},
									OnMouseEnter: func(core.MouseEvent) { moreHov.Set(true) },
									OnMouseLeave: func(core.MouseEvent) { moreHov.Set(false) },
									OnPress:      func(core.PressEvent) { a.sidebarPageLimitSig.Update(func(v int) int { return v + 40 }) },
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string { return fmt.Sprintf(a.tr().SidebarShowMoreFmt, remCopy) },
											StyleFunc:   func() core.Style { return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Accent} },
										},
									},
								})
							}
						}
						return core.View{
							Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 3, Padding: core.Edges{Bottom: 8}},
							Children: rows,
						}
					}),
				},
			},
		},
	}
}

func (a *App) buildAgentDetailRowCard(cx *core.Scope, ag model.AgentNode, conv model.ConversationSnapshot, isRoot bool) core.Node {
	return theme.GlassCard{
		Palette: func() theme.Palette { return a.palette(cx) },
		Options: theme.CardOptions{
			Radius:  14,
			Padding: core.Symmetric(6, 10),
			StyleFunc: func() core.Style {
				return core.Style{Direction: core.Column, Width: core.Pct(100)}
			},
		},
		Children: []core.Node{
			a.buildAgentTableRow(cx, ag, conv),
		},
	}
}

func (a *App) buildAgentTableRow(cx *core.Scope, ag model.AgentNode, conv model.ConversationSnapshot) core.Node {
	hov := core.NewSignal(cx, false)
	inspHov := core.NewSignal(cx, false)
	agID := ag.ID
	isAct := ag.Active || (conv.Running && conv.ActiveAgentID == agID)
	wt := a.settingsSig.Get().ContextWarnThreshold
	isDanger := wt > 0 && ag.ContextRatio >= wt

	return core.View{
		TestID: "agents-row-" + agID,
		Role:   core.RoleButton,
		Label:  a.tr().AgentName(agID, ag.Name),
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(6, 8),
				CornerRadius:   9,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            8,
				Cursor:         core.CursorPointer,
			}
			if hov.Get() {
				st.Background = pal.SegBg
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress:      func(core.PressEvent) { a.FocusAgent(agID) },
		OnContextMenu: func(e core.ContextMenuEvent) {
			a.showAgentContextMenu(cx, agID, e.PagePosition)
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					AlignItems: core.AlignCenter,
					Gap:        7,
				},
				Children: []core.Node{
					theme.StatusDot{
						Size: 6.5,
						Color: func() core.Color {
							pal := a.palette(cx)
							if isAct && isDanger {
								return pal.Danger
							}
							if isAct {
								return pal.Accent
							}
							if isDanger {
								return theme.WithAlpha(pal.Danger, 0.55)
							}
							return pal.DotIdle
						},
						Breathing: func() bool { return isAct },
						Phase:     a.breathingPhase,
					},
					core.View{
						Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 1},
						Children: []core.Node{
							core.Text{
								MaxLines: 1,
								Content:  a.tr().AgentName(agID, ag.Name),
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink1}
								},
							},
							core.Text{
								MaxLines: 1,
								Content:  ag.ModelDisplay,
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10, Color: a.palette(cx).Ink3}
								},
							},
						},
					},
				},
			},
			// Right metrics: context bar + % + TPS + Cost + Inspect pill
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 9, FlexShrink: core.NoShrink},
				Children: []core.Node{
					core.Canvas{
						Style: core.Style{Width: core.Pt(52), Height: core.Pt(5.5), FlexShrink: core.NoShrink},
						Draw: func(d *core.Drawing, size core.Size) {
							pal := a.palette(cx)
							w, h := float32(size.Width), float32(size.Height)
							if w <= 0 || h <= 0 {
								return
							}
							d.SetFillColor(pal.Track)
							d.BeginPath().RoundRect(0, 0, w, h, h/2).Fill()
							r := float32(ag.ContextRatio)
							if r <= 0 {
								return
							}
							if r > 1 {
								r = 1
							}
							col := pal.Accent
							if isDanger && isAct {
								col = pal.Danger
							} else if isDanger {
								col = theme.WithAlpha(pal.Danger, 0.55)
							} else if !isAct {
								col = theme.WithAlpha(pal.Ink3, 0.55)
							}
							d.SetFillColor(col)
							d.BeginPath().RoundRect(0, 0, max(h, w*r), h, h/2).Fill()
						},
					},
					core.Text{
						Content: fmt.Sprintf("%.0f%%", ag.ContextRatio*100),
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := pal.Ink2
							if isDanger && isAct {
								col = pal.Danger
							}
							return core.Style{Width: core.Pt(30), TextAlign: core.TextAlignRight, FontSize: 11, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums, Color: col}
						},
					},
					core.Text{
						Content: func() string {
							if ag.Metrics.WeightedDecodeTPS <= 0 {
								return "—"
							}
							return fmt.Sprintf("%.0f t/s", ag.Metrics.WeightedDecodeTPS)
						}(),
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(48), TextAlign: core.TextAlignRight, FontSize: 11, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink3}
						},
					},
					core.Text{
						Content: theme.FormatUSD(ag.Metrics.SessionCostUSD),
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(56), TextAlign: core.TextAlignRight, FontSize: 11.5, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: a.palette(cx).Ink1}
						},
					},
					core.View{
						TestID:    "agents-inspect-" + agID,
						Role:      core.RoleButton,
						LabelFunc: func() string { return a.tr().InspectorOpenBtn },
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							bg := pal.AccentSoft
							if inspHov.Get() {
								bg = theme.WithAlpha(pal.Accent, 0.22)
							}
							return core.Style{
								Padding:      core.Symmetric(2, 8),
								CornerRadius: 999,
								Background:   bg,
								Cursor:       core.CursorPointer,
							}
						},
						OnMouseEnter: func(core.MouseEvent) { inspHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { inspHov.Set(false) },
						OnPress:      func(core.PressEvent) { a.OpenInspectorForAgent(agID) },
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return a.tr().InspectorOpenBtn + " ›" },
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Accent, WhiteSpace: core.WhiteSpaceNoWrap}
								},
							},
						},
					},
				},
			},
		},
	}
}
