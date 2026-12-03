package desktop

import (
	"fmt"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func (a *App) buildMainCanvas(cx *core.Scope) core.Node {
	return core.View{
		TestID: "main-canvas",
		StyleFunc: func() core.Style {
			return core.Style{
				Direction:  core.Column,
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				MinHeight:  core.Pt(0),
				Width:      core.Pct(100),
				Height:     core.Pct(100),
				Padding:    core.All(0),
				Gap:        0,
				Background: a.palette(cx).ShellBg,
			}
		},
		Children: []core.Node{
			a.buildFlightHeroRibbon(cx),
			a.buildFlightSplitBody(cx),
		},
	}
}

func (a *App) currentScopeView() (model.ConversationSnapshot, scopeView, bool) {
	conv, ok := a.currentConversation()
	if !ok {
		return model.ConversationSnapshot{}, scopeView{}, false
	}
	return conv, a.buildScopeView(conv), true
}

func (a *App) buildMainHeader(cx *core.Scope) core.Node {
	return core.View{
		TestID:  "main-header",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		Style: core.Style{
			Direction:      core.Row,
			Padding:        core.Edges{Top: 2, Right: 4, Bottom: 0, Left: 4},
			JustifyContent: core.JustifySpaceBetween,
			AlignItems:     core.AlignEnd,
			Gap:            12,
			FlexShrink:     core.NoShrink,
		},
		Children: []core.Node{
			// Left: current scope title (+ monochrome 3-way cost split only in whole-tree view).
			core.View{
				Style: core.Style{
					Direction:  core.Column,
					Gap:        6,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        8,
							AlignItems: core.AlignBaseline,
						},
						Children: []core.Node{
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									conv, vm, ok := a.currentScopeView()
									if !ok {
										return ""
									}
									tr := a.tr()
									if vm.isTreeView {
										if conv.Title != "" {
											return conv.Title
										}
										return tr.WholeTree
									}
									return tr.AgentName(vm.activeAgent.ID, vm.activeAgent.Name)
								},
								StyleFunc: func() core.Style {
									lm := a.layoutMetrics(cx)
									return core.Style{
										FontSize:      lm.headerTitleSize,
										FontWeight:    core.FontWeightSemibold,
										LetterSpacing: -0.3,
										Color:         a.palette(cx).Ink1,
										FlexShrink:    core.Shrink(1),
										MinWidth:      core.Pt(0),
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
									if vm.isTreeView {
										return fmt.Sprintf(a.tr().TreeSubtitle, len(conv.Subagents))
									}
									return vm.activeAgent.ModelDisplay
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize: 12,
										Color:    a.palette(cx).Ink2,
									}
								},
							},
						},
					},
					core.Show{
						When: func() bool {
							_, vm, ok := a.currentScopeView()
							return ok && vm.isTreeView
						},
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "hdr-split",
								Style: core.Style{
									Direction:  core.Row,
									Gap:        8,
									AlignItems: core.AlignCenter,
								},
								Children: []core.Node{
									a.costRatioPair(cx,
										func() string { return a.tr().CostTotal },
										func() string {
											_ = a.animTickSig.Get()
											conv, _, _ := a.currentScopeView()
											return theme.FormatUSD(a.springs.Value("hdrAll", conv.TreeMetrics.SessionCostUSD))
										},
									),
									core.Text{
										Content: "/",
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 11.5, Color: a.palette(cx).Ink3}
										},
									},
									a.costRatioPair(cx,
										func() string { return a.tr().CostRoot },
										func() string {
											_ = a.animTickSig.Get()
											conv, _, _ := a.currentScopeView()
											return theme.FormatUSD(a.springs.Value("hdrRoot", conv.Root.Metrics.SessionCostUSD))
										},
									),
									core.Text{
										Content: "/",
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 11.5, Color: a.palette(cx).Ink3}
										},
									},
									a.costRatioPair(cx,
										func() string { return a.tr().CostSub },
										func() string {
											_ = a.animTickSig.Get()
											conv, _, _ := a.currentScopeView()
											return theme.FormatUSD(a.springs.Value("hdrSub", conv.SubagentsCostUSD))
										},
									),
								},
							}
						},
						Else: func(cx *core.Scope) core.Node {
							backHov := core.NewSignal(cx, false)
							return core.View{
								TestID: "hdr-single-nav",
								Style: core.Style{
									Direction:  core.Row,
									Gap:        8,
									AlignItems: core.AlignCenter,
								},
								Children: []core.Node{
									core.View{
										TestID:    "single-back-tree",
										Role:      core.RoleButton,
										LabelFunc: func() string { return a.tr().WholeTree },
										StyleFunc: func() core.Style {
											pal := a.palette(cx)
											bg := pal.SegBg
											if backHov.Get() {
												bg = pal.AccentSoft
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
										OnMouseEnter: func(core.MouseEvent) { backHov.Set(true) },
										OnMouseLeave: func(core.MouseEvent) { backHov.Set(false) },
										OnPress:      func(core.PressEvent) { a.FocusAgent(scopeAll) },
										Children: []core.Node{
											core.Icon{
												SVG: theme.IconChevronLeft,
												StyleFunc: func() core.Style {
													pal := a.palette(cx)
													col := pal.Ink3
													if backHov.Get() {
														col = pal.Accent
													}
													return core.Style{Width: core.Pt(10), Height: core.Pt(10), Color: col}
												},
											},
											core.Text{
												ContentFunc: func() string { return a.tr().WholeTree },
												StyleFunc: func() core.Style {
													pal := a.palette(cx)
													col := pal.Ink2
													if backHov.Get() {
														col = pal.Accent
													}
													return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: col, WhiteSpace: core.WhiteSpaceNoWrap}
												},
											},
										},
									},
									core.Text{
										ContentFunc: func() string {
											conv, vm, ok := a.currentScopeView()
											if !ok {
												return ""
											}
											share := 0.0
											if conv.TreeMetrics.SessionCostUSD > 0 {
												share = (vm.metrics.SessionCostUSD / conv.TreeMetrics.SessionCostUSD) * 100
											}
											return fmt.Sprintf("%s (%.0f%%) · %s",
												theme.FormatUSD(vm.metrics.SessionCostUSD),
												share,
												fmt.Sprintf(a.tr().SwimlaneLaneReqFmt, len(vm.requests)),
											)
										},
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:    11.5,
												FontVariant: core.FontTabularNums,
												Color:       a.palette(cx).Ink3,
												WhiteSpace:  core.WhiteSpaceNoWrap,
											}
										},
									},
								},
							}
						},
					},
				},
			},
			// Right: quiet activity hint + dev controls OR production quick glass icon buttons.
			core.View{
				StyleFunc: func() core.Style {
					lm := a.layoutMetrics(cx)
					return core.Style{
						Direction:  core.Column,
						Padding:    core.Edges{Top: lm.headerRightPadT},
						AlignItems: core.AlignEnd,
						Gap:        6,
						FlexShrink: core.NoShrink,
					}
				},
				Children: []core.Node{
					core.Show{
						When: func() bool { return a.opts.ShowDevToolbar },
						Then: func(cx *core.Scope) core.Node {
							return a.buildDevControls(cx)
						},
						Else: func(cx *core.Scope) core.Node {
							return a.buildQuickActions(cx)
						},
					},
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        7,
							AlignItems: core.AlignCenter,
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									_, vm, ok := a.currentScopeView()
									tr := a.tr()
									if !ok || !vm.hasLatestReq {
										return tr.NoRequests
									}
									if vm.isTreeView {
										src := tr.AgentName(vm.latestReq.AgentID, vm.latestSource)
										return fmt.Sprintf(tr.RecentFmt, vm.latestReq.Seq, theme.ShortName(src, 18))
									}
									return fmt.Sprintf(tr.RecentNodeFmt, vm.latestReq.Seq)
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    12,
										FontVariant: core.FontTabularNums,
										Color:       a.palette(cx).Ink2,
										WhiteSpace:  core.WhiteSpaceNoWrap,
									}
								},
							},
							theme.StatusDot{
								TestID: "hdr-pulse",
								Size:   6.5,
								Color: func() core.Color {
									pal := a.palette(cx)
									if conv, ok := a.currentConversation(); ok && conv.Running {
										return pal.Accent
									}
									return pal.Ink3
								},
								Breathing: func() bool {
									conv, ok := a.currentConversation()
									return ok && conv.Running
								},
								Phase: a.breathingPhase,
							},
						},
					},
				},
			},
		},
	}
}

