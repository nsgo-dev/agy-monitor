package theme

import "testing"

func TestResolvePaletteModes(t *testing.T) {
	if p := ResolvePalette(false, ModeLight); p.Dark {
		t.Fatalf("ModeLight returned dark palette")
	}
	if p := ResolvePalette(false, ModeDark); !p.Dark {
		t.Fatalf("ModeDark returned light palette")
	}
	if p := ResolvePalette(true, ModeSystem); !p.Dark {
		t.Fatalf("ModeSystem with systemDark=true should return dark palette")
	}
	if p := ResolvePalette(false, ModeSystem); p.Dark {
		t.Fatalf("ModeSystem with systemDark=false should return light palette")
	}
}

func TestColorHelpers(t *testing.T) {
	c := RGBA8(0, 122, 255, 1.0)
	faded := WithAlpha(c, 0.5)
	_, _, _, a := faded.Components()
	if a < 0.45 || a > 0.55 {
		t.Fatalf("WithAlpha(0.5) alpha = %v, want ~0.5", a)
	}
	mid := MixColor(RGBA8(0, 0, 0, 1), RGBA8(255, 255, 255, 1), 0.5)
	r, g, b, _ := mid.Components()
	if r < 0.45 || g < 0.45 || b < 0.45 {
		t.Fatalf("MixColor midpoint = (%v,%v,%v), want ~0.5", r, g, b)
	}
}
