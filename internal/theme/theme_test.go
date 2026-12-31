package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sameColor(a, b s.Color) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B && a.A == b.A
}

func TestPaperThemeTokens(t *testing.T) {
	light := Light()
	dark := Dark()
	if !sameColor(light.Background, s.Hex("#f6f4ef")) || !sameColor(light.Surface, s.Hex("#fbfaf7")) ||
		!sameColor(light.Text, s.Hex("#151413")) || !sameColor(light.Accent, s.Hex("#7a9e00")) ||
		!sameColor(light.AccentText, s.Hex("#0e1900")) || !sameColor(light.Danger, s.Hex("#e2462b")) {
		t.Fatalf("light theme = %+v", light)
	}
	if !sameColor(dark.Background, s.Hex("#171615")) || !sameColor(dark.Surface, s.Hex("#201f1d")) ||
		!sameColor(dark.Text, s.Hex("#f3f1ec")) || !sameColor(dark.Accent, s.Hex("#ddfb4c")) ||
		!sameColor(dark.AccentText, s.Hex("#434d14")) || !sameColor(dark.Danger, s.Hex("#ff5a3c")) {
		t.Fatalf("dark theme = %+v", dark)
	}
	if light.Font != FontSans || dark.Font != FontSans {
		t.Fatalf("fonts = %q %q", light.Font, dark.Font)
	}
	if light.Radius != 6 || dark.Radius != 6 {
		t.Fatalf("radius = %v %v", light.Radius, dark.Radius)
	}
	if light.ScrollbarWidth != 4 || dark.ScrollbarWidth != 4 {
		t.Fatalf("scrollbar width = %v %v", light.ScrollbarWidth, dark.ScrollbarWidth)
	}
	if BackgroundColorCSS(ModeLight) != "#f6f4ef" || BackgroundColorCSS(ModeDark) != "#171615" {
		t.Fatalf("css background = %q %q", BackgroundColorCSS(ModeLight), BackgroundColorCSS(ModeDark))
	}
	_ = ui.Theme{}
}

func TestAccentPresetsAndTextContrast(t *testing.T) {
	if len(AccentPresets) != 6 {
		t.Fatalf("accent presets = %d", len(AccentPresets))
	}
	light := applyAccentTheme(Light(), AccentColor("#DDFB4C"))
	if light.AccentText.R != 21 || light.AccentText.G != 20 || light.AccentText.B != 19 {
		t.Fatalf("accent text on lime = %v", light.AccentText)
	}
	dark := applyAccentTheme(Dark(), AccentColor("#DDFB4C"))
	if dark.AccentText.R != 21 || dark.AccentText.G != 20 || dark.AccentText.B != 19 {
		t.Fatalf("dark accent text on lime = %v", dark.AccentText)
	}
}
