package desktop

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

type cmdItem struct {
	id       string
	group    string
	title    string
	subtitle string
	badge    string
	danger   bool
	icon     *core.SVG
	run      func()
}

func (a *App) buildCommandItems(cx *core.Scope) []cmdItem {
	q := strings.ToLower(strings.TrimSpace(a.cmdQuerySig.Get()))
	tr := a.tr()
	snap := a.snapSig.Get()
	warnT := a.settingsSig.Get().ContextWarnThreshold

	match := func(fields ...string) bool {
		if q == "" {
			return true
		}
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), q) {
				return true
			}
		}
		return false
	}

	items := make([]cmdItem, 0, 20)

	// 1. Agents in current conversation (fast jump across 300+ subagents).
	if conv, ok := a.currentConversation(); ok {
		agents := prioritizedTreeAgents(conv)
		added := 0
		for _, ag := range agents {
			if added >= 8 && q == "" {
				break
			}
			if added >= 16 {
				break
			}
			disp := tr.AgentName(ag.ID, ag.Name)
			if !match(disp, ag.Name, ag.ModelDisplay, ag.ID) {
				continue
			}
			agID := ag.ID
			items = append(items, cmdItem{
				id:       "cmd-ag-" + agID,
				group:    tr.CmdGroupAgents,
				title:    disp,
				subtitle: ag.ModelDisplay,
				badge:    fmt.Sprintf("%.0f%% · %s", ag.ContextRatio*100, theme.FormatUSD(ag.Metrics.SessionCostUSD)),
				danger:   ag.Active && warnT > 0 && ag.ContextRatio >= warnT,
				icon:     theme.IconTarget,
				run: func() {
					a.FocusAgent(agID)
				},
			})
			added++
		}
	}

	// 2. Conversations (up to 6).
	addedConv := 0
	for _, c := range snap.Conversations {
		if addedConv >= 6 {
			break
		}
		if !match(c.Title, c.Workspace, c.ID) {
			continue
		}
		convID := c.ID
		items = append(items, cmdItem{
			id:       "cmd-conv-" + convID,
			group:    tr.CmdGroupSessions,
			title:    c.Title,
			subtitle: theme.ShortWorkspacePath(c.Workspace),
			badge:    fmt.Sprintf("%s · %s", tr.SubagentSummary(len(c.Subagents)), theme.FormatUSD(c.TreeMetrics.SessionCostUSD)),
			icon:     theme.IconTree,
			run: func() {
				a.FocusConversation(convID, true)
			},
		})
		addedConv++
	}

	// 3. Quick Commands.
	actions := make([]cmdItem, 0, 16)
	if mf := a.modelFilterSig.Get(); mf != "" {
		actions = append(actions, cmdItem{
			id:       "cmd-act-clear-model-filter",
			group:    tr.CmdGroupActions,
			title:    tr.AllModelsFilter + " (" + mf + ")",
			icon:     theme.IconClose,
			run: func() {
				a.modelFilterSig.Set("")
			},
		})
	}
	actions = append(actions, []cmdItem{
		{
			id:    "cmd-act-overview",
			group: tr.CmdGroupActions,
			title: tr.NavOverview,
			badge: "⌘1",
			icon:  theme.IconActivity,
			run: func() {
				a.SetActiveView(ViewLive)
			},
		},
		{
			id:    "cmd-act-agents",
			group: tr.CmdGroupActions,
			title: tr.NavAgents,
			badge: "⌘2",
			icon:  theme.IconTree,
			run: func() {
				a.SetActiveView(ViewAgents)
			},
		},
		{
			id:    "cmd-act-cost",
			group: tr.CmdGroupActions,
			title: tr.NavCost,
			badge: "⌘3",
			icon:  theme.IconCost,
			run: func() {
				a.SetActiveView(ViewCost)
			},
		},
		{
			id:    "cmd-act-hud",
			group: tr.CmdGroupActions,
			title: tr.CmdToggleHUD,
			badge: "⌘M",
			icon:  theme.IconHUD,
			run: func() {
				a.ToggleHUDMode(cx)
			},
		},
		{
			id:    "cmd-act-inspector",
			group: tr.CmdGroupActions,
			title: tr.CmdToggleInspector,
			badge: "I",
			icon:  theme.IconInspector,
			run: func() {
				if a.inspectorOpenSig.Get() {
					a.CloseInspector()
				} else {
					a.OpenInspectorForCurrent()
				}
			},
		},
		{
			id:    "cmd-act-swimlane",
			group: tr.CmdGroupActions,
			title: tr.CmdToggleSwimlane,
			badge: "W",
			icon:  theme.IconSwimlane,
			run: func() {
				a.SetActiveView(ViewLive)
				if a.reqViewSig.Get() == ReqViewSwimlane {
					a.SetReqView(ReqViewCurve)
				} else {
					a.SetReqView(ReqViewSwimlane)
				}
			},
		},
		{
			id:    "cmd-act-overlay",
			group: tr.CmdGroupActions,
			title: tr.CmdToggleOverlay,
			badge: "O",
			icon:  theme.IconLayers,
			run: func() {
				a.SetActiveView(ViewLive)
				a.SetReqView(ReqViewCurve)
				a.curveOverlaySig.Update(func(v bool) bool { return !v })
			},
		},
		{
			id:    "cmd-act-theme",
			group: tr.CmdGroupActions,
			title: tr.CmdToggleTheme,
			badge: "T",
			icon:  theme.IconSun,
			run: func() {
				if a.palette(cx).Dark {
					a.SetThemeMode(theme.ModeLight)
					a.showToast(a.tr().ToastThemeLight)
				} else {
					a.SetThemeMode(theme.ModeDark)
					a.showToast(a.tr().ToastThemeDark)
				}
			},
		},
		{
			id:    "cmd-act-history",
			group: tr.CmdGroupActions,
			title: tr.CmdToggleHistory,
			badge: "H",
			icon:  theme.IconBarChart,
			run: func() {
				a.ToggleSubView(ViewHistory)
			},
		},
		{
			id:    "cmd-act-pin",
			group: tr.CmdGroupActions,
			title: tr.CmdTogglePin,
			icon:  theme.IconPin,
			run: func() {
				var next bool
				a.updateSettingsField(func(s *model.Settings) {
					s.AlwaysOnTop = !s.AlwaysOnTop
					next = s.AlwaysOnTop
				})
				if next {
					a.showToast(a.tr().ToastPinnedOn)
				} else {
					a.showToast(a.tr().ToastPinnedOff)
				}
			},
		},
		{
			id:    "cmd-act-follow",
			group: tr.CmdGroupActions,
			title: tr.CmdToggleFollow,
			icon:  theme.IconActivity,
			run: func() {
				var next bool
				a.updateSettingsField(func(s *model.Settings) {
					s.AutoFollowActive = !s.AutoFollowActive
					next = s.AutoFollowActive
				})
				if next {
					a.pinConversation("")
					a.showToast(a.tr().ToastFollowOn)
				} else {
					a.showToast(a.tr().ToastFollowOff)
				}
			},
		},
		{
			id:    "cmd-act-copy",
			group: tr.CmdGroupActions,
			title: tr.CmdCopyReport,
			icon:  theme.IconCopy,
			run: func() {
				if a.activeViewSig.Get() == ViewHistory {
					a.copyHistoryReport(cx)
				} else {
					a.copyLiveReport(cx)
				}
			},
		},
		{
			id:    "cmd-act-lang",
			group: tr.CmdGroupActions,
			title: tr.CmdSwitchLang,
			icon:  theme.IconSettings,
			run: func() {
				if i18n.Normalize(a.settingsSig.Get().Language) == i18n.LangEN {
					a.SetLanguage(i18n.LangZH)
				} else {
					a.SetLanguage(i18n.LangEN)
				}
			},
		},
	}...)
	for _, act := range actions {
		if match(act.title, act.group, act.badge) {
			items = append(items, act)
		}
	}

	return items
}

