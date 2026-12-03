package desktop

import (
	"fmt"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	appupdater "github.com/nsgo-dev/agy-monitor/apps/monitor/internal/updater"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func (a *App) buildSessionSwitcher(cx *core.Scope) core.Node {
	pickerHovered := core.NewSignal(cx, false)

	trigger := core.View{
		TestID: "session-picker-inner",
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          7,
				Height:       core.Pt(28),
				Padding:      core.Symmetric(0, 10),
				CornerRadius: 6,
				Background:   pal.ShellBg,
				BorderWidth:  1,
				BorderColor:  pal.Divider,
				Cursor:       core.CursorPointer,
				MaxWidth:     core.Pt(240),
				FlexShrink:   core.Shrink(2),
				MinWidth:     core.Pt(80),
				Overflow:     core.Hidden,
			}
			if pickerHovered.Get() || a.sessionPopoverSig.Get() {
				st.BorderColor = theme.WithAlpha(pal.Accent, 0.45)
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { pickerHovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { pickerHovered.Set(false) },
		Children: []core.Node{
			theme.StatusDot{
				Size: 6,
				Color: func() core.Color {
					pal := a.palette(cx)
					if conv, ok := a.currentConversation(); ok && conv.Running {
						return pal.Accent
					}
					return pal.DotIdle
				},
				Breathing: func() bool {
					conv, ok := a.currentConversation()
					return ok && conv.Running
				},
				Phase: a.breathingPhase,
			},
			core.Text{
				MaxLines: 1,
				ContentFunc: func() string {
					if conv, ok := a.currentConversation(); ok && conv.Title != "" {
						return conv.Title
					}
					return "Antigravity"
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
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          3,
						Padding:      core.Symmetric(1.5, 5),
						CornerRadius: 4,
						Background:   a.palette(cx).SegBg,
						FlexShrink:   core.NoShrink,
					}
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string {
							n := len(a.snapSig.Get().Conversations)
							return fmt.Sprintf("%d", n)
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    10,
								FontWeight:  core.FontWeightMedium,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink3,
								WhiteSpace:  core.WhiteSpaceNoWrap,
							}
						},
					},
					core.Icon{
						SVG: theme.IconChevronDown,
						StyleFunc: func() core.Style {
							return core.Style{
								Width:      core.Pt(8.5),
								Height:     core.Pt(8.5),
								FlexShrink: core.NoShrink,
								Color:      a.palette(cx).Ink3,
							}
						},
					},
				},
			},
		},
	}

	return base.Popover{
		TestID:    "session-picker",
		LabelFunc: func() string { return a.tr().SwitchSession },
		Open:      a.sessionPopoverSig.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			a.sessionPopoverSig.Set(open)
			if open {
				a.settingsPopoverSig.Set(false)
			}
		},
		Placement: core.PlaceBottom,
		Align:     core.AlignStart,
		Offset:    6,
		PopupStyleFunc: func() core.Style {
			st := theme.GlassPopoverStyle(a.palette(cx), 312)
			st.CornerRadius = 10
			st.Gap = 6
			return st
		},
		Trigger: trigger,
		Children: []core.Node{
			// Auto-follow toggle header.
			core.View{
				TestID: "auto-follow-row",
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					return core.Style{
						Direction:      core.Row,
						Width:          core.Pct(100),
						Padding:        core.Edges{Top: 4, Right: 8, Bottom: 8, Left: 8},
						JustifyContent: core.JustifySpaceBetween,
						AlignItems:     core.AlignCenter,
						Borders:        core.Edges{Bottom: 1},
						BorderColors:   core.EdgeColors{Bottom: pal.Divider},
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        6,
							AlignItems: core.AlignCenter,
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return a.tr().AutoFollowShort },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   11.5,
										FontWeight: core.FontWeightMedium,
										Color:      a.palette(cx).Ink2,
										WhiteSpace: core.WhiteSpaceNoWrap,
									}
								},
							},
							core.Show{
								When: func() bool { return len(a.snapSig.Get().Conversations) > 0 },
								Then: func(cx *core.Scope) core.Node {
									return core.Text{
										ContentFunc: func() string {
											return fmt.Sprintf(a.tr().ConvCountFmt, len(a.snapSig.Get().Conversations))
										},
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:    10.5,
												FontVariant: core.FontTabularNums,
												Color:       a.palette(cx).Ink3,
												WhiteSpace:  core.WhiteSpaceNoWrap,
											}
										},
									}
								},
							},
						},
					},
					ui.Switch{
						TestID:    "auto-follow-sw",
						Size:      ui.SizeSmall,
						LabelFunc: func() string { return a.tr().AutoFollowShort },
						Checked:   func() bool { return a.settingsSig.Get().AutoFollowActive },
						OnChange: func(on bool) {
							a.updateSettingsField(func(s *model.Settings) {
								s.AutoFollowActive = on
							})
							if on {
								a.pinConversation("")
							}
						},
					},
				},
			},
			// Bounded scrollable conversation list.
			core.Scroll{
				TestID: "session-scroll",
				StyleFunc: func() core.Style {
					n := len(a.snapSig.Get().Conversations)
					listH := core.Points(n)*49 + 6
					if listH < 56 {
						listH = 56
					}
					if listH > 344 {
						listH = 344
					}
					return core.Style{
						Width:  core.Pct(100),
						Height: core.Pt(listH),
					}
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						snap := a.snapSig.Get()
						if len(snap.Conversations) == 0 {
							return core.View{
								Style: core.Style{Padding: core.Symmetric(10, 8)},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().NoLocalSessions },
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 11, Color: a.palette(cx).Ink3}
										},
									},
								},
							}
						}
						rows := make([]core.Node, 0, len(snap.Conversations))
						for _, item := range snap.Conversations {
							rows = append(rows, a.buildSessionPopoverRow(cx, item))
						}
						return core.View{
							TestID: "session-list",
							Style: core.Style{
								Direction: core.Column,
								Width:     core.Pct(100),
								Padding:   core.Edges{Top: 2, Right: 2, Bottom: 4, Left: 2},
								Gap:       3,
							},
							Children: rows,
						}
					}),
				},
			},
		},
	}
}

