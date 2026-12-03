package tray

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

func (ctl *Controller) buildConvSwitcherPopover(cx *core.Scope) core.Node {
	convHov := core.NewSignal(cx, false)

	convTrigger := core.View{
		StyleFunc: func() core.Style {
			pal := ctl.palette(cx)
			bg := pal.SegBg
			if convHov.Get() || ctl.sessionMenuSig.Get() {
				bg = pal.CardHover
			}
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          5,
				Padding:      core.Symmetric(4, 8),
				CornerRadius: 12,
				Background:   bg,
				Cursor:       core.CursorPointer,
			}
		},
		OnMouseEnter: func(core.MouseEvent) { convHov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { convHov.Set(false) },
		Children: []core.Node{
			theme.StatusDot{
				Size: 7,
				Color: func() core.Color {
					_ = ctl.stateRevSig.Get()
					pal := ctl.palette(cx)
					conv, hasConv := ctl.state.ActiveConversation()
					if (hasConv && conv.Running) || ctl.state.Snapshot.RunningCount > 0 {
						return pal.Accent
					}
					return pal.Ink3
				},
				Breathing: func() bool {
					_ = ctl.stateRevSig.Get()
					conv, hasConv := ctl.state.ActiveConversation()
					return (hasConv && conv.Running) || ctl.state.Snapshot.RunningCount > 0
				},
				Phase: ctl.breathPhaseSig.Get,
			},
			core.Text{
				MaxLines: 1,
				ContentFunc: func() string {
					_ = ctl.stateRevSig.Get()
					tr := ctl.tr()
					conv, hasConv := ctl.state.ActiveConversation()
					convTitle := tr.NoActiveSession
					if hasConv && conv.Title != "" {
						convTitle = conv.Title
					}
					if ctl.state.Snapshot.RunningCount > 1 {
						return fmt.Sprintf("%d · %s", ctl.state.Snapshot.RunningCount, TruncateRunes(convTitle, 13))
					}
					return TruncateRunes(convTitle, 16)
				},
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize:    11,
						FontWeight:  core.FontWeightMedium,
						FontVariant: core.FontTabularNums,
						Color:       ctl.palette(cx).Ink2,
					}
				},
			},
			core.Icon{
				SVG: iconDown,
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(10), Height: core.Pt(10), Color: ctl.palette(cx).Ink3, FlexShrink: core.NoShrink}
				},
			},
		},
	}

	return base.Popover{
		TestID:    "conv-switcher",
		LabelFunc: func() string { return ctl.tr().SwitchSession },
		Open:      ctl.sessionMenuSig.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			ctl.state.SessionMenuOpen = open
			ctl.sessionMenuSig.Set(open)
			if open {
				ctl.state.SettingsOpen = false
				ctl.settingsSig.Set(false)
			}
		},
		Placement: core.PlaceBottom,
		Align:     core.AlignEnd,
		Offset:    6,
		PopupStyleFunc: func() core.Style {
			pal := ctl.palette(cx)
			edge := theme.RGBA8(15, 23, 42, 0.10)
			if pal.Dark {
				edge = theme.RGBA8(255, 255, 255, 0.14)
			}
			return core.Style{
				Direction:    core.Column,
				Width:        core.Pt(274),
				CornerRadius: 16,
				Padding:      core.All(8),
				Gap:          6,
				Background:   pal.PopoverBg,
				BorderWidth:  1,
				BorderColor:  edge,
				Shadows: []core.BoxShadow{
					{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
					{Offset: core.Point{Y: 14}, Blur: 34, Color: pal.Shadow},
				},
			}
		},
		Trigger: convTrigger,
		Children: []core.Node{
			// Auto-follow toggle header.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Edges{Top: 2, Right: 6, Bottom: 6, Left: 6},
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return ctl.tr().AutoFollowShort },
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink2}
						},
					},
					ui.Switch{
						TestID:    "pop-autofollow",
						Size:      ui.SizeSmall,
						LabelFunc: func() string { return ctl.tr().AutoFollowShort },
						Checked: func() bool {
							_ = ctl.stateRevSig.Get()
							return ctl.state.Settings.AutoFollowActive
						},
						OnChange: func(on bool) {
							ctl.updateSettings(func(s *model.Settings) { s.AutoFollowActive = on })
						},
					},
				},
			},
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pct(100), Height: core.Pt(1), Background: ctl.palette(cx).Divider}
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = ctl.stateRevSig.Get()
				convs := ctl.state.Snapshot.Conversations
				if len(convs) == 0 {
					return core.View{
						Style: core.Style{Padding: core.Symmetric(8, 6)},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return ctl.tr().NoLocalSessions },
								StyleFunc:   func() core.Style { return core.Style{FontSize: 11, Color: ctl.palette(cx).Ink3} },
							},
						},
					}
				}
				listH := core.Points(len(convs))*46 + 6
				if listH < 52 {
					listH = 52
				}
				if listH > 236 {
					listH = 236
				}
				rows := make([]core.Node, 0, len(convs))
				for _, item := range convs {
					rows = append(rows, ctl.buildConvPopoverItem(cx, item))
				}
				return core.Scroll{
					TestID: "tray-conv-scroll",
					Style:  core.Style{Width: core.Pct(100), Height: core.Pt(listH)},
					Children: []core.Node{
						core.View{
							Style: core.Style{
								Direction: core.Column,
								Width:     core.Pct(100),
								Padding:   core.Edges{Top: 2, Right: 2, Bottom: 4, Left: 2},
								Gap:       3,
							},
							Children: rows,
						},
					},
				}
			}),
		},
	}
}