func (a *App) openCommandPalette() {
	a.sessionPopoverSig.Set(false)
	a.settingsPopoverSig.Set(false)
	a.cmdQuerySig.Set("")
	a.cmdSelIdxSig.Set(0)
	a.cmdPaletteOpenSig.Set(true)
}

func (a *App) closeCommandPalette() {
	a.cmdPaletteOpenSig.Set(false)
	a.cmdQuerySig.Set("")
}

func (a *App) executeCommandItem(it cmdItem) {
	a.closeCommandPalette()
	if it.run != nil {
		it.run()
	}
}

func (a *App) buildCommandPalette(cx *core.Scope) core.Node {
	return core.Show{
		When: a.cmdPaletteOpenSig.Get,
		Then: func(cx *core.Scope) core.Node {
			// Keyboard navigation inside the open Command Palette.
			cx.OnKeyWith("up", core.KeyOptions{When: core.KeyAlways}, func() {
				if !a.cmdPaletteOpenSig.Get() {
					return
				}
				idx := a.cmdSelIdxSig.Get()
				if idx > 0 {
					a.cmdSelIdxSig.Set(idx - 1)
				}
			})
			cx.OnKeyWith("down", core.KeyOptions{When: core.KeyAlways}, func() {
				if !a.cmdPaletteOpenSig.Get() {
					return
				}
				items := a.buildCommandItems(cx)
				idx := a.cmdSelIdxSig.Get()
				if idx+1 < len(items) {
					a.cmdSelIdxSig.Set(idx + 1)
				}
			})
			cx.OnKeyWith("enter", core.KeyOptions{When: core.KeyAlways}, func() {
				if !a.cmdPaletteOpenSig.Get() {
					return
				}
				items := a.buildCommandItems(cx)
				idx := a.cmdSelIdxSig.Get()
				if idx >= 0 && idx < len(items) {
					a.executeCommandItem(items[idx])
				}
			})

			return core.View{
				TestID: "cmd-palette-backdrop",
				StyleFunc: func() core.Style {
					scrim := theme.RGBA8(15, 23, 42, 0.24)
					if a.palette(cx).Dark {
						scrim = theme.RGBA8(4, 8, 20, 0.56)
					}
					return core.Style{
						Position:       core.Absolute,
						Top:            core.Pt(0),
						Left:           core.Pt(0),
						Right:          core.Pt(0),
						Bottom:         core.Pt(0),
						Background:     scrim,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyStart,
						Padding:        core.Edges{Top: 64, Left: 24, Right: 24},
					}
				},
				OnPress: func(core.PressEvent) {
					a.closeCommandPalette()
				},
				Children: []core.Node{
					core.View{
						TestID: "cmd-palette",
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							st := theme.GlassPopoverStyle(pal, 480)
							st.MaxWidth = core.Pct(100)
							st.CornerRadius = 10
							st.Padding = core.All(0)
							st.Overflow = core.Hidden
							return st
						},
						OnPress: func(core.PressEvent) {
							// Absorb clicks inside the card so backdrop OnPress doesn't dismiss it.
						},
						Children: []core.Node{
							// Search input bar.
							core.View{
								StyleFunc: func() core.Style {
									return core.Style{
										Direction:    core.Row,
										Width:        core.Pct(100),
										Padding:      core.Symmetric(11, 14),
										AlignItems:   core.AlignCenter,
										Gap:          10,
										Borders:      core.Edges{Bottom: 1},
										BorderColors: core.EdgeColors{Bottom: a.palette(cx).Divider},
									}
								},
								Children: []core.Node{
									core.Icon{
										SVG: theme.IconSearch,
										StyleFunc: func() core.Style {
											return core.Style{Width: core.Pt(15), Height: core.Pt(15), Color: a.palette(cx).Accent, FlexShrink: core.NoShrink}
										},
									},
									core.Input{
										TestID:          "cmd-palette-input",
										Role:            core.RoleSearchField,
										AutoFocus:       true,
										Value:           a.cmdQuerySig.Get,
										PlaceholderFunc: func() string { return a.tr().CmdPalettePlaceholder },
										OnChange: func(text string) {
											a.cmdQuerySig.Set(text)
											a.cmdSelIdxSig.Set(0)
										},
										OnSubmit: func(string) {
											items := a.buildCommandItems(cx)
											idx := a.cmdSelIdxSig.Get()
											if idx >= 0 && idx < len(items) {
												a.executeCommandItem(items[idx])
											}
										},
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											return core.Style{
												FlexGrow:         1,
												FlexShrink:       core.Shrink(1),
												MinWidth:         core.Pt(0),
												FontSize:         13.5,
												Color:            pal.Ink1,
												PlaceholderColor: pal.Ink3,
												Background:       core.Transparent,
											}
										},
									},
									core.View{
										TestID:    "cmd-palette-close",
										Role:      core.RoleButton,
										LabelFunc: func() string { return "ESC" },
										StyleFunc: func() core.Style {
											return core.Style{
												Padding:      core.Symmetric(2, 6),
												CornerRadius: 6,
												Background:   a.palette(cx).SegBg,
												Cursor:       core.CursorPointer,
											}
										},
										OnPress: func(core.PressEvent) { a.closeCommandPalette() },
										Children: []core.Node{
											core.Text{
												Content: "ESC",
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 10, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink3}
												},
											},
										},
									},
								},
							},
							// Results scroll list.
							core.Scroll{
								TestID: "cmd-palette-scroll",
								Style: core.Style{
									Width:     core.Pct(100),
									MaxHeight: core.Pt(330),
								},
								Children: []core.Node{
									core.Dynamic(func(cx *core.Scope) core.Node {
										items := a.buildCommandItems(cx)
										if len(items) == 0 {
											return core.View{
												Style: core.Style{
													Padding:        core.All(24),
													AlignItems:     core.AlignCenter,
													JustifyContent: core.JustifyCenter,
												},
												Children: []core.Node{
													core.Text{
														ContentFunc: func() string { return a.tr().CmdNoResults },
														StyleFunc:   func() core.Style { return core.Style{FontSize: 12, Color: a.palette(cx).Ink3} },
													},
												},
											}
										}
										rows := make([]core.Node, 0, len(items)+3)
										lastGroup := ""
										for i, it0 := range items {
											it := it0
											idx := i
											if it.group != lastGroup {
												lastGroup = it.group
												grp := it.group
												rows = append(rows, core.Text{
													Content: grp,
													StyleFunc: func() core.Style {
														return core.Style{
															FontSize:   10,
															FontWeight: core.FontWeightSemibold,
															Color:      a.palette(cx).Ink3,
															Padding:    core.Edges{Top: 8, Right: 10, Bottom: 3, Left: 10},
														}
													},
												})
											}
											rows = append(rows, a.buildCommandRow(cx, it, idx))
										}
										return core.View{
											Style: core.Style{
												Direction: core.Column,
												Width:     core.Pct(100),
												Padding:   core.Edges{Top: 4, Right: 6, Bottom: 8, Left: 6},
												Gap:       2,
											},
											Children: rows,
										}
									}),
								},
							},
							// Subtle keyboard navigation hint footer.
							core.View{
								TestID: "cmd-palette-footer",
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									return core.Style{
										Direction:      core.Row,
										Width:          core.Pct(100),
										Padding:        core.Symmetric(7, 14),
										JustifyContent: core.JustifySpaceBetween,
										AlignItems:     core.AlignCenter,
										Background:     theme.ScaleAlpha(pal.SegBg, 0.55),
										Borders:        core.Edges{Top: 1},
										BorderColors:   core.EdgeColors{Top: pal.Divider},
									}
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().CmdPaletteFooter },
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 10, Color: a.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap}
										},
									},
									core.Text{
										Content: "⌘K",
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 10, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Ink3}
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

