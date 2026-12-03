package appupdater

import "testing"

func TestVersionLabelFallback(t *testing.T) {
	got := VersionLabel()
	if got == "" {
		t.Fatalf("VersionLabel returned empty string")
	}
}
