package theme

import "testing"

func TestFormatHelpers(t *testing.T) {
	if got := FormatCompactTokens(512); got != "512" {
		t.Fatalf("FormatCompactTokens(512) = %q", got)
	}
	if got := FormatCompactTokens(25600); got != "25.6K" {
		t.Fatalf("FormatCompactTokens(25600) = %q", got)
	}
	if got := FormatCompactTokens(13_400_000); got != "13.4M" {
		t.Fatalf("FormatCompactTokens(13.4M) = %q", got)
	}
	if got := FormatCompactTokens(1_200_000_000); got != "1.2B" {
		t.Fatalf("FormatCompactTokens(1.2B) = %q", got)
	}
	if got := FormatIntCommas(1846); got != "1,846" {
		t.Fatalf("FormatIntCommas(1846) = %q", got)
	}
	if got := FormatUSD(0.042); got != "$0.042" {
		t.Fatalf("FormatUSD(0.042) = %q", got)
	}
	if got := FormatUSD2(12.345); got != "$12.35" {
		t.Fatalf("FormatUSD2(12.345) = %q", got)
	}
}

func TestShortWorkspacePath(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"agy-monitor", "agy-monitor"},
		{"/Users/dev/Workspace/oss/nsgo-dev/agy-monitor", "~/…/nsgo-dev/agy-monitor"},
		{"/home/dev/projects/foo/bar/baz", "~/…/bar/baz"},
		{"/opt/very/deep/enterprise/service/repo", "…/service/repo"},
		{"/Users/dev/app", "~/app"},
	}
	for _, tc := range cases {
		if got := ShortWorkspacePath(tc.in); got != tc.want {
			t.Errorf("ShortWorkspacePath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