func (a *App) buildCommandRow(cx *core.Scope, it cmdItem, idx int) core.Node {
	hov := core.NewSignal(cx, false)
	isActive := func() bool { return a.cmdSelIdxSig.Get() == idx || hov.Get() }

	return core.View{
		TestID: it.id,
		Role:   core.RoleButton,
		Label:  it.title,
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(8, 10),
				CornerRadius:   10,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            8,
				Cursor:         core.CursorPointer,
			}
			if isActive() {
				st.Background = pal.AccentSoft
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) {
			hov.Set(true)
			a.cmdSelIdxSig.Set(idx)
		},
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress:      func(core.PressEvent) { a.executeCommandItem(it) },
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					AlignItems: core.AlignCenter,
					Gap:        9,
				},
				Children: []core.Node{
					core.Icon{
						SVG: it.icon,
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := pal.Ink2
							if it.danger {
								col = pal.Danger
							} else if isActive() {
								col = pal.Accent
							}
							return core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: col, FlexShrink: core.NoShrink}
						},
					},
					core.View{
						Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 1},
						Children: []core.Node{
							core.Text{
								MaxLines: 1,
								Content:  it.title,
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 12.5, FontWeight: core.FontWeightMedium, Color: a.palette(cx).Ink1}
								},
							},
							core.Show{
								When: func() bool { return it.subtitle != "" },
								Then: func(cx *core.Scope) core.Node {
									return core.Text{
										MaxLines: 1,
										Content:  it.subtitle,
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 10.5, Color: a.palette(cx).Ink3}
										},
									}
								},
							},
						},
					},
				},
			},
			core.Show{
				When: func() bool { return it.badge != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						Content: it.badge,
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := pal.Ink2
							if it.danger {
								col = pal.Danger
							}
							return core.Style{
								FontSize:    11,
								FontWeight:  core.FontWeightMedium,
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
	}
}

func (a *App) buildToastOverlay(cx *core.Scope) core.Node {
	return core.Show{
		When: func() bool { return a.toastMsgSig.Get() != "" },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "desktop-toast-wrap",
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(56),
					Left:           core.Pt(0),
					Right:          core.Pt(0),
					AlignItems:     core.AlignCenter,
					PointerEvents:  core.PointerEventsNone,
					JustifyContent: core.JustifyCenter,
				},
				Children: []core.Node{
					theme.FloatingPill{
						TestID:      "desktop-toast",
						Palette:     func() theme.Palette { return a.palette(cx) },
						DotColor:    func() core.Color { return a.palette(cx).Green },
						ContentFunc: a.toastMsgSig.Get,
						StyleFunc: func() core.Style {
							return core.Style{
								Padding: core.Symmetric(6, 14),
							}
						},
					},
				},
			}
		},
	}
}
