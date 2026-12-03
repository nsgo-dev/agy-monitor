package desktop

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

type swimlaneRowData struct {
	agentID   string
	agentName string
	reqs      []model.RequestRecord
	lastSeq   int
}

// buildSwimlaneLanes groups the active request window into up to 16 parallel agent lanes,
// keeping Root first when present and ordering subagent lanes by most recent activity.
func (a *App) buildSwimlaneLanes(conv model.ConversationSnapshot, reqs []model.RequestRecord) ([]swimlaneRowData, int, int) {
	if len(reqs) == 0 {
		return nil, 0, 0
	}
	minSeq, maxSeq := reqs[0].Seq, reqs[0].Seq
	byAgent := make(map[string]*swimlaneRowData)
	order := make([]string, 0, 12)
	for _, r := range reqs {
		if r.Seq < minSeq {
			minSeq = r.Seq
		}
		if r.Seq > maxSeq {
			maxSeq = r.Seq
		}
		agID := r.AgentID
		if agID == "" {
			agID = conv.Root.ID
		}
		lane, ok := byAgent[agID]
		if !ok {
			name := r.AgentName
			if name == "" {
				if ag, found := conv.FindAgent(agID); found {
					name = ag.Name
				}
			}
			lane = &swimlaneRowData{
				agentID:   agID,
				agentName: name,
			}
			byAgent[agID] = lane
			order = append(order, agID)
		}
		lane.reqs = append(lane.reqs, r)
		if r.Seq > lane.lastSeq {
			lane.lastSeq = r.Seq
		}
	}

	lanes := make([]swimlaneRowData, 0, len(order))
	for _, id := range order {
		lanes = append(lanes, *byAgent[id])
	}
	sort.SliceStable(lanes, func(i, j int) bool {
		if lanes[i].agentID == conv.Root.ID {
			return true
		}
		if lanes[j].agentID == conv.Root.ID {
			return false
		}
		return lanes[i].lastSeq > lanes[j].lastSeq
	})
	if len(lanes) > 16 {
		lanes = lanes[:16]
	}
	return lanes, minSeq, maxSeq
}