func (a *App) buildSessionPopoverRow(cx *core.Scope, item model.ConversationSnapshot) core.Node {
	hovered := core.NewSignal(cx, false)
	convID := item.ID
	ctxRatio := item.Root.ContextRatio
	if item.PeakContext.Ratio > ctxRatio {
		ctxRatio = item.PeakContext.Ratio
	}
	ctxPct := ctxRatio * 100
	subCount := len(item.Subagents)
	costStr := theme.FormatUSD(item.TreeMetrics.SessionCostUSD)

	return core.View{
		TestID: "conv-" + convID,
		Role:   core.RoleButton,
		Label:  item.Title,
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			isSel := a.convIDSig.Get() == convID
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(8, 9),
				CornerRadius:   11,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Gap:            6,
				Cursor:         core.CursorPointer,
			}
			if isSel {
				st.Background = pal.AccentSoft
				st.BorderWidth = 1
				st.BorderColor = theme.WithAlpha(pal.Accent, 0.24)
			} else if hovered.Get() {
				st.Background = pal.SegBg
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hovered.Set(false) },
		OnPress:      func(core.PressEvent) { a.FocusConversation(convID, true) },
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
						Size: 6.5,
						Color: func() core.Color {
							pal := a.palette(cx)
							if a.convIDSig.Get() == convID || item.Running {
								return pal.Accent
							}
							return theme.WithAlpha(pal.Ink3, 0.45)
						},
						Breathing: func() bool { return item.Running },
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
								Content:  item.Title,
								MaxLines: 1,
								StyleFunc: func() core.Style {
									w := core.FontWeightMedium
									if a.convIDSig.Get() == convID {
										w = core.FontWeightSemibold
									}
									return core.Style{
										FontSize:   12,
										FontWeight: w,
										Color:      a.palette(cx).Ink1,
									}
								},
							},
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									return fmt.Sprintf("%s · Ctx %.0f%%", a.tr().SubagentSummary(subCount), ctxPct)
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    10,
										FontVariant: core.FontTabularNums,
										Color:       a.palette(cx).Ink3,
									}
								},
							},
						},
					},
				},
			},
			core.Text{
				Content: costStr,
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					w := core.FontWeightMedium
					col := pal.Ink2
					if a.convIDSig.Get() == convID {
						w = core.FontWeightSemibold
						col = pal.Ink1
					}
					return core.Style{
						FontSize:    11.5,
						FontWeight:  w,
						FontVariant: core.FontTabularNums,
						Color:       col,
						WhiteSpace:  core.WhiteSpaceNoWrap,
						FlexShrink:  core.NoShrink,
					}
				},
			},
		},
	}
}

