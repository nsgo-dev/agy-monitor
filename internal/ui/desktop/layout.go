package desktop

import "github.com/nsgo-dev/nsgo/core"

// layoutMetrics holds smooth responsive dimensions derived from the window viewport.
// At the default 900x590 size (<= 980x660), scaleX=scaleY=0 so every pixel matches
// the crisp compact baseline. On enlarged or maximized screens (e.g. 1920x1080),
// the sidebar widens gracefully and the right canvas caps to balanced editorial
// proportions centered inside the Liquid Glass stage.
type layoutMetrics struct {
	scaleX          core.Points
	scaleY          core.Points
	scale           core.Points
	outerPad        core.Points
	layoutGap       core.Points
	sidebarW        core.Points
	canvasMaxW      core.Points
	canvasMaxH      core.Points
	stageCenter     bool
	headerRightPadT core.Points

	sectionGap       core.Points
	histSectionGap   core.Points
	headerTitleSize  core.Points
	heroPctSize      core.Points
	heroBarH         core.Points
	kpiValueSize     core.Points
	kpiHistValueSize core.Points
	kpiPadY          core.Points
	kpiPadX          core.Points
	cardPadY         core.Points
	cardPadX         core.Points
}

func computeLayout(winW, winH core.Points, bar core.Edges) layoutMetrics {
	if winW <= 0 {
		winW = 900
	}
	if winH <= 0 {
		winH = 590
	}
	const (
		baseW      = core.Points(980)
		maxScaleW  = core.Points(1560)
		baseH      = core.Points(660)
		maxScaleH  = core.Points(940)
		canvasCapW = core.Points(1240)
		canvasCapH = core.Points(860)
	)

	sx := clamp01p((winW - baseW) / (maxScaleW - baseW))
	sy := clamp01p((winH - baseH) / (maxScaleH - baseH))
	s := min(sx, sy)

	outerPad := 12 + 6*s
	layoutGap := 12 + 6*sx
	sideW := sidebarWidth + 68*sx

	rightPaneW := winW - outerPad*2 - sideW - layoutGap
	innerH := winH - outerPad*2
	stageCenter := rightPaneW > canvasCapW+1 || innerH > canvasCapH+1

	// Only reserve top-right titlebar clearance when the header sits close to
	// the window's top-right native min/max/close controls.
	rightTopPad := core.Points(0)
	if bar.Right > 0 && bar.Top > 0 {
		topMargin := outerPad
		if innerH > canvasCapH {
			topMargin += (innerH - canvasCapH) / 2
		}
		rightMargin := outerPad
		if rightPaneW > canvasCapW {
			rightMargin += (rightPaneW - canvasCapW) / 2
		}
		if topMargin < bar.Top+6 && rightMargin < bar.Right+12 {
			rightTopPad = max(core.Points(18), bar.Top-10)
		}
	}

	return layoutMetrics{
		scaleX:           sx,
		scaleY:           sy,
		scale:            s,
		outerPad:         outerPad,
		layoutGap:        layoutGap,
		sidebarW:         sideW,
		canvasMaxW:       canvasCapW,
		canvasMaxH:       canvasCapH,
		stageCenter:      stageCenter,
		headerRightPadT:  rightTopPad,
		sectionGap:       12 + 4*s,
		histSectionGap:   11 + 4*s,
		headerTitleSize:  20 + 4*s,
		heroPctSize:      20 + 4*s,
		heroBarH:         10 + 2*s,
		kpiValueSize:     23 + 4*s,
		kpiHistValueSize: 21 + 4*s,
		kpiPadY:          15 + 3*s,
		kpiPadX:          15 + 4*s,
		cardPadY:         12 + 4*s,
		cardPadX:         16 + 4*s,
	}
}

func clamp01p(v core.Points) core.Points {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