func (a *App) buildSwimlaneView(cx *core.Scope) core.Node {
	// Structural memo keyed only by ordered lane agent IDs so live ticks update bars in-place!
	laneListKey := core.NewMemo(cx, func() string {
		conv, vm, ok := a.currentScopeView()
		if !ok {
			return ""
		}
		reqs := a.visibleChartRequests(vm.requests)
		lanes, _, _ := a.buildSwimlaneLanes(conv, reqs)
		if len(lanes) == 0 {
			return ""
		}
		ids := make([]string, len(lanes))
		for i, l := range lanes {
			ids[i] = l.agentID
		}
		return conv.ID + "|" + strings.Join(ids, ",")
	})

	return core.View{
		TestID: "req-swimlane-wrap",
		Style: core.Style{
			Direction:  core.Column,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
			Width:      core.Pct(100),
		},
		Children: []core.Node{
			// Quiet timeline sequence ruler aligned over the lane bar tracks.
			core.Show{
				When: func() bool { return laneListKey.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					rulerTick := func(pos int) string {
						_ = a.snapRevSig.Get()
						_, vm, ok := a.currentScopeView()
						if !ok {
							return ""
						}
						reqs := a.visibleChartRequests(vm.requests)
						if len(reqs) == 0 {
							return ""
						}
						minS, maxS := reqs[0].Seq, reqs[len(reqs)-1].Seq
						if maxS < minS {
							minS, maxS = maxS, minS
						}
						switch pos {
						case 0:
							return fmt.Sprintf("#%d", minS)
						case 1:
							if maxS-minS < 2 {
								return ""
							}
							return fmt.Sprintf("#%d", (minS+maxS)/2)
						default:
							if maxS == minS {
								return ""
							}
							return fmt.Sprintf("#%d", maxS)
						}
					}
					tickSt := func() core.Style {
						return core.Style{
							FontSize:    9,
							FontVariant: core.FontTabularNums,
							Color:       theme.WithAlpha(a.palette(cx).Ink3, 0.78),
							WhiteSpace:  core.WhiteSpaceNoWrap,
						}
					}
					return core.View{
						TestID: "swimlane-ruler",
						Style: core.Style{
							Direction:      core.Row,
							Width:          core.Pct(100),
							Padding:        core.Edges{Left: 134, Right: 8, Bottom: 2},
							JustifyContent: core.JustifySpaceBetween,
							AlignItems:     core.AlignCenter,
						},
						Children: []core.Node{
							core.Text{ContentFunc: func() string { return rulerTick(0) }, StyleFunc: tickSt},
							core.Text{ContentFunc: func() string { return rulerTick(1) }, StyleFunc: tickSt},
							core.Text{ContentFunc: func() string { return rulerTick(2) }, StyleFunc: tickSt},
						},
					}
				},
			},
			core.Scroll{
				TestID: "swimlane-scroll",
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
					Width:      core.Pct(100),
					Height:     core.Pct(100),
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						key := laneListKey.Get()
						if key == "" {
							return core.View{
								Style: core.Style{
									Width:          core.Pct(100),
									Height:         core.Pt(96),
									JustifyContent: core.JustifyCenter,
									AlignItems:     core.AlignCenter,
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return a.tr().SwimlaneEmpty },
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 12, Color: a.palette(cx).Ink3}
										},
									},
								},
							}
						}
						parts := strings.SplitN(key, "|", 2)
						if len(parts) < 2 || parts[1] == "" {
							return nil
						}
						laneIDs := strings.Split(parts[1], ",")
						rows := make([]core.Node, 0, len(laneIDs))
						for _, id := range laneIDs {
							if id != "" {
								rows = append(rows, a.buildSwimlaneLaneRow(cx, id))
							}
						}
						return core.View{
							TestID: "swimlane-rows",
							Style: core.Style{
								Direction: core.Column,
								Width:     core.Pct(100),
								Gap:       5,
								Padding:   core.Edges{Top: 4, Bottom: 4},
							},
							Children: rows,
						}
					}),
				},
			},
			// Live hover readout footer bar for the Swimlane Waterfall.
			core.View{
				TestID: "swimlane-footer",
				StyleFunc: func() core.Style {
					pal := a.palette(cx)
					return core.Style{
						Direction:      core.Row,
						Width:          core.Pct(100),
						Padding:        core.Edges{Top: 7},
						Borders:        core.Edges{Top: 1},
						BorderColors:   core.EdgeColors{Top: pal.Divider},
						JustifyContent: core.JustifySpaceBetween,
						AlignItems:     core.AlignCenter,
						Gap:            8,
					}
				},
				Children: []core.Node{
					core.Text{
						MaxLines: 1,
						ContentFunc: func() string {
							conv, vm, ok := a.currentScopeView()
							if !ok || len(vm.requests) == 0 {
								return a.tr().NoRequests
							}
							targetSeq := a.swimlaneHoverSeqSig.Get()
							if targetSeq <= 0 {
								targetSeq = a.pinnedReqSeqSig.Get()
							}
							req := vm.requests[len(vm.requests)-1]
							if targetSeq > 0 {
								for _, r := range vm.requests {
									if r.Seq == targetSeq {
										req = r
										break
									}
								}
							}
							name := req.AgentName
							if name == "" {
								if ag, found := conv.FindAgent(req.AgentID); found {
									name = a.tr().AgentName(ag.ID, ag.Name)
								} else {
									name = a.tr().MainAgent
								}
							}
							tr := a.tr()
							return fmt.Sprintf("#%d %s · %s %s · TTFT %s · TPS %s · %s",
								req.Seq, name, tr.InspHit, theme.FormatPct(req.CacheHitRate*100),
								theme.FormatSec(req.TTFT.Seconds()), theme.FormatTPS(req.DecodeTPS),
								theme.FormatUSD(req.CostUSD),
							)
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    11.5,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink2,
								FlexShrink:  core.Shrink(1),
								MinWidth:    core.Pt(0),
							}
						},
					},
					func() core.Node {
						swBtnHov := core.NewSignal(cx, false)
						return core.View{
							TestID:    "swimlane-inspect-btn",
							Role:      core.RoleButton,
							LabelFunc: func() string { return a.tr().InspectorTitle },
							StyleFunc: func() core.Style {
								pal := a.palette(cx)
								bg := pal.AccentSoft
								if swBtnHov.Get() {
									bg = theme.WithAlpha(pal.Accent, 0.20)
								}
								return core.Style{
									Padding:      core.Symmetric(3, 9),
									CornerRadius: 999,
									Background:   bg,
									Cursor:       core.CursorPointer,
									FlexShrink:   core.NoShrink,
								}
							},
							OnMouseEnter: func(core.MouseEvent) { swBtnHov.Set(true) },
							OnMouseLeave: func(core.MouseEvent) { swBtnHov.Set(false) },
							OnPress: func(core.PressEvent) {
								seq := a.swimlaneHoverSeqSig.Get()
								if seq <= 0 {
									seq = a.pinnedReqSeqSig.Get()
								}
								a.OpenInspector(seq)
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										return a.tr().InspectorOpenBtn + " ›"
									},
									StyleFunc: func() core.Style {
										return core.Style{
											FontSize:   11,
											FontWeight: core.FontWeightSemibold,
											Color:      a.palette(cx).Accent,
											WhiteSpace: core.WhiteSpaceNoWrap,
										}
									},
								},
							},
						}
					}(),
				},
			},
		},
	}
}

