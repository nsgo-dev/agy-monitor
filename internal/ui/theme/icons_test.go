package theme

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestAllIconsValid(t *testing.T) {
	icons := []*core.SVG{
		IconTree, IconContext, IconCost, IconCache, IconClock, IconBolt,
		IconChevronDown, IconChevronLeft, IconChevronRight, IconSettings,
		IconSun, IconMoon, IconBurst, IconGauge, IconBarChart, IconRefresh,
		IconSliders, IconArrowLeft, IconPin, IconActivity,
		IconSearch, IconCopy, IconCheck, IconClose, IconCommand, IconTarget, IconBrandMark,
		IconInspector, IconLayers, IconHUD, IconExpand, IconAlert, IconZoomReset, IconSwimlane,
	}
	for i, ic := range icons {
		if ic == nil {
			t.Fatalf("icon[%d] is nil", i)
		}
		w, h := ic.Size()
		if w <= 0 || h <= 0 {
			t.Fatalf("icon[%d] has invalid size %vx%v", i, w, h)
		}
	}
}