func (a *App) buildQuickActions(cx *core.Scope) core.Node {
	cmdHov := core.NewSignal(cx, false)
	followHov := core.NewSignal(cx, false)

	return core.View{
		TestID: "hdr-quick-actions",
		Style: core.Style{
			Direction:  core.Row,
			Gap:        5,
			AlignItems: core.AlignCenter,
		},
		Children: []core.Node{
			// 1. Spotlight Command Palette trigger capsule (⌘K).
			core.View{
				TestID:    "quick-cmd-btn",
				Role:      core.RoleButton,
				LabelFunc: func() string { return a.tr().CmdPaletteTip },
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					bg := pal.CardBg
					if cmdHov.Get() {
						bg = pal.CardHover
					}
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          4,
						Height:       core.Pt(24),
						Padding:      core.Symmetric(0, 8),
						CornerRadius: 12,
						Background:   bg,
						BorderWidth:  1,
						BorderColor:  pal.RimEdge,
						Cursor:       core.CursorPointer,
						Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}},
					}
				},
				OnMouseEnter: func(core.MouseEvent) { cmdHov.Set(true) },
				OnMouseLeave: func(core.MouseEvent) { cmdHov.Set(false) },
				OnPress:      func(core.PressEvent) { a.openCommandPalette() },
				Children: []core.Node{
					core.Icon{
						SVG: theme.IconSearch,
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(11), Height: core.Pt(11), Color: a.palette(cx).Ink2}
						},
					},
					core.Text{
						Content: "⌘K",
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    10,
								FontWeight:  core.FontWeightSemibold,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink2,
								WhiteSpace:  core.WhiteSpaceNoWrap,
							}
						},
					},
				},
			},
			// 2. Auto-Follow active session live toggle capsule.
			core.View{
				TestID:    "quick-follow-btn",
				Role:      core.RoleButton,
				LabelFunc: func() string { return a.tr().AutoFollowShort },
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					on := a.settingsSig.Get().AutoFollowActive
					bg := pal.CardBg
					border := pal.RimEdge
					if on {
						bg = pal.AccentSoft
						border = theme.WithAlpha(pal.Accent, 0.28)
					} else if followHov.Get() {
						bg = pal.CardHover
					}
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          5,
						Height:       core.Pt(24),
						Padding:      core.Symmetric(0, 9),
						CornerRadius: 12,
						Background:   bg,
						BorderWidth:  1,
						BorderColor:  border,
						Cursor:       core.CursorPointer,
						Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}},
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
								return pal.Accent
							}
							return pal.Ink3
						},
						Breathing: func() bool { return a.settingsSig.Get().AutoFollowActive && a.snapSig.Get().RunningCount > 0 },
						Phase:     a.breathingPhase,
					},
					core.Text{
						ContentFunc: func() string {
							if a.settingsSig.Get().AutoFollowActive {
								return a.tr().AutoFollowOn
							}
							return a.tr().AutoFollowLocked
						},
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							col := pal.Ink2
							if a.settingsSig.Get().AutoFollowActive {
								col = pal.Accent
							}
							return core.Style{
								FontSize:   10.5,
								FontWeight: core.FontWeightMedium,
								Color:      col,
								WhiteSpace: core.WhiteSpaceNoWrap,
							}
						},
					},
				},
			},
			// 3. Unified serene macOS glass toolbar capsule (Inspector · HUD · Copy · Theme · Pin).
			core.View{
				TestID: "hdr-tool-group",
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          1,
						Height:       core.Pt(24),
						Padding:      core.Symmetric(0, 3),
						CornerRadius: 12,
						Background:   pal.CardBg,
						BorderWidth:  1,
						BorderColor:  pal.RimEdge,
						Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}},
					}
				},
				Children: []core.Node{
					theme.GlassIconButton{
						TestID:    "header-inspect-btn",
						Palette:   func() theme.Palette { return a.palette(cx) },
						SVG:       theme.IconInspector,
						Size:      20,
						IconSize:  11.5,
						Radius:    9,
						Active:    func() bool { return a.inspectorOpenSig.Get() },
						LabelFunc: func() string { return a.tr().InspectorTitle },
						OnPress: func() {
							if a.inspectorOpenSig.Get() {
								a.CloseInspector()
							} else {
								a.OpenInspectorForCurrent()
							}
						},
					},
					theme.GlassIconButton{
						TestID:    "hud-toggle-btn",
						Palette:   func() theme.Palette { return a.palette(cx) },
						SVG:       theme.IconHUD,
						Size:      20,
						IconSize:  11.5,
						Radius:    9,
						Active:    func() bool { return a.hudModeSig.Get() },
						LabelFunc: func() string { return a.tr().HUDToggleTip },
						OnPress:   func() { a.ToggleHUDMode(cx) },
					},
					theme.GlassIconButton{
						TestID:    "copy-report-btn",
						Palette:   func() theme.Palette { return a.palette(cx) },
						SVG:       theme.IconCopy,
						Size:      20,
						IconSize:  11.5,
						Radius:    9,
						LabelFunc: func() string { return a.tr().CopyReportTip },
						OnPress:   func() { a.copyLiveReport(cx) },
					},
					theme.GlassIconButton{
						TestID:   "quick-theme-btn",
						Palette:  func() theme.Palette { return a.palette(cx) },
						Size:     20,
						IconSize: 11.5,
						Radius:   9,
						SVGFunc: func() *core.SVG {
							if a.palette(cx).Dark {
								return theme.IconMoon
							}
							return theme.IconSun
						},
						LabelFunc: func() string { return a.tr().QuickThemeTip },
						OnPress: func() {
							if a.palette(cx).Dark {
								a.SetThemeMode(theme.ModeLight)
								a.showToast(a.tr().ToastThemeLight)
							} else {
								a.SetThemeMode(theme.ModeDark)
								a.showToast(a.tr().ToastThemeDark)
							}
						},
					},
					theme.GlassIconButton{
						TestID:    "quick-pin-btn",
						Palette:   func() theme.Palette { return a.palette(cx) },
						SVG:       theme.IconPin,
						Size:      20,
						IconSize:  11.5,
						Radius:    9,
						Active:    func() bool { return a.settingsSig.Get().AlwaysOnTop },
						LabelFunc: func() string { return a.tr().QuickPinTip },
						OnPress: func() {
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
				},
			},
		},
	}
}

