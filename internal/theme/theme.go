package theme

import (
	"hash/fnv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	ModeSystem = "system"
	ModeLight  = "light"
	ModeDark   = "dark"
)

func LD(light, dark string) s.Color {
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

var (
	WindowBG      = LD("#ffffff", "#17212b")
	DialogBG      = LD("#ffffff", "#17212b")
	DialogHover   = LD("#f1f1f1", "#202b36")
	DialogActive  = LD("#3390ec", "#2b5278")
	DialogBorder  = LD("#f1f1f1", "#232f39")
	NameText      = LD("#222222", "#ffffff")
	PreviewText   = LD("#999999", "#7f91a4")
	DateText      = LD("#999999", "#7f91a4")
	UnreadBG      = LD("#3390ec", "#4082bc")
	UnreadMutedBG = LD("#c4c9cc", "#3e546a")
	Online        = LD("#4dcd5e", "#63b6ff")
	Accent        = LD("#3390ec", "#5288c1")
	AccentHover   = LD("#4aa3f0", "#5f97ce")
	AccentPressed = LD("#2b82d9", "#4478a8")
	Text          = LD("#000000", "#ffffff")
	TextMuted     = LD("#999999", "#708499")
	Divider       = LD("#f1f1f1", "#232f39")
	SelectedText  = LD("#ffffff", "#ffffff")

	InBubble   = LD("#ffffff", "#182533")
	OutBubble  = LD("#effdde", "#2b5278")
	InText     = LD("#000000", "#ffffff")
	OutText    = LD("#000000", "#ffffff")
	InLink     = LD("#168acd", "#70baf5")
	OutLink    = LD("#4b9432", "#ffffff")
	InDate     = LD("#a0acb6", "#6c7883")
	OutDate    = LD("#6fab69", "#7da8d3")
	InService  = LD("#168acd", "#71bafa")
	OutService = LD("#529e39", "#ffffff")
	ServiceBG  = LD("#00000026", "#ffffff1a")
	ServiceFG  = s.RGB(255, 255, 255)
	Tick       = LD("#4fae4e", "#ffffffe5")

	BubbleShadow = s.LightDark(s.RGBA(0, 0, 0, 0.1), s.RGBA(0, 0, 0, 0.28))

	SearchHighlight = s.LightDark(s.RGBA(51, 144, 236, 0.22), s.RGBA(82, 136, 193, 0.38))

	CloudLightText = s.RGB(0, 0, 0)
	CloudLightLink = s.RGB(31, 111, 58)
	CloudLightDate = s.RGBA(0, 0, 0, 0.5)
	CloudLightTick = s.RGB(40, 126, 62)
	CloudDarkText  = s.RGB(255, 255, 255)
	CloudDarkLink  = s.RGB(255, 255, 255)
	CloudDarkDate  = s.RGBA(255, 255, 255, 0.72)
	CloudDarkTick  = s.RGBA(255, 255, 255, 0.9)

	ChatTop    = LD("#dbe4d1", "#0e1621")
	ChatBottom = LD("#a9c3b4", "#17212b")

	SidebarBG     = LD("#ffffff", "#17212b")
	SidebarActive = LD("#3390ec", "#2b5278")
	InfoBG        = LD("#ffffff", "#17212b")
	Error         = LD("#e53935", "#ef5350")

	MenuBG      = LD("#ffffff", "#1c2733")
	MenuBorder  = LD("#e6e6e6", "#2a3947")
	MenuDivider = LD("#ececec", "#2a3947")
	MenuText    = LD("#222222", "#f5f5f5")
	MenuMuted   = LD("#999999", "#708499")
	MenuHover   = LD("#f1f1f1", "#25303d")
	MenuShadow  = s.LightDark(s.RGBA(0, 0, 0, 0.16), s.RGBA(0, 0, 0, 0.45))
)

var peerColors = []s.Color{
	LD("#e17076", "#d16868"),
	LD("#faa774", "#d98d5c"),
	LD("#a695e7", "#8f7fd0"),
	LD("#7bc862", "#6aa855"),
	LD("#6ec9cb", "#5aa8aa"),
	LD("#65aadd", "#548fbf"),
	LD("#ee7aae", "#cf6995"),
}

func PeerColor(key string) s.Color {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return peerColors[int(h.Sum32())%len(peerColors)]
}

func Light() *ui.Theme {
	t := *ui.LightTheme()
	t.Background = s.Hex("#ffffff")
	t.Surface = s.Hex("#f1f1f1")
	t.SurfaceHover = s.Hex("#e9e9e9")
	t.SurfacePressed = s.Hex("#d9d9d9")
	t.Border = s.Hex("#e6e6e6")
	t.Text = s.Hex("#000000")
	t.TextMuted = s.Hex("#999999")
	t.Accent = s.Hex("#3390ec")
	t.AccentHover = s.Hex("#4aa3f0")
	t.AccentPressed = s.Hex("#2b82d9")
	t.AccentText = s.Hex("#ffffff")
	t.InactiveAccent = s.Hex("#a8b0b8")
	t.Danger = s.Hex("#e53935")
	t.Warning = s.Hex("#f59e0b")
	t.Success = s.Hex("#4dcd5e")
	t.Selection = s.RGBA(51, 144, 236, 0.25)
	t.Focus = s.RGBA(51, 144, 236, 0.55)
	t.Scrollbar = s.RGBA(0, 0, 0, 0.22)
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.Radius = 6
	t.FontSize = 13
	t.Font = "Open Sans"
	t.Spacing = 4
	return &t
}

func Dark() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = s.Hex("#17212b")
	t.Surface = s.Hex("#232e3c")
	t.SurfaceHover = s.Hex("#2b3a4a")
	t.SurfacePressed = s.Hex("#2b5278")
	t.Border = s.Hex("#232f39")
	t.Text = s.Hex("#f5f5f5")
	t.TextMuted = s.Hex("#708499")
	t.Accent = s.Hex("#5288c1")
	t.AccentHover = s.Hex("#5f97ce")
	t.AccentPressed = s.Hex("#4478a8")
	t.AccentText = s.Hex("#ffffff")
	t.InactiveAccent = s.Hex("#4a5560")
	t.Danger = s.Hex("#ef5350")
	t.Warning = s.Hex("#f59e0b")
	t.Success = s.Hex("#63b6ff")
	t.Selection = s.RGBA(82, 136, 193, 0.4)
	t.Focus = s.RGBA(100, 185, 250, 0.6)
	t.Scrollbar = s.RGBA(255, 255, 255, 0.25)
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.Radius = 6
	t.FontSize = 13
	t.Font = "Open Sans"
	t.Spacing = 4
	return &t
}

