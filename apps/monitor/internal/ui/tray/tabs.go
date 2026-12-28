package tray

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

func prioritizedTrayContextAgents(conv model.ConversationSnapshot) []model.AgentNode {
	all := conv.AllAgents()
	if len(all) <= 2 {
		return all
	}
	out := make([]model.AgentNode, 0, 2)
	out = append(out, conv.Root)
	if conv.PeakContext.AgentID != "" && conv.PeakContext.AgentID != conv.Root.ID {
		if peak, ok := conv.FindAgent(conv.PeakContext.AgentID); ok {
			out = append(out, peak)
			return out
		}
	}
	if conv.ActiveAgentID != "" && conv.ActiveAgentID != conv.Root.ID {
		if active, ok := conv.FindAgent(conv.ActiveAgentID); ok {
			out = append(out, active)
			return out
		}
	}
	return all[:2]
}

func (ctl *Controller) buildMiddleSection(cx *core.Scope) core.Node {
	return core.View{
		TestID: "tray-mid",
		Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 8},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = ctl.stateRevSig.Get()
				tr := ctl.tr()
				conv, hasConv := ctl.state.ActiveConversation()

				switch ctl.tabSig.Get() {
				case TabPerf:
					lastHit := 0.0
					if hasConv && conv.TreeMetrics.LatestRequest != nil {
						lastHit = conv.TreeMetrics.LatestRequest.CacheHitRate
					}
					totalHit := conv.TreeMetrics.WeightedCacheHitRate
					return core.Group{
						core.Text{
							Content: tr.TrayCacheSection,
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink3}
							},
						},
						ctl.buildLabeledBar(cx, "perf-last-hit", tr.TrayLatestSingle, FormatPct(lastHit), lastHit,
							func() core.Color { return ctl.palette(cx).Accent },
							func() core.Color { return ctl.palette(cx).Ink1 },
							func() core.Color { return ctl.palette(cx).Ink1 },
						),
						ctl.buildLabeledBar(cx, "perf-total-hit", tr.TraySessionTotal, FormatPct(totalHit), totalHit,
							func() core.Color { return ctl.palette(cx).Ink2 },
							func() core.Color { return ctl.palette(cx).Ink2 },
							func() core.Color { return ctl.palette(cx).Ink2 },
						),
					}

				case TabAgents:
					return core.Group{
						core.Text{
							Content: tr.TrayCostSplit,
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink3}
							},
						},
						core.Canvas{
							TestID: "agent-split-track",
							Style: core.Style{
								Width:        core.Pct(100),
								Height:       core.Pt(8),
								CornerRadius: 4,
								Overflow:     core.Hidden,
							},
							Draw: func(d *core.Drawing, size core.Size) {
								_ = ctl.animTickSig.Get()
								w, h := float32(size.Width), float32(size.Height)
								if w <= 0 || h <= 0 {
									return
								}
								pal := ctl.palette(cx)
								rootRatio := float32(ctl.springs.Value("split", 1.0))
								clamped := clampFloat32(rootRatio, 0, 1)
								leftW := w * clamped
								rightW := w - leftW

								d.Save()
								d.BeginPath().RoundRect(0, 0, w, h, h/2).Clip()
								d.SetFillColor(pal.Track)
								d.BeginPath().Rect(0, 0, w, h).Fill()
								if leftW > 0.5 {
									d.SetFillColor(pal.Accent)
									d.BeginPath().Rect(0, 0, leftW, h).Fill()
								}
								if rightW > 0.5 {
									d.SetFillColor(pal.Amber)
									d.BeginPath().Rect(leftW, 0, rightW, h).Fill()
								}
								d.Restore()
							},
						},
					}

				default:
					nodes := []core.Node{
						core.Text{
							Content: tr.ContextWindow,
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink3}
							},
						},
					}
					if !hasConv {
						nodes = append(nodes, core.Text{
							Content: tr.WaitingSession,
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink3}
							},
						})
						return core.Group(nodes)
					}
					agents := prioritizedTrayContextAgents(conv)
					for _, ag := range agents {
						warnLvl := ContextWarn(ag.ContextRatio, ctl.state.Settings.ContextWarnThreshold)
						rightText := fmt.Sprintf("%s / %s", FormatTokensK(ag.ContextUsed), FormatTokensK(ag.ContextLimit))
						agID := ag.ID
						convID := conv.ID
						ctxHov := core.NewSignal(cx, false)
						nodes = append(nodes, core.View{
							TestID: "ctx-" + agID,
							Role:   core.RoleButton,
							Label:  tr.AgentName(ag.ID, ag.Name),
							StyleFunc: func() core.Style {
								st := core.Style{
									Direction:    core.Column,
									Width:        core.Pct(100),
									Padding:      core.Symmetric(4, 6),
									Margin:       core.Symmetric(0, -6),
									CornerRadius: 10,
									Gap:          5,
									Cursor:       core.CursorPointer,
								}
								if ctxHov.Get() {
									st.Background = ctl.palette(cx).CardHover
								}
								return st
							},
							OnMouseEnter: func(core.MouseEvent) { ctxHov.Set(true) },
							OnMouseLeave: func(core.MouseEvent) { ctxHov.Set(false) },
							OnPress: func(core.PressEvent) {
								ctl.focusAgent(convID, agID)
							},
							Children: []core.Node{
								core.View{
									Style: core.Style{
										Direction:      core.Row,
										Width:          core.Pct(100),
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifySpaceBetween,
										Gap:            8,
									},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
											Children: []core.Node{
												core.Text{
													Content:  TruncateRunes(tr.AgentName(ag.ID, ag.Name), 20),
													MaxLines: 1,
													StyleFunc: func() core.Style {
														pal := ctl.palette(cx)
														col := pal.Ink1
														if ctxHov.Get() {
															col = pal.Accent
														}
														return core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: col}
													},
												},
												core.Show{
													When: ctxHov.Get,
													Then: func(cx *core.Scope) core.Node {
														return core.Icon{
															SVG: theme.IconChevronRight,
															StyleFunc: func() core.Style {
																return core.Style{Width: core.Pt(10), Height: core.Pt(10), Color: ctl.palette(cx).Accent, FlexShrink: core.NoShrink}
															},
														}
													},
												},
											},
										},
										core.Text{
											Content:  rightText,
											MaxLines: 1,
											StyleFunc: func() core.Style {
												pal := ctl.palette(cx)
												col := pal.Ink2
												if warnLvl == ContextWarning {
													col = pal.Danger
												}
												return core.Style{FontSize: 12, FontVariant: core.FontTabularNums, Color: col}
											},
										},
									},
								},
								theme.SegmentedContextBar{
									TestID:     "ctx-" + agID + "-seg",
									Palette:    func() theme.Palette { return ctl.themePalette(cx) },
									TotalRatio: func() float32 { return float32(ag.ContextRatio) },
									Segments:   func() []model.ContextSegment { return ag.ContextSegments },
									Height:     func() core.Points { return 6.5 },
									Opacity:    1.0,
									WarnBorder: func() bool { return warnLvl == ContextWarning },
								},
							},
						})
					}
					if len(conv.Root.ContextSegments) > 0 {
						segs := conv.Root.ContextSegments
						if len(segs) > 4 {
							segs = segs[:4]
						}
						legItems := make([]core.Node, 0, len(segs))
						for _, seg := range segs {
							sg := seg
							legItems = append(legItems, core.View{
								Style: core.Style{Direction: core.Row, Gap: 3, AlignItems: core.AlignCenter},
								Children: []core.Node{
									core.View{
										StyleFunc: func() core.Style {
											return core.Style{
												Width:        core.Pt(5.5),
												Height:       core.Pt(5.5),
												CornerRadius: 2.75,
												Background:   theme.SegmentColor(ctl.themePalette(cx), sg.Key),
												FlexShrink:   core.NoShrink,
											}
										},
									},
									core.Text{
										MaxLines: 1,
										Content:  fmt.Sprintf("%s %s", tr.SegmentLabel(sg.Key), FormatTokensK(sg.Tokens)),
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 9.5, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink3}
										},
									},
								},
							})
						}
						nodes = append(nodes, core.View{
							TestID:   "tray-ctx-legend",
							Style:    core.Style{Direction: core.Row, Width: core.Pct(100), Gap: 8, AlignItems: core.AlignCenter},
							Children: legItems,
						})
					}
					return core.Group(nodes)
				}
			}),
		},
	}
}

