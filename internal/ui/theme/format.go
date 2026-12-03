package theme

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// FormatCompactTokens formats token counts compactly (e.g. 512, 25.6K, 13.4M, 1.2B).
func FormatCompactTokens(n int64) string {
	if n < 0 {
		n = 0
	}
	switch {
	case n >= 1_000_000_000:
		return fmt.Sprintf("%.1fB", float64(n)/1e9)
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK", float64(n)/1e3)
	default:
		return fmt.Sprintf("%d", n)
	}
}

// FormatTokensK formats token counts using K/M/B suffixes cleanly.
func FormatTokensK(n int64) string {
	return FormatCompactTokens(n)
}

// FormatUSD formats a live telemetry USD amount with 3 decimal places ($0.042).
func FormatUSD(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		v = 0
	}
	return fmt.Sprintf("$%.3f", v)
}

// FormatUSD2 formats an aggregated historical USD amount with 2 decimal places ($12.34).
func FormatUSD2(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		v = 0
	}
	return fmt.Sprintf("$%.2f", v)
}

// FormatPct formats a 0..100 percentage value with 1 decimal place (94.2%).
func FormatPct(pct float64) string {
	if math.IsNaN(pct) || math.IsInf(pct, 0) || pct < 0 {
		pct = 0
	}
	return fmt.Sprintf("%.1f%%", pct)
}

// FormatSec formats a duration in seconds with 2 decimal places (0.42s).
func FormatSec(sec float64) string {
	if math.IsNaN(sec) || math.IsInf(sec, 0) || sec < 0 {
		sec = 0
	}
	return fmt.Sprintf("%.2fs", sec)
}

// FormatTPS formats a decode throughput figure with 1 decimal place (124.5).
func FormatTPS(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		v = 0
	}
	return fmt.Sprintf("%.1f", v)
}

// FormatIntCommas formats an integer with ASCII thousands separators (1,846).
func FormatIntCommas(n int) string {
	if n < 0 {
		return "-" + FormatIntCommas(-n)
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// ShortName truncates s to at most maxRunes runes, appending an ellipsis when truncated.
func ShortName(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	return string(r[:maxRunes]) + "…"
}

// ShortWorkspacePath compresses deep absolute workspace paths so the trailing project
// directory always remains readable inside narrow sidebars (e.g. "~/…/nsgo-dev/agy-monitor").
func ShortWorkspacePath(raw string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return ""
	}
	// Normalize Windows separators for uniform segment splitting while preserving simple labels.
	norm := strings.ReplaceAll(p, "\\", "/")
	if !strings.Contains(norm, "/") {
		return p
	}
	norm = strings.TrimRight(norm, "/")
	if norm == "" {
		return "/"
	}

	// Replace user home prefix with "~" when recognizable.
	homePrefix := false
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		hNorm := strings.TrimRight(strings.ReplaceAll(home, "\\", "/"), "/")
		if norm == hNorm {
			return "~"
		}
		if strings.HasPrefix(norm, hNorm+"/") {
			norm = "~" + norm[len(hNorm):]
			homePrefix = true
		}
	}
	if !homePrefix {
		// Also collapse standard macOS /Users/<name>/... or Linux /home/<name>/... paths in fixtures/tests.
		parts := strings.Split(strings.TrimLeft(norm, "/"), "/")
		if len(parts) >= 2 && (parts[0] == "Users" || parts[0] == "home") && strings.HasPrefix(norm, "/") {
			rest := parts[2:]
			if len(rest) == 0 {
				return "~"
			}
			norm = "~/" + strings.Join(rest, "/")
			homePrefix = true
		}
	}

	if len(norm) <= 20 {
		return norm
	}

	segs := strings.Split(norm, "/")
	clean := make([]string, 0, len(segs))
	for _, s := range segs {
		if s != "" {
			clean = append(clean, s)
		}
	}
	if len(clean) <= 2 {
		return norm
	}

	if clean[0] == "~" {
		if len(clean) == 3 {
			return "~/" + clean[1] + "/" + clean[2]
		}
		return "~/…/" + clean[len(clean)-2] + "/" + clean[len(clean)-1]
	}

	// Non-home absolute path: preserve the last 2 meaningful segments.
	tail := filepath.ToSlash(clean[len(clean)-2] + "/" + clean[len(clean)-1])
	return "…/" + tail
}