func Apply(c *ui.Context, mode string) {
	ApplyAccent(c, mode, s.Color{})
}

func ApplyAccent(c *ui.Context, mode string, accent s.Color) {
	c.SetMenuPresentation(ui.PopoverMenus)
	switch mode {
	case ModeLight:
		c.SetTheme(Light().WithAccent(accent))
	case ModeDark:
		c.SetTheme(Dark().WithAccent(accent))
	default:
		c.SetThemes(Light().WithAccent(accent), Dark().WithAccent(accent))
	}
}

func BackgroundColorCSS(mode string) string {
	switch mode {
	case ModeLight:
		return "#ffffff"
	case ModeDark:
		return "#17212b"
	default:
		return "light-dark(#ffffff, #17212b)"
	}
}

var folderTagColors = []s.Color{
	LD("#4a90d9", "#5f9fd8"),
	LD("#4caf50", "#63b06a"),
	LD("#e6b800", "#d8b34a"),
	LD("#f28c28", "#dd9550"),
	LD("#e05252", "#d56b6b"),
	LD("#9b59b6", "#a77ac8"),
	LD("#e56ba5", "#d77cae"),
	LD("#7f8c8d", "#8a9aa0"),
}

func FolderTagColor(id int) s.Color {
	if id < 0 || id >= len(folderTagColors) {
		return folderTagColors[0]
	}
	return folderTagColors[id]
}

func ChatGradient() ui.LinearGradient {
	return ChatGradientNamed("default")
}

func ChatGradientNamed(name string) ui.LinearGradient {
	switch name {
	case "blue":
		return ui.LinearGradient{From: LD("#d7e8f5", "#0f2433"), To: LD("#a9c8dd", "#16344a"), Angle: 180}
	case "warm":
		return ui.LinearGradient{From: LD("#f3e1d3", "#2a1e18"), To: LD("#d9b79a", "#3a2a20"), Angle: 180}
	case "gray":
		return ui.LinearGradient{From: LD("#e8e8e8", "#101820"), To: LD("#c5c5c5", "#1c2733"), Angle: 180}
	default:
		return ui.LinearGradient{From: ChatTop, To: ChatBottom, Angle: 180}
	}
}

func MenuPanelStyle() s.Attr {
	return s.Of(
		s.Padding(5), s.MinWidth(190), s.Radius(8),
		s.Background(MenuBG), s.BorderWidth(1), s.BorderColor(MenuBorder),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: MenuShadow}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0)),
	)
}

func MenuRowStyle() s.Attr {
	return s.Of(
		s.Padding(6, 10), s.MinHeight(31), s.Radius(6), s.Gap(10),
		s.TextColor(MenuText),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 90 * time.Millisecond}, Colors: true}),
	)
}

func MenuSeparatorStyle() s.Attr {
	return s.Of(s.Margin(5, 7), s.Background(MenuDivider))
}

func PopoverPanelStyle() s.Attr {
	return s.Of(
		s.Padding(5), s.Gap(2), s.Radius(8),
		s.Background(MenuBG), s.BorderWidth(1), s.BorderColor(MenuBorder),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: MenuShadow}),
	)
}
