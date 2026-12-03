package desktop

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

// checkWatermarkAlerts inspects incoming snapshots for agents crossing the configured
// ContextWarnThreshold, surfacing a dismissible glass alert banner and firing a native OS
// notification once per agent crossing.
func (a *App) checkWatermarkAlerts(snap model.AppSnapshot) {
	if a.settingsSig == nil || a.alertAgentIDSig == nil {
		return
	}
	wt := a.settingsSig.Get().ContextWarnThreshold
	if wt <= 0 {
		a.DismissWatermarkAlert()
		return
	}
	convID := a.convIDSig.Get()
	conv, ok := snap.FindConversation(convID)
	if !ok {
		return
	}
	if a.notifiedWarns == nil {
		a.notifiedWarns = make(map[string]bool)
	}

	// Find the highest-ratio agent over threshold in the active conversation.
	var worst model.AgentNode
	var hasWorst bool
	for _, ag := range conv.AllAgents() {
		if ag.ContextRatio >= wt {
			if !hasWorst || ag.ContextRatio > worst.ContextRatio {
				worst = ag
				hasWorst = true
			}
		}
	}
	if !hasWorst {
		return
	}
	key := conv.ID + ":" + worst.ID
	if a.notifiedWarns[key] {
		// Update live ratio if this alert is currently displayed.
		if a.alertConvIDSig.Get() == conv.ID && a.alertAgentIDSig.Get() == worst.ID {
			a.alertRatioSig.Set(worst.ContextRatio)
		}
		return
	}
	a.notifiedWarns[key] = true

	tr := a.tr()
	agName := tr.AgentName(worst.ID, worst.Name)
	a.alertConvIDSig.Set(conv.ID)
	a.alertAgentIDSig.Set(worst.ID)
	a.alertAgentNameSig.Set(agName)
	a.alertRatioSig.Set(worst.ContextRatio)

	// Fire a native OS notification in live production mode (skip in dev/mock harness).
	if a.scopeCx != nil && !a.opts.ShowDevToolbar {
		_ = a.scopeCx.ShowNotification(core.Notification{
			ID:    "warn:" + conv.ID + ":" + worst.ID,
			Title: tr.AlertWarnTitle,
			Body:  fmt.Sprintf(tr.AlertWarnBodyFmt, agName, worst.ContextRatio*100),
		}, nil)
	}
}

// DismissWatermarkAlert hides the active high-watermark alert banner.
func (a *App) DismissWatermarkAlert() {
	if a.alertAgentIDSig != nil {
		a.alertAgentIDSig.Set("")
	}
}

func (a *App) handleNotificationPress(cx *core.Scope, id string) {
	if !strings.HasPrefix(id, "warn:") {
		return
	}
	rest := strings.TrimPrefix(id, "warn:")
	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return
	}
	if a.hudModeSig.Get() {
		a.SetHUDMode(cx, false)
	}
	nsgodesktop.OrderFront(cx)
	a.FocusConversationAgent(parts[0], parts[1])
	a.OpenInspectorForAgent(parts[1])
	a.DismissWatermarkAlert()
}

func (a *App) buildWatermarkAlertBanner(cx *core.Scope) core.Node {
	locHov := core.NewSignal(cx, false)
	disHov := core.NewSignal(cx, false)

	return core.Show{
		When: func() bool {
			return a.alertAgentIDSig.Get() != "" && a.settingsSig.Get().ContextWarnThreshold > 0
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "warn-alert-banner",
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					return core.Style{
						Direction:      core.Row,
						Width:          core.Pct(100),
						Padding:        core.Symmetric(4, 10),
						CornerRadius:   11,
						Background:     theme.WithAlpha(pal.Danger, 0.12),
						BorderWidth:    1,
						BorderColor:    theme.WithAlpha(pal.Danger, 0.34),
						JustifyContent: core.JustifySpaceBetween,
						AlignItems:     core.AlignCenter,
						Gap:            8,
						FlexShrink:     core.NoShrink,
					}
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
								SVG: theme.IconAlert,
								StyleFunc: func() core.Style {
									return core.Style{
										Width:      core.Pt(13),
										Height:     core.Pt(13),
										Color:      a.palette(cx).Danger,
										FlexShrink: core.NoShrink,
									}
								},
							},
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									return fmt.Sprintf(a.tr().AlertWarnBodyFmt, a.alertAgentNameSig.Get(), a.alertRatioSig.Get()*100)
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    11.5,
										FontWeight:  core.FontWeightMedium,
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
							Gap:        6,
							AlignItems: core.AlignCenter,
							FlexShrink: core.NoShrink,
						},
						Children: []core.Node{
							core.View{
								TestID:    "alert-locate-btn",
								Role:      core.RoleButton,
								LabelFunc: func() string { return a.tr().AlertLocateBtn },
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									bg := pal.Danger
									if locHov.Get() {
										bg = theme.WithAlpha(pal.Danger, 0.85)
									}
									return core.Style{
										Padding:      core.Symmetric(3, 9),
										CornerRadius: 999,
										Background:   bg,
										Cursor:       core.CursorPointer,
									}
								},
								OnMouseEnter: func(core.MouseEvent) { locHov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { locHov.Set(false) },
								OnPress: func(core.PressEvent) {
									cid := a.alertConvIDSig.Get()
									aid := a.alertAgentIDSig.Get()
									if cid != "" && aid != "" {
										a.FocusConversationAgent(cid, aid)
										a.OpenInspectorForAgent(aid)
									}
									a.DismissWatermarkAlert()
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().AlertLocateBtn + " →" },
										Style: core.Style{
											FontSize:   10.5,
											FontWeight: core.FontWeightSemibold,
											Color:      core.RGB(0xFFFFFF),
											WhiteSpace: core.WhiteSpaceNoWrap,
										},
									},
								},
							},
							core.View{
								TestID:    "alert-dismiss-btn",
								Role:      core.RoleButton,
								LabelFunc: func() string { return a.tr().AlertDismissBtn },
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									st := core.Style{
										Padding:      core.Symmetric(3, 8),
										CornerRadius: 999,
										Cursor:       core.CursorPointer,
									}
									if disHov.Get() {
										st.Background = pal.CardHover
									}
									return st
								},
								OnMouseEnter: func(core.MouseEvent) { disHov.Set(true) },
								OnMouseLeave: func(core.MouseEvent) { disHov.Set(false) },
								OnPress:      func(core.PressEvent) { a.DismissWatermarkAlert() },
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().AlertDismissBtn },
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   10.5,
												FontWeight: core.FontWeightMedium,
												Color:      a.palette(cx).Ink2,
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
		},
	}
}