func (ctl *Controller) buildLabeledBar(
	cx *core.Scope, key, left, right string, ratio float64,
	barColor, leftCol, rightCol func() core.Color,
) core.Node {
	clamped := float32(math.Max(0, math.Min(1, ratio)))
	return core.View{
		TestID: key,
		Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 5},
		Children: []core.Node{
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
						Content:   TruncateRunes(left, 20),
						MaxLines:  1,
						StyleFunc: func() core.Style { return core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: leftCol()} },
					},
					core.Text{
						Content:   right,
						MaxLines:  1,
						StyleFunc: func() core.Style { return core.Style{FontSize: 12, FontVariant: core.FontTabularNums, Color: rightCol()} },
					},
				},
			},
			theme.LiquidProgressBar{
				Palette: func() theme.Palette { return ctl.themePalette(cx) },
				Ratio:   func() float32 { return clamped },
				Color:   barColor,
				Height:  6,
				Opacity: 1.0,
			},
		},
	}
}

func (ctl *Controller) buildBottomSection(cx *core.Scope) core.Node {
	return core.View{
		TestID: "tray-bot",
		Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 5},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = ctl.stateRevSig.Get()
				tr := ctl.tr()
				conv, hasConv := ctl.state.ActiveConversation()

				switch ctl.tabSig.Get() {
				case TabPerf:
					nodes := []core.Node{
						core.Text{
							Content:   tr.TrayRecentReqs,
							StyleFunc: func() core.Style { return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink3} },
						},
					}
					if !hasConv || len(conv.Requests) == 0 {
						nodes = append(nodes, core.Text{
							Content:   tr.NoRequests,
							StyleFunc: func() core.Style { return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink3, Padding: core.Symmetric(4, 2)} },
						})
						return core.Group(nodes)
					}
					n := len(conv.Requests)
					count := min(3, n)
					for i := 0; i < count; i++ {
						r := conv.Requests[n-1-i]
						nodes = append(nodes, ctl.buildTrayRecentReqRow(cx, conv, r))
					}
					return core.Group(nodes)

				case TabAgents:
					nodes := []core.Node{
						core.Text{
							Content:   tr.TrayAgentDetails,
							StyleFunc: func() core.Style { return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink3} },
						},
					}
					if !hasConv {
						nodes = append(nodes, core.Text{
							Content:   tr.TrayNoNodes,
							StyleFunc: func() core.Style { return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink3, Padding: core.Symmetric(4, 2)} },
						})
						return core.Group(nodes)
					}
					agents := conv.AllAgents()
					rows := make([]core.Node, 0, len(agents))
					for idx, ag := range agents {
						rows = append(rows, ctl.buildTrayAgentRow(cx, conv.ID, ag, idx))
					}
					list := core.View{
						TestID:   "tray-agents-list",
						Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Gap: 3},
						Children: rows,
					}
					if len(agents) > 5 {
						// Named by conversation, so that another one's agents open at the top: a Dynamic that reruns keeps the offset of a matching scroll view.
						nodes = append(nodes, core.View{
							TestID: "tray-agents-of-" + conv.ID,
							Style:  core.Style{Width: core.Pct(100)},
							Children: []core.Node{
								core.Scroll{
									TestID:   "tray-agents-scroll",
									Style:    core.Style{Width: core.Pct(100), Height: core.Pt(148)},
									Children: []core.Node{list},
								},
							},
						})
					} else {
						nodes = append(nodes, list)
					}
					return core.Group(nodes)

				default:
					lastHit := 0.0
					lastTTFT := "0.00s"
					if hasConv && conv.TreeMetrics.LatestRequest != nil {
						lastHit = conv.TreeMetrics.LatestRequest.CacheHitRate
						lastTTFT = FormatSec(conv.TreeMetrics.LatestRequest.TTFT)
					}
					return core.Group{
						core.Text{
							Content:   tr.TrayLiveMetrics,
							StyleFunc: func() core.Style { return core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: ctl.palette(cx).Ink3} },
						},
						ctl.buildMetricPairRow(cx, "ov-cache", tr.TrayCacheHitRate, FormatPct(lastHit), "/ "+FormatPct(conv.TreeMetrics.WeightedCacheHitRate)),
						ctl.buildMetricPairRow(cx, "ov-ttft", tr.TrayTTFTLabel, lastTTFT, "/ "+FormatSec(conv.TreeMetrics.AvgTTFT)),
					}
				}
			}),
		},
	}
}