func (a *App) buildDevControls(cx *core.Scope) core.Node {
	themeHov := core.NewSignal(cx, false)
	liveHov := core.NewSignal(cx, false)
	burstPressed := core.NewSignal(cx, false)

	items := []core.Node{
		// Light / Dark glass toggle pill.
		core.View{
			TestID: "dev-theme-btn",
			Role:   core.RoleButton,
			LabelFunc: func() string {
				if a.palette(cx).Dark {
					return a.tr().DevDarkGlass
				}
				return a.tr().DevLightGlass
			},
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				bg := pal.CardBg
				if themeHov.Get() {
					bg = pal.CardHover
				}
				return core.Style{
					Direction:    core.Row,
					Gap:          5,
					AlignItems:   core.AlignCenter,
					Padding:      core.Symmetric(4, 10),
					CornerRadius: 999,
					Background:   bg,
					BorderWidth:  1,
					BorderColor:  pal.RimEdge,
					Cursor:       core.CursorPointer,
					Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}},
				}
			},
			OnMouseEnter: func(core.MouseEvent) { themeHov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { themeHov.Set(false) },
			OnPress: func(core.PressEvent) {
				if a.palette(cx).Dark {
					a.SetThemeMode(theme.ModeLight)
				} else {
					a.SetThemeMode(theme.ModeDark)
				}
			},
			Children: []core.Node{
				core.Icon{
					SVGFunc: func() *core.SVG {
						if a.palette(cx).Dark {
							return theme.IconMoon
						}
						return theme.IconSun
					},
					StyleFunc: func() core.Style {
						return core.Style{Width: core.Pt(12), Height: core.Pt(12), Color: a.palette(cx).Ink2}
					},
				},
				core.Text{
					ContentFunc: func() string {
						if a.palette(cx).Dark {
							return a.tr().DevDarkGlass
						}
						return a.tr().DevLightGlass
					},
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:   11,
							FontWeight: core.FontWeightMedium,
							Color:      a.palette(cx).Ink1,
							WhiteSpace: core.WhiteSpaceNoWrap,
						}
					},
				},
			},
		},
	}

	if a.opts.OnToggleLive != nil {
		items = append(items, core.View{
			TestID: "dev-live-btn",
			Role:   core.RoleButton,
			LabelFunc: func() string {
				if a.liveRunningSig.Get() {
					return a.tr().DevLive
				}
				return a.tr().DevPaused
			},
			StyleFunc: func() core.Style {
				pal := a.palette(cx)
				bg := pal.CardBg
				if liveHov.Get() {
					bg = pal.CardHover
				}
				return core.Style{
					Direction:    core.Row,
					Gap:          5,
					AlignItems:   core.AlignCenter,
					Padding:      core.Symmetric(4, 10),
					CornerRadius: 999,
					Background:   bg,
					BorderWidth:  1,
					BorderColor:  pal.RimEdge,
					Cursor:       core.CursorPointer,
					Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true}},
				}
			},
			OnMouseEnter: func(core.MouseEvent) { liveHov.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { liveHov.Set(false) },
			OnPress: func(core.PressEvent) {
				a.liveRunningSig.Set(a.opts.OnToggleLive())
			},
			Children: []core.Node{
				theme.StatusDot{
					TestID: "dev-live-dot",
					Size:   6,
					Color: func() core.Color {
						pal := a.palette(cx)
						if a.liveRunningSig.Get() {
							return pal.Accent
						}
						return pal.Ink3
					},
					Breathing: a.liveRunningSig.Get,
					Phase:     a.breathingPhase,
				},
				core.Text{
					ContentFunc: func() string {
						if a.liveRunningSig.Get() {
							return a.tr().DevLive
						}
						return a.tr().DevPaused
					},
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:   11,
							FontWeight: core.FontWeightMedium,
							Color:      a.palette(cx).Ink1,
							WhiteSpace: core.WhiteSpaceNoWrap,
						}
					},
				},
			},
		})
	}

	if a.opts.OnTriggerBurst != nil {
		items = append(items, core.View{
			TestID:    "dev-burst-btn",
			Role:      core.RoleButton,
			LabelFunc: func() string { return a.tr().DevBurst },
			StyleFunc: func() core.Style {
				st := core.Style{
					Padding:      core.Symmetric(4, 11),
					CornerRadius: 999,
					Background:   a.palette(cx).Accent,
					Cursor:       core.CursorPointer,
				}
				if burstPressed.Get() {
					st.Opacity = core.Alpha(0.86)
				}
				return st
			},
			OnPressDown: func(core.PressEvent) { burstPressed.Set(true) },
			OnPressUp:   func(core.PressEvent) { burstPressed.Set(false) },
			OnPress:     func(core.PressEvent) { a.opts.OnTriggerBurst() },
			Children: []core.Node{
				core.Text{
					ContentFunc: func() string { return a.tr().DevBurst },
					Style: core.Style{
						FontSize:   11,
						FontWeight: core.FontWeightSemibold,
						Color:      core.RGB(0xFFFFFF),
						WhiteSpace: core.WhiteSpaceNoWrap,
					},
				},
			},
		})
	}

	return core.View{
		TestID: "dev-controls",
		Style: core.Style{
			Direction:  core.Row,
			Gap:        6,
			AlignItems: core.AlignCenter,
		},
		Children: items,
	}
}