func (ctl *Controller) buildConvPopoverItem(cx *core.Scope, item model.ConversationSnapshot) core.Node {
	hov := core.NewSignal(cx, false)
	convID := item.ID
	ctxRatio := item.Root.ContextRatio
	if item.PeakContext.Ratio > ctxRatio {
		ctxRatio = item.PeakContext.Ratio
	}
	subCount := len(item.Subagents)
	costStr := FormatUSD(item.TreeMetrics.SessionCostUSD)

	return core.View{
		TestID: "conv-item-" + convID,
		Role:   core.RoleButton,
		Label:  item.Title,
		StyleFunc: func() core.Style {
			_ = ctl.stateRevSig.Get()
			pal := ctl.palette(cx)
			selected := ctl.state.SelectedConvID == convID
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(7, 9),
				CornerRadius:   10,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            8,
				Cursor:         core.CursorPointer,
			}
			if selected {
				st.Background = pal.AccentSoft
				st.BorderWidth = 1
				st.BorderColor = theme.WithAlpha(pal.Accent, 0.24)
			} else if hov.Get() {
				st.Background = pal.SegBg
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress: func(core.PressEvent) {
			ctl.state.SelectConversation(convID, true)
			ctl.sessionMenuSig.Set(false)
			ctl.pinConversation(convID)
			ctl.updateSettings(func(s *model.Settings) { s.AutoFollowActive = false })
			ctl.syncHeroTargets(false)
			ctl.kickAnimLoop()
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
					core.View{
						StyleFunc: func() core.Style {
							_ = ctl.stateRevSig.Get()
							pal := ctl.palette(cx)
							col := theme.WithAlpha(pal.Ink3, 0.45)
							if ctl.state.SelectedConvID == convID || item.Running {
								col = pal.Accent
							}
							return core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3, Background: col, FlexShrink: core.NoShrink}
						},
					},
					core.View{
						Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 1},
						Children: []core.Node{
							core.Text{
								Content:  item.Title,
								MaxLines: 1,
								StyleFunc: func() core.Style {
									_ = ctl.stateRevSig.Get()
									w := core.FontWeightMedium
									if ctl.state.SelectedConvID == convID {
										w = core.FontWeightSemibold
									}
									return core.Style{FontSize: 12, FontWeight: w, Color: ctl.palette(cx).Ink1}
								},
							},
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									return fmt.Sprintf("%s · Ctx %.0f%%", ctl.tr().SubagentSummary(subCount), ctxRatio*100)
								},
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 10, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink3}
								},
							},
						},
					},
				},
			},
			core.Text{
				Content: costStr,
				StyleFunc: func() core.Style {
					_ = ctl.stateRevSig.Get()
					pal := ctl.palette(cx)
					w := core.FontWeightMedium
					col := pal.Ink2
					if ctl.state.SelectedConvID == convID {
						w = core.FontWeightSemibold
						col = pal.Ink1
					}
					return core.Style{
						FontSize:    11,
						FontWeight:  w,
						FontVariant: core.FontTabularNums,
						Color:       col,
						FlexShrink:  core.NoShrink,
						WhiteSpace:  core.WhiteSpaceNoWrap,
					}
				},
			},
		},
	}
}