func (ctl *Controller) buildTrayRecentReqRow(cx *core.Scope, conv model.ConversationSnapshot, r model.RequestRecord) core.Node {
	hov := core.NewSignal(cx, false)
	tr := ctl.tr()
	agName := r.AgentName
	if agName == "" {
		if ag, ok := conv.FindAgent(r.AgentID); ok {
			agName = ag.Name
		}
	}
	agName = tr.AgentName(r.AgentID, agName)
	hit := r.CacheHitRate
	if hit <= 0 && (r.InputTokens+r.CacheReadTokens+r.CacheWriteTokens) > 0 {
		hit = model.ComputeCacheHitRate(r.InputTokens, r.CacheReadTokens, r.CacheWriteTokens)
	}
	convID := conv.ID
	agentID := r.AgentID
	title := fmt.Sprintf("#%d %s", r.Seq, TruncateRunes(agName, 16))

	return core.View{
		TestID: fmt.Sprintf("recent-%d", r.Seq),
		Role:   core.RoleButton,
		Label:  title,
		StyleFunc: func() core.Style {
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(4, 6),
				Margin:         core.Symmetric(0, -6),
				CornerRadius:   8,
				Gap:            8,
				Cursor:         core.CursorPointer,
			}
			if hov.Get() {
				st.Background = ctl.palette(cx).CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress:      func(core.PressEvent) { ctl.focusAgent(convID, agentID) },
		Children: []core.Node{
			core.Text{
				MaxLines: 1,
				Content:  title,
				StyleFunc: func() core.Style {
					pal := ctl.palette(cx)
					col := pal.Ink2
					if hov.Get() {
						col = pal.Accent
					}
					return core.Style{FontSize: 12, FontVariant: core.FontTabularNums, Color: col}
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.NoShrink},
				Children: []core.Node{
					core.Text{
						MaxLines:  1,
						Content:   fmt.Sprintf("%.0f%% · %.2fs ·", hit*100, r.TTFT.Seconds()),
						StyleFunc: func() core.Style { return core.Style{FontSize: 12, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink2} },
					},
					core.Text{
						MaxLines: 1,
						Content:  fmt.Sprintf("%.0f", r.DecodeTPS),
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink1}
						},
					},
					core.Show{
						When: hov.Get,
						Then: func(cx *core.Scope) core.Node {
							return core.Icon{
								SVG: theme.IconChevronRight,
								StyleFunc: func() core.Style {
									return core.Style{Width: core.Pt(10), Height: core.Pt(10), Color: ctl.palette(cx).Accent, FlexShrink: core.NoShrink}
								},
							}
						},
					},
				},
			},
		},
	}
}

