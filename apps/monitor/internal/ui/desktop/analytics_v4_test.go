package desktop_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/mock"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/desktop"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDesktopMissionControlV4(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	dApp := desktop.New(prov, desktop.Options{
		ThemeMode: "light",
		History:   sampleHistory(),
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(1040, 660),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// 1. Unified Top Command Bar Session Switcher popover switches sessions cleanly.
	app.Find("id:flight-topbar")
	app.Press("id:session-picker")
	app.Press("id:conv-conv-payments")
	app.Find("id:main-header >> text:payments-api 重构")
	app.Press("id:session-picker")
	app.Press("id:conv-conv-monitor")
	app.Find("id:main-header >> text:antigravity_monitor")

	// 2. Obsidian Flight Deck: 5-cell Hero Ribbon + Inline Model Chips + 2x2 Swarm Bay + Right Live Request Stream.
	app.Find("id:kpi-cost")
	app.Find("id:kpi-cache")
	app.Find("id:kpi-active-peak")
	app.Find("id:live-stream-col")
	app.Find("id:anomaly-radar")
	app.Find("id:model-mini-split")
	app.Find("id:live-feed-list")

	// Clicking a live stream feed row opens the slide-over Request Inspector Drawer!
	app.Press("id:feed-filter-anomaly")
	app.Press("id:feed-filter-all")
	app.Press("id:feed-req-16")
	app.Find("id:inspector-drawer")
	app.Key("escape")
	app.WaitForGone("id:inspector-drawer", time.Second)

	// 3. Dedicated Agents View (⌘2): Squads | List | Full-Height Lanes.
	app.Key("mod+2")
	app.Find("id:agents-canvas")
	app.Find("id:agents-squads-list")
	app.Press("id:agents-mode-1")
	app.Find("id:agents-flat-card")
	app.Press("id:agents-mode-2")
	app.Find("id:agents-lanes-card")
	app.Find("id:req-swimlane-wrap")
	app.Press("id:agents-mode-0")

	// 4. Dedicated Cost & Models View (⌘3): Model Attribution Table + Notable Outliers.
	app.Key("mod+3")
	app.Find("id:cost-canvas")
	app.Find("id:cost-models-card")
	app.Find("id:cost-notable-card")
	app.Press("id:notable-tab-slow")
	app.Press("id:notable-tab-cache")
	app.Press("id:notable-tab-cost")

	// Clicking a model row in Cost Attribution filters the Telemetry Chart and jumps back to Live Cockpit!
	app.Press("id:cost-model-row-0")
	app.Find("id:main-canvas")
	app.Find("id:curve-model-filter-pill")
	// Clicking the dismissible filter pill clears the model filter.
	app.Press("id:curve-model-filter-pill")
	app.WaitForGone("id:curve-model-filter-pill", time.Second)

	// 5. History View (⌘4) and back to Overview (⌘1).
	app.Key("mod+4")
	app.Find("id:history-canvas")
	app.Key("mod+1")
	app.Find("id:main-canvas")
}
