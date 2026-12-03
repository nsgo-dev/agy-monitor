package desktop

import (
	"fmt"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

// buildFlightTopBar renders the v5.0 Obsidian Flight Deck 46px unified top command bar,
// replacing the legacy 250px left sidebar and reclaiming 100% horizontal viewport width.
func (a *App) buildFlightTopBar(cx *core.Scope) core.Node {
	navBtn := func(
		testID string,
		active func() bool,
		label func() string,
		badge func() (string, bool),
		onPress func(),
	) core.Node {
		hov := core.NewSignal(cx, false)
		return core.View{
			TestID:    testID,
			Role:      core.RoleButton,
			Selected:  active,
			LabelFunc: label,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				st := core.Style{
					Direction:    core.Row,
					AlignItems:   core.AlignCenter,
					Gap:          5,
					Padding:      core.Symmetric(4.5, 10),
					CornerRadius: 5,
					Cursor:       core.CursorPointer,
					FlexShrink:   core.NoShrink,
				}
				if active() {
					st.Background = pal.CardActive
					st.Shadows = []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}}
				} else if hov.Get() {
					st.Background = pal.CardHover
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
						col := pal.Ink2
						w := core.FontWeightMedium
						if active() {
							col = pal.Ink1
							w = core.FontWeightSemibold
						} else if hov.Get() {
							col = pal.Ink1
						}
						return core.Style{
							FontSize:   11.5,
							FontWeight: w,
							Color:      col,
							WhiteSpace: core.WhiteSpaceNoWrap,
						}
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
						return core.Text{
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
						}
					},
				},
			},
		}
	}

	barIconBtn := func(testID string, svg func() *core.SVG, label func() string, active func() bool, onPress func()) core.Node {
		hov := core.NewSignal(cx, false)
		return core.View{
			TestID:    testID,
			Role:      core.RoleButton,
			LabelFunc: label,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				isAct := active != nil && active()
				bg := pal.ShellBg
				bd := pal.Divider
				if isAct {
					bg = pal.AccentSoft
					bd = theme.WithAlpha(pal.Accent, 0.35)
				} else if hov.Get() {
					bg = pal.CardHover
				}
				return core.Style{
					Width:          core.Pt(27),
					Height:         core.Pt(26),
					CornerRadius:   6,
					Background:     bg,
					BorderWidth:    1,
					BorderColor:    bd,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Cursor:         core.CursorPointer,
					FlexShrink:     core.NoShrink,
				}
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { onPress() },
			Children: []core.Node{
				core.Icon{
					SVGFunc: svg,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink2
						if active != nil && active() {
							col = pal.Accent
						} else if hov.Get() {
							col = pal.Ink1
						}
						return core.Style{Width: core.Pt(13), Height: core.Pt(13), Color: col}
					},
				},
			},
		}
	}

	barTextBtn := func(testID string, label func() string, onPress func()) core.Node {
		hov := core.NewSignal(cx, false)
		return core.View{
			TestID:    testID,
			Role:      core.RoleButton,
			LabelFunc: label,
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				bg := pal.ShellBg
				if hov.Get() {
					bg = pal.CardHover
				}
				return core.Style{
					Height:         core.Pt(26),
					Padding:        core.Symmetric(0, 8),
					CornerRadius:   6,
					Background:     bg,
					BorderWidth:    1,
					BorderColor:    pal.Divider,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Cursor:         core.CursorPointer,
					FlexShrink:     core.NoShrink,
				}
			},
			OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
			OnPress:      func(core.PressEvent) { onPress() },
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc: func() core.Style {
						pal := a.palette(cx)
						col := pal.Ink2
						if hov.Get() {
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
		}
	}

	followHov := core.NewSignal(cx, false)
	backTreeHov := core.NewSignal(cx, false)
	burstHov := core.NewSignal(cx, false)

	return core.View{
		TestID:  "flight-topbar",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			tb := nsgodesktop.TitleBar(cx)
			leftPad := core.Points(14)
			if tb.Left > 0 {
				leftPad = tb.Left + 8
			}
			return core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Height:         core.Pt(46),
				Padding:        core.Edges{Left: leftPad, Right: 14},
				Background:     pal.SidebarBg,
				Borders:        core.Edges{Bottom: 1},
				BorderColors:   core.EdgeColors{Bottom: pal.Divider},
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            10,
				FlexShrink:     core.NoShrink,
			}
		},
		Children: []core.Node{
			// Left: Session Switcher Pill + Single-Agent Breadcrumb (when focused on a single node)
			core.View{
				TestID: "main-header",
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        7,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
				},
				Children: []core.Node{
					a.buildSessionSwitcher(cx),
					// Single-agent scope breadcrumb (click to return to Whole Tree)
					core.Show{
						When: func() bool {
							_, vm, ok := a.currentScopeView()
							return ok && !vm.isTreeView && a.activeViewSig.Get() == ViewLive
						},
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
								Children: []core.Node{
									core.View{
										TestID:    "node-combined",
										Role:      core.RoleButton,
										LabelFunc: func() string { return a.tr().BackToWholeTree },
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											bg := pal.AccentSoft
											if backTreeHov.Get() {
												bg = theme.WithAlpha(pal.Accent, 0.22)
											}
											return core.Style{
												Direction:    core.Row,
												AlignItems:   core.AlignCenter,
												Gap:          3,
												Height:       core.Pt(24),
												Padding:      core.Symmetric(0, 8),
												CornerRadius: 5,
												Background:   bg,
												Cursor:       core.CursorPointer,
												FlexShrink:   core.NoShrink,
											}
										},
										OnMouseEnter: func(core.MouseEvent) { backTreeHov.Set(true) },
										OnMouseLeave: func(core.MouseEvent) { backTreeHov.Set(false) },
										OnPress:      func(core.PressEvent) { a.FocusAgent(scopeAll) },
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string { return "‹ " + a.tr().WholeTree },
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 10.5, FontWeight: core.FontWeightSemibold, Color: a.palette(cx).Accent, WhiteSpace: core.WhiteSpaceNoWrap}
												},
											},
										},
									},
									core.Text{
										MaxLines: 1,
										ContentFunc: func() string {
											_, vm, ok := a.currentScopeView()
											if !ok || vm.activeAgent.ID == "" {
												return ""
											}
											return a.tr().AgentName(vm.activeAgent.ID, vm.activeAgent.Name)
										},
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   12,
												FontWeight: core.FontWeightSemibold,
												Color:      a.palette(cx).Ink1,
												FlexShrink: core.NoShrink,
												WhiteSpace: core.WhiteSpaceNoWrap,
											}
										},
									},
								},
							}
						},
					},
				},
			},
			// Center: 4-View Mission Control Segmented Navigation
			core.View{
				TestID: "mission-nav",
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          2,
						Padding:      core.All(3),
						CornerRadius: 8,
						Background:   pal.ShellBg,
						BorderWidth:  1,
						BorderColor:  pal.Divider,
						FlexShrink:   core.NoShrink,
					}
				},
				Children: []core.Node{
					navBtn(
						"nav-live",
						func() bool { return a.activeViewSig.Get() == ViewLive },
						func() string { return a.tr().NavOverview },
						nil,
						func() { a.SetActiveView(ViewLive) },
					),
					navBtn(
						"nav-agents",
						func() bool { return a.activeViewSig.Get() == ViewAgents },
						func() string { return a.tr().NavAgents },
						func() (string, bool) {
							conv, _, an, ok := a.currentAnalytics()
							if !ok {
								return "", false
							}
							total := 1 + len(conv.Subagents)
							if an.ActiveCount > 0 {
								return fmt.Sprintf("%d/%d", an.ActiveCount, total), true
							}
							return fmt.Sprintf("%d", total), false
						},
						func() { a.SetActiveView(ViewAgents) },
					),
					navBtn(
						"nav-cost",
						func() bool { return a.activeViewSig.Get() == ViewCost },
						func() string { return a.tr().NavCost },
						func() (string, bool) {
							_, _, an, ok := a.currentAnalytics()
							if !ok || len(an.Models) == 0 {
								return "", false
							}
							return fmt.Sprintf("%d", len(an.Models)), false
						},
						func() { a.SetActiveView(ViewCost) },
					),
					navBtn(
						"history-nav-btn",
						func() bool { return a.activeViewSig.Get() == ViewHistory },
						func() string { return a.tr().NavHistory },
						nil,
						func() { a.SetActiveView(ViewHistory) },
					),
				},
			},
			// Right: Command Palette, Live Concurrency/Follow Status, Quick Controls & Settings
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        5,
					FlexShrink: core.NoShrink,
				},
				Children: []core.Node{
					barTextBtn("quick-cmd-btn", func() string { return "⌘K" }, func() { a.openCommandPalette() }),
					// Live concurrency / Auto-follow status pill
					core.View{
						TestID: "quick-follow-btn",
						Role:   core.RoleButton,
						LabelFunc: func() string {
							if a.settingsSig.Get().AutoFollowActive {
								return a.tr().AutoFollowOn
							}
							return a.tr().AutoFollowLocked
						},
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							on := a.settingsSig.Get().AutoFollowActive
							bg := pal.ShellBg
							bd := pal.Divider
							if on {
								bg = theme.WithAlpha(pal.Green, 0.10)
								bd = theme.WithAlpha(pal.Green, 0.35)
							}
							if followHov.Get() {
								bg = pal.CardHover
							}
							return core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          5,
								Height:       core.Pt(26),
								Padding:      core.Symmetric(0, 9),
								CornerRadius: 6,
								Background:   bg,
								BorderWidth:  1,
								BorderColor:  bd,
								Cursor:       core.CursorPointer,
								FlexShrink:   core.NoShrink,
							}
						},
						OnMouseEnter: func(core.MouseEvent) { followHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { followHov.Set(false) },
						OnPress: func(core.PressEvent) {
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
						Children: []core.Node{
							theme.StatusDot{
								Size: 5.5,
								Color: func() core.Color {
									pal := a.palette(cx)
									if a.settingsSig.Get().AutoFollowActive {
										return pal.Green
									}
									return pal.Ink3
								},
								Breathing: func() bool { return a.settingsSig.Get().AutoFollowActive },
								Phase:     a.breathingPhase,
							},
							core.Text{
								ContentFunc: func() string {
									if !a.settingsSig.Get().AutoFollowActive {
										return a.tr().AutoFollowLocked
									}
									_, _, an, ok := a.currentAnalytics()
									if ok && an.ActiveCount > 0 {
										return fmt.Sprintf(a.tr().RunningBadge, an.ActiveCount)
									}
									return a.tr().AutoFollowOn
								},
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									col := pal.Ink3
									if a.settingsSig.Get().AutoFollowActive {
										col = pal.Green
									}
									return core.Style{
										FontSize:    10.5,
										FontWeight:  core.FontWeightSemibold,
										FontVariant: core.FontTabularNums,
										Color:       col,
										WhiteSpace:  core.WhiteSpaceNoWrap,
									}
								},
							},
						},
					},
					barIconBtn(
						"header-inspect-btn",
						func() *core.SVG { return theme.IconInspector },
						func() string { return a.tr().CmdToggleInspector },
						a.inspectorOpenSig.Get,
						func() {
							if a.inspectorOpenSig.Get() {
								a.CloseInspector()
							} else {
								a.OpenInspectorForCurrent()
							}
						},
					),
					barIconBtn(
						"copy-report-btn",
						func() *core.SVG { return theme.IconCopy },
						func() string { return a.tr().CopyReportTip },
						nil,
						func() { a.copyLiveReport(cx) },
					),
					barIconBtn(
						"quick-theme-btn",
						func() *core.SVG {
							if a.palette(cx).Dark {
								return theme.IconSun
							}
							return theme.IconMoon
						},
						func() string { return a.tr().QuickThemeTip },
						nil,
						func() {
							if a.palette(cx).Dark {
								a.SetThemeMode(theme.ModeLight)
								a.showToast(a.tr().ToastThemeLight)
							} else {
								a.SetThemeMode(theme.ModeDark)
								a.showToast(a.tr().ToastThemeDark)
							}
						},
					),
					barIconBtn(
						"quick-pin-btn",
						func() *core.SVG { return theme.IconPin },
						func() string { return a.tr().QuickPinTip },
						func() bool { return a.settingsSig.Get().AlwaysOnTop },
						func() {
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
					),
					barTextBtn("hud-toggle-btn", func() string { return "HUD" }, func() { a.ToggleHUDMode(cx) }),
					a.buildSettingsPopover(cx),
					// Dev-only burst trigger when ShowDevToolbar is active (mock/test demos)
					core.Show{
						When: func() bool { return a.opts.ShowDevToolbar && a.opts.OnTriggerBurst != nil },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID:    "dev-burst-btn",
								Role:      core.RoleButton,
								LabelFunc: func() string { return a.tr().DevBurst },
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									bg := pal.Accent
									if burstHov.Get() {
										bg = theme.WithAlpha(pal.Accent, 0.85)
									}
									return core.Style{
										Height:         core.Pt(26),
										Padding:        core.Symmetric(0, 9),
										CornerRadius:   6,
										Background:     bg,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifyCenter,
										Cursor:         core.CursorPointer,
										FlexShrink:     core.NoShrink,
									}
								},
								OnMouseEnter: func(core.MouseEvent) { burstHov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { burstHov.Set(false) },
								OnPress:      func(core.PressEvent) { a.opts.OnTriggerBurst() },
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().DevBurst },
										StyleFunc: func() core.Style {
											col := core.RGB(0x07080B)
											if !a.palette(cx).Dark {
												col = core.RGB(0xFFFFFF)
											}
											return core.Style{FontSize: 10.5, FontWeight: core.FontWeightSemibold, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
										},
									},
								},
							}
						},
					},
				},
			},
		},
	}
}