func (ctl *Controller) buildTrayAgentRow(cx *core.Scope, convID string, ag model.AgentNode, idx int) core.Node {
	hov := core.NewSignal(cx, false)
	tr := ctl.tr()
	weight := core.FontWeightMedium
	if idx > 0 {
		weight = core.FontWeightNormal
	}
	dispName := tr.AgentName(ag.ID, ag.Name)

	var leftNodes []core.Node
	if idx > 0 {
		leftNodes = append(leftNodes, core.Canvas{
			Style: core.Style{
				Width:         core.Pt(14),
				Height:        core.Pt(14),
				Margin:        core.Edges{Left: 4},
				FlexShrink:    core.NoShrink,
				PointerEvents: core.PointerEventsNone,
			},
			Draw: func(d *core.Drawing, size core.Size) {
				pal := ctl.palette(cx)
				col := theme.WithAlpha(pal.Ink3, 0.55)
				if hov.Get() {
					col = pal.Accent
				}
				d.SetStrokeColor(col)
				d.SetLineWidth(1.35)
				d.SetLineCap(core.CapRound)
				d.BeginPath().
					MoveTo(3, 1).
					LineTo(3, 6).
					QuadTo(3, 10, 7, 10).
					LineTo(12, 10).
					Stroke()
			},
		})
	}
	leftNodes = append(leftNodes, core.Text{
		MaxLines: 1,
		Content:  dispName,
		StyleFunc: func() core.Style {
			pal := ctl.palette(cx)
			col := pal.Ink1
			if idx > 0 {
				col = pal.Ink2
			}
			if hov.Get() {
				col = pal.Accent
			}
			return core.Style{
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				FontSize:   12,
				FontWeight: weight,
				Color:      col,
			}
		},
	})

	return core.View{
		TestID: "agent-row-" + ag.ID,
		Role:   core.RoleButton,
		Label:  dispName,
		StyleFunc: func() core.Style {
			st := core.Style{
				Direction:      core.Row,
				Width:          core.Pct(100),
				Padding:        core.Symmetric(5, 8),
				CornerRadius:   10,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            8,
				Cursor:         core.CursorPointer,
			}
			if hov.Get() {
				st.Background = ctl.palette(cx).CardHover
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hov.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hov.Set(false) },
		OnPress:      func(core.PressEvent) { ctl.focusAgent(convID, ag.ID) },
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					AlignItems: core.AlignCenter,
					Gap:        4,
				},
				Children: leftNodes,
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.NoShrink},
				Children: []core.Node{
					core.Text{
						Content: FormatUSD(ag.Metrics.SessionCostUSD),
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 12, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink1, WhiteSpace: core.WhiteSpaceNoWrap}
						},
					},
					core.Text{
						Content: fmt.Sprintf("· %.0f t/s", ag.Metrics.WeightedDecodeTPS),
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 11, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink3, WhiteSpace: core.WhiteSpaceNoWrap}
						},
					},
					core.Show{
						When: hov.Get,
						Then: func(cx *core.Scope) core.Node {
							return core.Icon{
								SVG: theme.IconChevronRight,
								StyleFunc: func() core.Style {
									return core.Style{Width: core.Pt(10), Height: core.Pt(10), Color: ctl.palette(cx).Accent, FlexShrink: core.NoShrink}
								},
							}
						},
					},
				},
			},
		},
	}
}

func (ctl *Controller) buildMetricPairRow(cx *core.Scope, key, label, primary, secondary string) core.Node {
	return core.View{
		TestID: key,
		Style: core.Style{
			Direction:      core.Row,
			Width:          core.Pct(100),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(3, 2),
		},
		Children: []core.Node{
			core.Text{
				MaxLines:  1,
				Content:   label,
				StyleFunc: func() core.Style { return core.Style{FontSize: 12, Color: ctl.palette(cx).Ink2} },
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
				Children: []core.Node{
					core.Text{
						MaxLines: 1,
						Content:  primary,
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink1}
						},
					},
					core.Text{
						MaxLines:  1,
						Content:   secondary,
						StyleFunc: func() core.Style { return core.Style{FontSize: 12, FontVariant: core.FontTabularNums, Color: ctl.palette(cx).Ink3} },
					},
				},
			},
		},
	}
}
