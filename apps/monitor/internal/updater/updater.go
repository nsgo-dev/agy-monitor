package appupdater

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	nsgoupdater "github.com/nsgo-dev/nsgo/updater"
)

// CheckNow triggers NSGo's native updater check (Sparkle on macOS, WinSparkle on Windows,
// native alert/installer on Linux).
func CheckNow(cx *core.Scope) {
	if cx == nil {
		return
	}
	nsgoupdater.Check(cx)
}

// CheckDaily performs a silent background update check at most once every 24 hours.
func CheckDaily(cx *core.Scope) {
	if cx == nil {
		return
	}
	nsgoupdater.CheckDaily(cx)
}

// AvailableVersion returns the newly discovered version string if one is pending,
// or "" when up to date or not yet checked. Reading it inside a reactive binding tracks updates.
func AvailableVersion(cx *core.Scope) string {
	if cx == nil {
		return ""
	}
	return strings.TrimSpace(nsgoupdater.Status(cx).Available)
}

// VersionLabel returns a clean display version string such as "v1.1.5" or "dev".
func VersionLabel() string {
	v := strings.TrimSpace(core.App().Version)
	if v == "" {
		return "dev"
	}
	if !strings.HasPrefix(v, "v") {
		return "v" + v
	}
	return v
}