func (a *App) costRatioPair(cx *core.Scope, label, val func() string) core.Node {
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
						FontSize:   12,
						Color:      a.palette(cx).Ink2,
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

func (a *App) buildEmptyState(cx *core.Scope) core.Node {
	histBtnHov := core.NewSignal(cx, false)

	return core.View{
		TestID: "live-empty-canvas",
		Style: core.Style{
			Direction:      core.Column,
			FlexGrow:       1,
			MinWidth:       core.Pt(0),
			Height:         core.Pct(100),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(24),
		},
		Children: []core.Node{
			theme.GlassCard{
				Palette: func() theme.Palette { return a.palette(cx) },
				Options: theme.CardOptions{
					TestID:  "live-empty-card",
					Radius:  24,
					Padding: core.Symmetric(28, 32),
					Gap:     14,
					StyleFunc: func() core.Style {
						return core.Style{
							Width:      core.Pt(360),
							AlignItems: core.AlignCenter,
						}
					},
				},
				Children: []core.Node{
					// Brand-new luminous obsidian-sapphire Liquid Glass orbital emblem.
					theme.BrandEmblem{
						TestID:    "empty-brand-emblem",
						Size:      56,
						Breathing: func() bool { return true },
						Phase:     a.breathingPhase,
					},
					core.View{
						Style: core.Style{
							Direction:  core.Column,
							AlignItems: core.AlignCenter,
							Gap:        5,
						},
						Children: []core.Node{
							core.Text{
								Content: "Antigravity Monitor",
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:      17,
										FontWeight:    core.FontWeightSemibold,
										LetterSpacing: -0.2,
										Color:         a.palette(cx).Ink1,
									}
								},
							},
							core.Text{
								ContentFunc: func() string { return a.tr().WaitingData },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   12.5,
										FontWeight: core.FontWeightMedium,
										Color:      a.palette(cx).Ink2,
										TextAlign:  core.TextAlignCenter,
									}
								},
							},
							core.Text{
								ContentFunc: func() string { return a.tr().EmptyHint },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:  11,
										Color:     a.palette(cx).Ink3,
										TextAlign: core.TextAlignCenter,
									}
								},
							},
						},
					},
					// Direct frosted CTA pill to jump into Usage History even with no active session.
					core.View{
						TestID:    "empty-history-btn",
						Role:      core.RoleButton,
						LabelFunc: func() string { return a.tr().EmptyViewHistory },
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							bg := pal.CardHover
							if histBtnHov.Get() {
								bg = pal.CardActive
							}
							return core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          6,
								Padding:      core.Symmetric(7, 14),
								CornerRadius: 999,
								Background:   bg,
								BorderWidth:  1,
								BorderColor:  pal.RimEdge,
								Cursor:       core.CursorPointer,
								Shadows: []core.BoxShadow{
									{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
									{Offset: core.Point{Y: 2}, Blur: 8, Color: pal.ShadowPill},
								},
							}
						},
						OnMouseEnter: func(core.MouseEvent) { histBtnHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { histBtnHov.Set(false) },
						OnPress:      func(core.PressEvent) { a.SetActiveView(ViewHistory) },
						Children: []core.Node{
							core.Icon{
								SVG: theme.IconBarChart,
								StyleFunc: func() core.Style {
									return core.Style{
										Width:  core.Pt(13),
										Height: core.Pt(13),
										Color:  a.palette(cx).Accent,
									}
								},
							},
							core.Text{
								ContentFunc: func() string { return a.tr().EmptyViewHistory },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   12,
										FontWeight: core.FontWeightMedium,
										Color:      a.palette(cx).Ink1,
										WhiteSpace: core.WhiteSpaceNoWrap,
									}
								},
							},
						},
					},
				},
			},
		},
	}
}