func (a *App) buildSwimlaneLaneRow(cx *core.Scope, agID string) core.Node {
	hoveredLane := core.NewSignal(cx, false)
	var barHitRects []struct {
		seq int
		x1  float32
		x2  float32
	}

	laneReqs := func() (model.ConversationSnapshot, []model.RequestRecord, int, int, bool) {
		conv, vm, ok := a.currentScopeView()
		if !ok {
			return model.ConversationSnapshot{}, nil, 0, 0, false
		}
		all := a.visibleChartRequests(vm.requests)
		if len(all) == 0 {
			return conv, nil, 0, 0, false
		}
		minSeq, maxSeq := all[0].Seq, all[0].Seq
		var mine []model.RequestRecord
		for _, r := range all {
			if r.Seq < minSeq {
				minSeq = r.Seq
			}
			if r.Seq > maxSeq {
				maxSeq = r.Seq
			}
			rid := r.AgentID
			if rid == "" {
				rid = conv.Root.ID
			}
			if rid == agID {
				mine = append(mine, r)
			}
		}
		return conv, mine, minSeq, maxSeq, true
	}

	hitTestX := func(x float32) int {
		for i := len(barHitRects) - 1; i >= 0; i-- {
			r := barHitRects[i]
			if x >= r.x1-4 && x <= r.x2+4 {
				return r.seq
			}
		}
		return 0
	}

	return core.View{
		TestID: "swimlane-lane-" + agID,
		StyleFunc: func() core.Style {
			pal := a.palette(cx)
			st := core.Style{
				Direction:    core.Row,
				Width:        core.Pct(100),
				Height:       core.Pt(28),
				Padding:      core.Symmetric(0, 8),
				CornerRadius: 10,
				AlignItems:   core.AlignCenter,
				Gap:          8,
				Background:   theme.ScaleAlpha(pal.SegBg, 0.65),
				BorderWidth:  0.5,
				BorderColor:  theme.ScaleAlpha(pal.Divider, 0.6),
			}
			if hoveredLane.Get() {
				st.Background = pal.CardHover
				st.BorderColor = pal.RimEdge
			}
			return st
		},
		OnMouseEnter: func(core.MouseEvent) { hoveredLane.Set(true) },
		OnMouseLeave: func(core.MouseEvent) {
			hoveredLane.Set(false)
			a.swimlaneHoverSeqSig.Set(0)
		},
		OnContextMenu: func(e core.ContextMenuEvent) {
			a.showAgentContextMenu(cx, agID, e.PagePosition)
		},
		Children: []core.Node{
			// Left clickable agent label column.
			core.View{
				TestID: "swimlane-label-" + agID,
				Role:   core.RoleButton,
				Style: core.Style{
					Direction:      core.Row,
					Width:          core.Pt(118),
					FlexShrink:     core.NoShrink,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Gap:            5,
					Cursor:         core.CursorPointer,
				},
				OnPress: func(core.PressEvent) { a.FocusAgent(agID) },
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							Gap:        5,
							AlignItems: core.AlignCenter,
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(0),
							Overflow:   core.Hidden,
						},
						Children: []core.Node{
							core.View{
								StyleFunc: func() core.Style {
									pal := a.palette(cx)
									col := pal.Accent
									if conv, ok := a.currentConversation(); ok {
										if ag, found := conv.FindAgent(agID); found {
											wt := a.settingsSig.Get().ContextWarnThreshold
											if wt > 0 && ag.ContextRatio >= wt {
												col = pal.Danger
											} else if agID != conv.ActiveAgentID && agID != conv.Root.ID {
												col = pal.Indigo
											}
										}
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
									if conv, ok := a.currentConversation(); ok {
										if ag, found := conv.FindAgent(agID); found {
											return a.tr().AgentName(agID, ag.Name)
										}
									}
									return a.tr().AgentName(agID, agID)
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   11,
										FontWeight: core.FontWeightMedium,
										Color:      a.palette(cx).Ink1,
										FlexShrink: core.Shrink(1),
										MinWidth:   core.Pt(0),
									}
								},
							},
						},
					},
					core.Text{
						ContentFunc: func() string {
							_, mine, _, _, _ := laneReqs()
							return fmt.Sprintf(a.tr().SwimlaneLaneReqFmt, len(mine))
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:    10,
								FontVariant: core.FontTabularNums,
								Color:       a.palette(cx).Ink3,
								WhiteSpace:  core.WhiteSpaceNoWrap,
								FlexShrink:  core.NoShrink,
							}
						},
					},
				},
			},
			// Right interactive horizontal timeline waterfall canvas.
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					Height:     core.Pct(100),
					Cursor:     core.CursorPointer,
				},
				OnMouseMove: func(e core.MouseEvent) {
					seq := hitTestX(float32(e.Position.X))
					if seq != a.swimlaneHoverSeqSig.Get() {
						a.swimlaneHoverSeqSig.Set(seq)
					}
				},
				OnMouseDown: func(e core.MouseButtonEvent) {
					if seq := hitTestX(float32(e.Position.X)); seq > 0 {
						a.pinnedReqSeqSig.Set(seq)
						a.OpenInspector(seq)
					}
				},
				Children: []core.Node{
					core.Canvas{
						TestID: "swimlane-canvas-" + agID,
						Style: core.Style{
							Width:  core.Pct(100),
							Height: core.Pct(100),
						},
						Draw: func(d *core.Drawing, size core.Size) {
							w, h := float32(size.Width), float32(size.Height)
							if w <= 8 || h <= 4 {
								return
							}
							_, mine, minSeq, maxSeq, ok := laneReqs()
							if !ok {
								return
							}
							pal := a.palette(cx)
							metric := a.metricSig.Get()
							hovSeq := a.swimlaneHoverSeqSig.Get()
							pinSeq := a.pinnedReqSeqSig.Get()
							baseCol := a.metricStrokeColor(pal, metric)

							// Subtle center rail track.
							d.SetStrokeColor(theme.ScaleAlpha(pal.Divider, 0.9))
							d.SetLineWidth(1)
							d.BeginPath().MoveTo(4, h/2).LineTo(w-4, h/2).Stroke()

							span := float32(max(1, maxSeq-minSeq))
							padL, padR := float32(6), float32(12)
							usableW := w - padL - padR
							if usableW < 10 {
								return
							}

							barHitRects = barHitRects[:0]
							barH := float32(14)
							barY := (h - barH) / 2

							for _, r := range mine {
								frac := float32(0.5)
								if maxSeq > minSeq {
									frac = float32(r.Seq-minSeq) / span
								}
								dur := r.TotalDuration.Seconds()
								if dur <= 0 {
									dur = r.TTFT.Seconds()
								}
								// Map latency into crisp proportional pill width (10..44pt).
								bw := float32(math.Min(44, math.Max(10, 10+dur*3.2)))
								cxPos := padL + frac*usableW
								x1 := cxPos - bw/2
								if x1 < padL {
									x1 = padL
								}
								if x1+bw > w-4 {
									x1 = w - 4 - bw
								}
								barHitRects = append(barHitRects, struct {
									seq int
									x1  float32
									x2  float32
								}{seq: r.Seq, x1: x1, x2: x1 + bw})

								col := baseCol
								if metric == MetricTTFT && r.TTFT.Seconds() >= 4.0 {
									col = pal.Danger
								} else if metric == MetricCache && r.CacheHitRate < 0.50 {
									col = pal.Amber
								}

								isActive := r.Seq == hovSeq || r.Seq == pinSeq
								fillCol := theme.WithAlpha(col, 0.78)
								if isActive {
									fillCol = col
								}
								d.SetFillColor(fillCol)
								d.BeginPath().RoundRect(x1, barY, bw, barH, barH/2).Fill()

								if isActive {
									d.SetStrokeColor(core.RGB(0xFFFFFF))
									d.SetLineWidth(1.5)
									d.BeginPath().RoundRect(x1, barY, bw, barH, barH/2).Stroke()
								}
							}
						},
					},
				},
			},
		},
	}
}
