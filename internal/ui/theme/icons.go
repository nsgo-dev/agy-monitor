package theme

import "github.com/nsgo-dev/nsgo/core"

func monoIcon(body string) *core.SVG {
	return monoIconWithStroke("1.8", body)
}

func monoIconWithStroke(strokeWidth, body string) *core.SVG {
	return core.MustParseSVG([]byte(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="` +
			strokeWidth +
			`" stroke-linecap="round" stroke-linejoin="round">` +
			body +
			`</svg>`,
	))
}

// Monochrome SF-style linear vector icons matching antigravity-monitor.
var (
	IconTree = monoIcon(
		`<circle cx="12" cy="5" r="2.5"/><circle cx="6" cy="19" r="2.5"/><circle cx="18" cy="19" r="2.5"/>` +
			`<path d="M12 7.5V13M12 13L6 16.5M12 13L18 16.5"/>`,
	)

	IconContext = monoIcon(
		`<rect x="3" y="4" width="18" height="16" rx="4"/><path d="M9 4v16"/>`,
	)

	IconCost = monoIcon(
		`<path d="M12 2v20M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/>`,
	)

	IconCache = monoIcon(
		`<path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/>`,
	)

	IconClock = monoIcon(
		`<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`,
	)

	IconBolt = monoIcon(
		`<path d="M13 2L3 14h7l-1 8 10-12h-7l1-8z"/>`,
	)

	IconChevronDown = monoIcon(
		`<path d="M6 9l6 6 6-6"/>`,
	)

	IconChevronLeft = monoIcon(
		`<path d="M15 18l-6-6 6-6"/>`,
	)

	IconChevronRight = monoIcon(
		`<path d="M9 18l6-6-6-6"/>`,
	)

	IconSettings = monoIcon(
		`<circle cx="12" cy="12" r="3"/>` +
			`<path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>`,
	)

	IconSun = monoIcon(
		`<circle cx="12" cy="12" r="4"/>` +
			`<path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>`,
	)

	IconMoon = monoIcon(
		`<path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>`,
	)

	IconBurst = monoIcon(
		`<path d="M12 5v14M5 12h14"/>`,
	)

	IconGauge = monoIconWithStroke("1.85",
		`<path d="M12 14l4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/>`,
	)

	IconBarChart = monoIconWithStroke("1.85",
		`<path d="M18 20V10"/><path d="M12 20V4"/><path d="M6 20v-6"/>`,
	)

	IconRefresh = monoIcon(
		`<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>` +
			`<path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`,
	)

	IconSliders = monoIcon(
		`<path d="M21 4h-7M10 4H3M21 12h-9M8 12H3M21 20h-5M12 20H3M14 2v4M8 10v4M16 18v4"/>`,
	)

	IconArrowLeft = monoIcon(
		`<path d="M19 12H5"/><path d="M12 19l-7-7 7-7"/>`,
	)

	IconPin = monoIcon(
		`<path d="M12 17v5"/><path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"/>`,
	)

	IconActivity = monoIcon(
		`<path d="M22 12h-4l-3 9L9 3l-3 9H2"/>`,
	)

	IconSearch = monoIcon(
		`<circle cx="11" cy="11" r="7"/><path d="M21 21l-4.35-4.35"/>`,
	)

	IconCopy = monoIcon(
		`<rect x="9" y="9" width="12" height="12" rx="2.5"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`,
	)

	IconCheck = monoIconWithStroke("2.1",
		`<path d="M20 6L9 17l-5-5"/>`,
	)

	IconClose = monoIcon(
		`<path d="M18 6L6 18M6 6l12 12"/>`,
	)

	IconCommand = monoIcon(
		`<path d="M18 3a3 3 0 0 0-3 3v12a3 3 0 0 0 3 3 3 3 0 0 0 3-3 3 3 0 0 0-3-3H6a3 3 0 0 0-3 3 3 3 0 0 0 3 3 3 3 0 0 0 3-3V6a3 3 0 0 0-3-3 3 3 0 0 0-3 3 3 3 0 0 0 3 3h12a3 3 0 0 0 3-3 3 3 0 0 0-3-3z"/>`,
	)

	IconTarget = monoIcon(
		`<circle cx="12" cy="12" r="8"/><circle cx="12" cy="12" r="3"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2"/>`,
	)

	IconBrandMark = monoIconWithStroke("2.0",
		`<path d="M20.2 15.6A9 9 0 1 1 15.6 3.8"/><path d="M6.5 13h2.8l2-5.5 2.6 8.5 1.8-3.8H18"/>`,
	)

	IconInspector = monoIcon(
		`<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M14 4v16"/>`,
	)

	IconLayers = monoIcon(
		`<path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 12l10 5 10-5"/><path d="M2 17l10 5 10-5"/>`,
	)

	IconHUD = monoIcon(
		`<rect x="3" y="4" width="18" height="16" rx="2.5"/><rect x="11" y="11" width="7" height="5" rx="1"/>`,
	)

	IconExpand = monoIcon(
		`<path d="M15 3h6v6"/><path d="M9 21H3v-6"/><path d="M21 3l-7 7"/><path d="M3 21l7-7"/>`,
	)

	IconAlert = monoIcon(
		`<path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><path d="M12 9v4"/><path d="M12 17h.01"/>`,
	)

	IconZoomReset = monoIcon(
		`<circle cx="11" cy="11" r="7"/><path d="M21 21l-4.35-4.35"/><path d="M8 11h6"/>`,
	)

	IconSwimlane = monoIcon(
		`<path d="M3 6h9"/><path d="M15 6h6"/><path d="M3 12h4"/><path d="M10 12h11"/><path d="M3 18h13"/><path d="M19 18h2"/>`,
	)
)