func (a *App) buildSettingsPopover(cx *core.Scope) core.Node {
	gearHovered := core.NewSignal(cx, false)
	checkHovered := core.NewSignal(cx, false)

	gearTrigger := core.View{
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Width:          core.Pt(27),
				Height:         core.Pt(26),
				CornerRadius:   6,
				Background:     pal.ShellBg,
				BorderWidth:    1,
				BorderColor:    pal.Divider,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Cursor:         core.CursorPointer,
				FlexShrink:     core.NoShrink,
			}
			if gearHovered.Get() || a.settingsPopoverSig.Get() {
				st.Background = pal.CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { gearHovered.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { gearHovered.Set(false) },
		Children: []core.Node{
			core.Icon{
				SVG: theme.IconSettings,
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					col := pal.Ink2
					if gearHovered.Get() || a.settingsPopoverSig.Get() {
						col = pal.Ink1
					}
					return core.Style{
						Width:  core.Pt(13.5),
						Height: core.Pt(13.5),
						Color:  col,
					}
				},
			},
		},
	}

	return base.Popover{
		TestID:    "settings-btn",
		LabelFunc: func() string { return a.tr().Settings },
		Open:      a.settingsPopoverSig.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			a.settingsPopoverSig.Set(open)
			if open {
				a.sessionPopoverSig.Set(false)
			}
		},
		Placement: core.PlaceBottom,
		Align:     core.AlignEnd,
		Offset:    6,
		PopupStyleFunc: func() core.Style {
			st := theme.GlassPopoverStyle(a.palette(cx), 238)
			st.CornerRadius = 10
			st.Padding = core.All(14)
			st.Gap = 11
			return st
		},
		Trigger: gearTrigger,
		Children: []core.Node{
			// Header: Settings + Done.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return a.tr().Settings },
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   12.5,
								FontWeight: core.FontWeightSemibold,
								Color:      a.palette(cx).Ink1,
							}
						},
					},
					core.View{
						TestID:    "settings-done",
						Role:      core.RoleButton,
						LabelFunc: func() string { return a.tr().Done },
						Style:     core.Style{Padding: core.Symmetric(2, 4), CornerRadius: 6, Cursor: core.CursorPointer},
						OnPress:   func(core.PressEvent) { a.settingsPopoverSig.Set(false) },
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return a.tr().Done },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   12,
										FontWeight: core.FontWeightMedium,
										Color:      a.palette(cx).Accent,
									}
								},
							},
						},
					},
				},
			},
			// Theme mode segmented pill.
			theme.SegmentedPill{
				TestID:     "settings-theme-seg",
				ItemIDPref: "settings-theme",
				Palette:    func() theme.Palette { return a.palette(cx) },
				Count:      3,
				Height:     28,
				FontSize:   11,
				PaddingX:   6,
				Labels: func() []string {
					tr := a.tr()
					return []string{tr.ThemeSystem, tr.ThemeLight, tr.ThemeDark}
				},
				Selected: func() int {
					switch a.settingsSig.Get().ThemeMode {
					case theme.ModeLight:
						return 1
					case theme.ModeDark:
						return 2
					default:
						return 0
					}
				},
				OnSelect: func(idx int) {
					modes := []string{theme.ModeSystem, theme.ModeLight, theme.ModeDark}
					a.SetThemeMode(modes[idx])
				},
			},
			// Language selector row.
			core.View{
				TestID: "set-lang-row",
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            8,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return a.tr().LanguageLabel },
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   12,
								Color:      a.palette(cx).Ink2,
								WhiteSpace: core.WhiteSpaceNoWrap,
							}
						},
					},
					theme.SegmentedPill{
						TestID:     "settings-lang-seg",
						ItemIDPref: "settings-lang",
						Palette:    func() theme.Palette { return a.palette(cx) },
						Count:      2,
						Width:      112,
						Height:     26,
						FontSize:   11,
						PaddingX:   8,
						Labels:     func() []string { return []string{"中文", "EN"} },
						Selected: func() int {
							if i18n.Normalize(a.settingsSig.Get().Language) == i18n.LangEN {
								return 1
							}
							return 0
						},
						OnSelect: func(idx int) {
							if idx == 1 {
								a.SetLanguage(i18n.LangEN)
							} else {
								a.SetLanguage(i18n.LangZH)
							}
						},
					},
				},
			},
			a.buildSettingSwitchRow(cx, "set-launch",
				func() string { return a.tr().LaunchAtLogin },
				func() bool { return a.settingsSig.Get().LaunchAtLogin },
				func(on bool) {
					a.updateSettingsField(func(s *model.Settings) { s.LaunchAtLogin = on })
				},
			),
			a.buildSettingSwitchRow(cx, "set-tray",
				func() string { return a.tr().KeepInTray },
				func() bool { return a.settingsSig.Get().KeepInTrayOnClose },
				func(on bool) {
					a.updateSettingsField(func(s *model.Settings) { s.KeepInTrayOnClose = on })
				},
			),
			a.buildSettingSwitchRow(cx, "set-ontop",
				func() string { return a.tr().AlwaysOnTop },
				func() bool { return a.settingsSig.Get().AlwaysOnTop },
				func(on bool) {
					a.updateSettingsField(func(s *model.Settings) { s.AlwaysOnTop = on })
				},
			),
			a.buildSettingSwitchRow(cx, "set-warn",
				func() string { return a.tr().ContextWarn80 },
				func() bool { return a.settingsSig.Get().ContextWarnThreshold > 0 },
				func(on bool) {
					a.updateSettingsField(func(s *model.Settings) {
						if on {
							s.ContextWarnThreshold = 0.80
						} else {
							s.ContextWarnThreshold = 0
						}
					})
				},
			),
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{
						Width:      core.Pct(100),
						Height:     core.Pt(1),
						Background: a.palette(cx).Divider,
					}
				},
			},
			// Version + Check for Updates row.
			core.View{
				TestID: "desk-update-row",
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					JustifyContent: core.JustifySpaceBetween,
					AlignItems:     core.AlignCenter,
					Gap:            8,
				},
				Children: []core.Node{
					core.Text{
						MaxLines: 1,
						ContentFunc: func() string {
							verText := appupdater.VersionLabel()
							if avail := appupdater.AvailableVersion(cx); avail != "" {
								verText = fmt.Sprintf("%s → v%s", verText, avail)
							}
							return verText
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    11,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink3,
							}
						},
					},
					core.View{
						TestID:    "desk-check-updates",
						Role:      core.RoleButton,
						LabelFunc: func() string { return a.tr().CheckUpdates },
						StyleFunc: func() core.Style {
							pal := a.palette(cx)
							bg := pal.SegBg
							if checkHovered.Get() {
								bg = pal.CardHover
							}
							return core.Style{
								Padding:      core.Symmetric(4, 10),
								CornerRadius: 8,
								Background:   bg,
								Cursor:       core.CursorPointer,
							}
						},
						OnMouseEnter: func(core.MouseEvent) { checkHovered.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { checkHovered.Set(false) },
						OnPress: func(core.PressEvent) {
							a.settingsPopoverSig.Set(false)
							appupdater.CheckNow(cx)
						},
						Children: []core.Node{
							core.Text{
								MaxLines:    1,
								ContentFunc: func() string { return a.tr().CheckUpdates },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   11,
										FontWeight: core.FontWeightMedium,
										Color:      a.palette(cx).Accent,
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

func (a *App) buildSettingSwitchRow(cx *core.Scope, id string, label func() string, checked func() bool, onChange func(bool)) core.Node {
	return core.View{
		TestID: id,
		Style: core.Style{
			Direction:      core.Row,
			Width:          core.Pct(100),
			JustifyContent: core.JustifySpaceBetween,
			AlignItems:     core.AlignCenter,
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
			ui.Switch{
				TestID:    id + "-sw",
				Size:      ui.SizeSmall,
				LabelFunc: label,
				Checked:   checked,
				OnChange:  onChange,
			},
		},
	}
}