func (ctl *Controller) buildSettingsPopover(cx *core.Scope) core.Node {
	gearHov := core.NewSignal(cx, false)
	checkHov := core.NewSignal(cx, false)

	gearTrigger := core.View{
		StyleFunc: func() core.Style {
			pal := ctl.palette(cx)
			st := core.Style{
				Width:          core.Pt(28),
				Height:         core.Pt(28),
				CornerRadius:   10,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Cursor:         core.CursorPointer,
			}
			if gearHov.Get() || ctl.settingsSig.Get() {
				st.Background = pal.SegBg
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { gearHov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { gearHov.Set(false) },
		Children: []core.Node{
			core.Icon{
				SVG: iconGear,
				StyleFunc: func() core.Style {
					pal := ctl.palette(cx)
					col := pal.Ink2
					if gearHov.Get() || ctl.settingsSig.Get() {
						col = pal.Ink1
					}
					return core.Style{Width: core.Pt(15), Height: core.Pt(15), Color: col}
				},
			},
		},
	}

	return base.Popover{
		TestID:    "settings-gear-btn",
		LabelFunc: func() string { return ctl.tr().Settings },
		Open:      ctl.settingsSig.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			ctl.state.SettingsOpen = open
			ctl.settingsSig.Set(open)
			if open {
				ctl.state.SessionMenuOpen = false
				ctl.sessionMenuSig.Set(false)
			}
		},
		Placement: core.PlaceTop,
		Align:     core.AlignEnd,
		Offset:    8,
		PopupStyleFunc: func() core.Style {
			pal := ctl.palette(cx)
			edge := theme.RGBA8(15, 23, 42, 0.10)
			if pal.Dark {
				edge = theme.RGBA8(255, 255, 255, 0.14)
			}
			return core.Style{
				Direction:    core.Column,
				Width:        core.Pt(252),
				CornerRadius: 18,
				Padding:      core.All(14),
				Gap:          9,
				Background:   pal.PopoverBg,
				BorderWidth:  1,
				BorderColor:  edge,
				Shadows: []core.BoxShadow{
					{Offset: core.Point{Y: 1}, Color: pal.RimTop, Inset: true},
					{Offset: core.Point{Y: 14}, Blur: 34, Color: pal.Shadow},
				},
			}
		},
		Trigger: gearTrigger,
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return ctl.tr().Settings },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, Color: ctl.palette(cx).Ink1} },
					},
					core.View{
						TestID:    "settings-done",
						Role:      core.RoleButton,
						LabelFunc: func() string { return ctl.tr().Done },
						Style:     core.Style{Padding: core.Symmetric(2, 4), CornerRadius: 6, Cursor: core.CursorPointer},
						OnPress: func(core.PressEvent) {
							ctl.state.SettingsOpen = false
							ctl.settingsSig.Set(false)
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return ctl.tr().Done },
								StyleFunc:   func() core.Style { return core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Accent} },
							},
						},
					},
				},
			},
			ctl.buildSettingSwitch(cx, "set-launch",
				func() string { return ctl.tr().LaunchAtLogin },
				func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.LaunchAtLogin },
				func(v bool) { ctl.updateSettings(func(s *model.Settings) { s.LaunchAtLogin = v }) },
			),
			ctl.buildSettingSwitch(cx, "set-keep-tray",
				func() string { return ctl.tr().KeepInTrayShort },
				func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.KeepInTrayOnClose },
				func(v bool) { ctl.updateSettings(func(s *model.Settings) { s.KeepInTrayOnClose = v }) },
			),
			ctl.buildSettingSwitch(cx, "set-top",
				func() string { return ctl.tr().AlwaysOnTop },
				func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.AlwaysOnTop },
				func(v bool) { ctl.updateSettings(func(s *model.Settings) { s.AlwaysOnTop = v }) },
			),
			ctl.buildSettingSwitch(cx, "set-warn",
				func() string { return ctl.tr().ContextWarn80 },
				func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.ContextWarnThreshold > 0 },
				func(v bool) {
					ctl.updateSettings(func(s *model.Settings) {
						if v {
							s.ContextWarnThreshold = 0.80
						} else {
							s.ContextWarnThreshold = 0
						}
					})
				},
			),
			ctl.buildSettingSwitch(cx, "set-follow",
				func() string { return ctl.tr().AutoFollowShort },
				func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.AutoFollowActive },
				func(v bool) { ctl.updateSettings(func(s *model.Settings) { s.AutoFollowActive = v }) },
			),
			core.View{
				StyleFunc: func() core.Style { return core.Style{Width: core.Pct(100), Height: core.Pt(1), Background: ctl.palette(cx).Divider} },
			},
			// Compact Theme selector.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Gap:            8,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return ctl.tr().Appearance },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink2} },
					},
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Direction:    core.Row,
								Background:   ctl.palette(cx).SegBg,
								CornerRadius: 10,
								Padding:      core.All(2),
								Gap:          2,
							}
						},
						Children: []core.Node{
							ctl.buildChoiceBtn(cx, "theme-system", func() string { return ctl.tr().ThemeFollow },
								func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.ThemeMode == "system" },
								func() { ctl.updateSettings(func(s *model.Settings) { s.ThemeMode = "system" }) }, 8),
							ctl.buildChoiceBtn(cx, "theme-light", func() string { return ctl.tr().ThemeLight },
								func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.ThemeMode == "light" },
								func() { ctl.updateSettings(func(s *model.Settings) { s.ThemeMode = "light" }) }, 8),
							ctl.buildChoiceBtn(cx, "theme-dark", func() string { return ctl.tr().ThemeDark },
								func() bool { _ = ctl.stateRevSig.Get(); return ctl.state.Settings.ThemeMode == "dark" },
								func() { ctl.updateSettings(func(s *model.Settings) { s.ThemeMode = "dark" }) }, 8),
						},
					},
				},
			},
			// Compact Language selector.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Gap:            8,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return ctl.tr().LanguageLabel },
						StyleFunc:   func() core.Style { return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink2} },
					},
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Direction:    core.Row,
								Background:   ctl.palette(cx).SegBg,
								CornerRadius: 10,
								Padding:      core.All(2),
								Gap:          2,
							}
						},
						Children: []core.Node{
							ctl.buildChoiceBtn(cx, "lang-zh", func() string { return "中文" },
								func() bool { _ = ctl.stateRevSig.Get(); return i18n.Normalize(ctl.state.Settings.Language) == i18n.LangZH },
								func() { ctl.updateSettings(func(s *model.Settings) { s.Language = i18n.LangZH }) }, 10),
							ctl.buildChoiceBtn(cx, "lang-en", func() string { return "EN" },
								func() bool { _ = ctl.stateRevSig.Get(); return i18n.Normalize(ctl.state.Settings.Language) == i18n.LangEN },
								func() { ctl.updateSettings(func(s *model.Settings) { s.Language = i18n.LangEN }) }, 10),
						},
					},
				},
			},
			core.View{
				StyleFunc: func() core.Style { return core.Style{Width: core.Pct(100), Height: core.Pt(1), Background: ctl.palette(cx).Divider} },
			},
			// Version & Check for Updates row.
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pct(100),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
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
						StyleFunc: func() core.Style { return core.Style{FontSize: 11, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink3} },
					},
					core.View{
						TestID:    "tray-check-updates",
						Role:      core.RoleButton,
						LabelFunc: func() string { return ctl.tr().CheckUpdates },
						StyleFunc: func() core.Style {
							pal := ctl.palette(cx)
							bg := pal.SegBg
							if checkHov.Get() {
								bg = pal.CardHover
							}
							return core.Style{Padding: core.Symmetric(3, 9), CornerRadius: 8, Background: bg, Cursor: core.CursorPointer}
						},
						OnMouseEnter: func(core.MouseEvent) { checkHov.Set(true) },
						OnMouseLeave: func(core.MouseEvent) { checkHov.Set(false) },
						OnPress: func(core.PressEvent) {
							ctl.state.SettingsOpen = false
							ctl.settingsSig.Set(false)
							ctl.HideFlyout()
							appupdater.CheckNow(cx)
						},
						Children: []core.Node{
							core.Text{
								MaxLines:    1,
								ContentFunc: func() string { return ctl.tr().CheckUpdates },
								StyleFunc:   func() core.Style { return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Accent} },
							},
						},
					},
				},
			},
		},
	}
}

func (ctl *Controller) buildChoiceBtn(cx *core.Scope, id string, label func() string, active func() bool, onSelect func(), padX core.Points) core.Node {
	hov := core.NewSignal(cx, false)
	return core.View{
		TestID:    id,
		Role:      core.RoleButton,
		LabelFunc: label,
		StyleFunc: func() core.Style {
			st := core.Style{Padding: core.Symmetric(3, padX), CornerRadius: 8, Cursor: core.CursorPointer}
			if active() {
				st.Background = ctl.palette(cx).SegPill
			} else if hov.Get() {
				st.Background = ctl.palette(cx).CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress: func(core.PressEvent) {
			if !active() {
				onSelect()
			}
		},
		Children: []core.Node{
			core.Text{
				MaxLines:    1,
				ContentFunc: label,
				StyleFunc: func() core.Style {
					pal := ctl.palette(cx)
					col := pal.Ink2
					if active() || hov.Get() {
						col = pal.Ink1
					}
					return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: col}
				},
			},
		},
	}
}

func (ctl *Controller) buildSettingSwitch(cx *core.Scope, key string, label func() string, current func() bool, onChange func(bool)) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			Width:          core.Pct(100),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            10,
		},
		Children: []core.Node{
			core.Text{
				MaxLines:    1,
				ContentFunc: label,
				StyleFunc:   func() core.Style { return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink2} },
			},
			ui.Switch{
				TestID:    key,
				Size:      ui.SizeSmall,
				LabelFunc: label,
				Checked:   current,
				OnChange:  onChange,
			},
		},
	}
}
