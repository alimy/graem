package theme

import (
	"hash/fnv"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	ModeSystem = "system"
	ModeLight  = "light"
	ModeDark   = "dark"
)

// Paper theme tokens, ported from Bowel's default "paper" (纸墨) skin.
const (
	FontSans = "Raise Sans, PingFang SC, system-ui"
)

const (
	lightPaper  = "#f6f4ef"
	darkPaper   = "#171615"
	lightPaper2 = "#efece5"
	darkPaper2  = "#1c1b1a"
	lightCard   = "#fbfaf7"
	darkCard    = "#201f1d"
	lightSheet  = "#fdfcf9"
	darkSheet   = "#242321"
	lightInk    = "#151413"
	darkInk     = "#f3f1ec"
	lightInk2   = "#3b3936"
	darkInk2    = "#cfccc5"
	lightMute   = "#8b877e"
	darkMute    = "#8e8a82"
	lightFaint  = "#c2bdb2"
	darkFaint   = "#4d4a45"
	lightSignal = "#e2462b"
	darkSignal  = "#ff5a3c"
	lightGood   = "#2c9a5a"
	darkGood    = "#3fc07a"
	lightWarn   = "#cf8a12"
	darkWarn    = "#f0a630"
	lightAccent = "#7a9e00"
	darkAccent  = "#ddfb4c"
	lightOnAcc  = "#0e1900"
	darkOnAcc   = "#434d14"

	lightHover         = "#eeece7"
	darkHover          = "#201f1e"
	lightPressed       = "#e2e0db"
	darkPressed        = "#2b2a28"
	lightAccentHover   = "#6f9100"
	darkAccentHover    = "#ceea46"
	lightAccentPressed = "#648300"
	darkAccentPressed  = "#bed841"
	lightOutBubble     = "#eceddd"
	darkOutBubble      = "#272819"
	lightMenuHover     = "#f5f4f1"
	darkMenuHover      = "#2c2b29"
	darkRaised         = "#363533"
)

func LD(light, dark string) s.Color {
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

var (
	Paper       = LD(lightPaper, darkPaper)
	Paper2      = LD(lightPaper2, darkPaper2)
	Card        = LD(lightCard, darkCard)
	Sheet       = LD(lightSheet, darkSheet)
	Ink         = LD(lightInk, darkInk)
	Ink2        = LD(lightInk2, darkInk2)
	Mute        = LD(lightMute, darkMute)
	Faint       = LD(lightFaint, darkFaint)
	Signal      = LD(lightSignal, darkSignal)
	Good        = LD(lightGood, darkGood)
	Warn        = LD(lightWarn, darkWarn)
	Hair        = s.LightDark(s.RGBA(21, 20, 19, 0.11), s.RGBA(244, 243, 238, 0.11))
	Hair2       = s.LightDark(s.RGBA(21, 20, 19, 0.06), s.RGBA(244, 243, 238, 0.06))
	Hover       = s.LightDark(s.RGBA(21, 20, 19, 0.035), s.RGBA(244, 243, 238, 0.04))
	Accent      = LD(lightAccent, darkAccent)
	OnAccent    = LD(lightOnAcc, darkOnAcc)
	AccentHover = LD(lightAccentHover, darkAccentHover)
	AccentLine  = Accent
	Raised      = LD(lightCard, darkRaised)
	SelectedBG  = s.LightDark(s.RGBA(21, 20, 19, 0.06), s.RGBA(244, 243, 238, 0.08))
)

// AccentPresets are the theme colors Bowel offers as swatches: the hex kept,
// its light-paper and dark-paper drawings ("" keeps the hex itself), and its
// name. The default is lime (#DDFB4C).
type AccentPreset struct {
	Hex   string
	Light string
	Dark  string
	Name  string
	Zh    string
}

var AccentPresets = []AccentPreset{
	{Hex: "#DDFB4C", Light: "#7a9e00", Dark: "", Name: "Lime", Zh: "青柠"},
	{Hex: "#4B3BF5", Light: "", Dark: "#7b6dff", Name: "Indigo", Zh: "靛蓝"},
	{Hex: "#FF6A3D", Light: "#e8552a", Dark: "", Name: "Coral", Zh: "珊瑚"},
	{Hex: "#14B8A6", Light: "#0e9f8f", Dark: "", Name: "Teal", Zh: "青绿"},
	{Hex: "#FF5FA2", Light: "#e54888", Dark: "", Name: "Pink", Zh: "桃红"},
	{Hex: "ink", Light: lightInk, Dark: darkInk, Name: "Ink", Zh: "墨色"},
}

func accentPair(setting string) (light, dark string) {
	if setting == "" {
		setting = "#DDFB4C"
	}
	for _, preset := range AccentPresets {
		if setting == preset.Hex || (preset.Hex != "ink" && strings.EqualFold(setting, preset.Hex)) {
			light, dark = preset.Light, preset.Dark
			if light == "" {
				light = preset.Hex
			}
			if dark == "" {
				dark = preset.Hex
			}
			return light, dark
		}
	}
	if validHex(setting) {
		return setting, setting
	}
	return lightAccent, darkAccent
}

func validHex(value string) bool {
	if len(value) != 7 || value[0] != '#' {
		return false
	}
	for _, r := range value[1:] {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

// AccentColor is the accent a settings value draws, as s.LightDark(light,dark).
func AccentColor(setting string) s.Color {
	light, dark := accentPair(setting)
	return LD(light, dark)
}

// AccentSwatchColor is the single color a swatch shows in the current mode.
func AccentSwatchColor(setting string) s.Color {
	light, dark := accentPair(setting)
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

const (
	lightRouteDefault = "#2f5bea"
	darkRouteDefault  = "#5b80ff"
	lightRouteAI      = "#7a4de0"
	darkRouteAI       = "#9a74ff"
	lightRouteMedia   = "#e0457b"
	darkRouteMedia    = "#ff5f93"
	lightRouteDev     = "#0e9db1"
	darkRouteDev      = "#22c3d6"
	lightRouteDirect  = "#9a968c"
	darkRouteDirect   = "#77736b"
)

var (
	RouteDefault = LD(lightRouteDefault, darkRouteDefault)
	RouteAI      = LD(lightRouteAI, darkRouteAI)
	RouteMedia   = LD(lightRouteMedia, darkRouteMedia)
	RouteDev     = LD(lightRouteDev, darkRouteDev)
	RouteDirect  = LD(lightRouteDirect, darkRouteDirect)
)

var (
	WindowBG      = Paper
	DialogBG      = Paper2
	DialogHover   = Hover
	DialogActive  = SelectedBG
	DialogBorder  = Hair2
	NameText      = Ink
	PreviewText   = Mute
	DateText      = Mute
	UnreadBG      = Accent
	UnreadFG      = OnAccent
	UnreadMutedBG = Faint
	UnreadMutedFG = Ink
	Online        = Good
	AccentPressed = LD(lightAccentPressed, darkAccentPressed)
	Text          = Ink
	TextMuted     = Mute
	Divider       = Hair
	SelectedText  = Ink

	InBubble   = Card
	OutBubble  = LD(lightOutBubble, darkOutBubble)
	InText     = Ink
	OutText    = Ink
	InLink     = RouteDefault
	OutLink    = RouteDefault
	InDate     = Mute
	OutDate    = Mute
	InService  = Ink2
	OutService = Ink2
	ServiceBG  = Paper2
	ServiceFG  = Ink2
	Tick       = Good

	BubbleShadow = s.LightDark(s.RGBA(0, 0, 0, 0.06), s.RGBA(0, 0, 0, 0.24))

	SearchHighlight = s.LightDark(s.RGBA(122, 158, 0, 0.22), s.RGBA(221, 251, 76, 0.22))

	CloudLightText = s.RGB(0, 0, 0)
	CloudLightLink = s.RGB(122, 158, 0)
	CloudLightDate = s.RGBA(21, 20, 19, 0.55)
	CloudLightTick = s.RGB(44, 154, 90)
	CloudDarkText  = s.RGB(255, 255, 255)
	CloudDarkLink  = s.RGB(221, 251, 76)
	CloudDarkDate  = s.RGBA(243, 241, 236, 0.62)
	CloudDarkTick  = s.RGB(63, 192, 122)

	ChatTop    = Paper
	ChatBottom = Paper

	SidebarBG     = Paper2
	SidebarActive = SelectedBG
	InfoBG        = Paper
	Error         = Signal

	MenuBG      = Sheet
	MenuBorder  = Hair
	MenuDivider = Hair2
	MenuText    = Ink
	MenuMuted   = Mute
	MenuHover   = LD(lightMenuHover, darkMenuHover)
	MenuShadow  = s.LightDark(s.RGBA(0, 0, 0, 0.12), s.RGBA(0, 0, 0, 0.4))
)

var peerColors = []s.Color{
	RouteDefault,
	RouteAI,
	RouteMedia,
	RouteDev,
	Good,
	Warn,
	RouteDirect,
}

func PeerColor(key string) s.Color {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return peerColors[int(h.Sum32())%len(peerColors)]
}

func Light() *ui.Theme {
	t := *ui.LightTheme()
	t.Background = s.Hex(lightPaper)
	t.Surface = s.Hex(lightCard)
	t.SurfaceHover = s.Hex(lightHover)
	t.SurfacePressed = s.Hex(lightPressed)
	t.Border = Hair
	t.Text = s.Hex(lightInk)
	t.TextMuted = s.Hex(lightMute)
	t.Accent = s.Hex(lightAccent)
	t.AccentHover = s.Hex(lightAccentHover)
	t.AccentPressed = s.Hex(lightAccentPressed)
	t.AccentText = s.Hex(lightOnAcc)
	t.InactiveAccent = s.Hex("#d7d5ce")
	t.Danger = s.Hex(lightSignal)
	t.Warning = s.Hex(lightWarn)
	t.Success = s.Hex(lightGood)
	t.Selection = s.RGBA(122, 158, 0, 0.25)
	t.Focus = s.RGBA(122, 158, 0, 0.55)
	t.Scrollbar = s.LightDark(s.RGBA(21, 20, 19, 0.22), s.RGBA(244, 243, 238, 0.26))
	t.ScrollbarWidth = 4
	t.ScrollbarStyle = ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 4, MinLength: 20}
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.Radius = 6
	t.FontSize = 13
	t.Font = FontSans
	t.Spacing = 4
	return &t
}

func Dark() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = s.Hex(darkPaper)
	t.Surface = s.Hex(darkCard)
	t.SurfaceHover = s.Hex(darkHover)
	t.SurfacePressed = s.Hex(darkPressed)
	t.Border = Hair
	t.Text = s.Hex(darkInk)
	t.TextMuted = s.Hex(darkMute)
	t.Accent = s.Hex(darkAccent)
	t.AccentHover = s.Hex(darkAccentHover)
	t.AccentPressed = s.Hex(darkAccentPressed)
	t.AccentText = s.Hex(darkOnAcc)
	t.InactiveAccent = s.Hex("#45433f")
	t.Danger = s.Hex(darkSignal)
	t.Warning = s.Hex(darkWarn)
	t.Success = s.Hex(darkGood)
	t.Selection = s.RGBA(221, 251, 76, 0.25)
	t.Focus = s.RGBA(221, 251, 76, 0.55)
	t.ScrollbarWidth = 4
	t.ScrollbarStyle = ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 4, MinLength: 20}
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	t.Radius = 6
	t.FontSize = 13
	t.Font = FontSans
	t.Spacing = 4
	return &t
}

func Apply(c *ui.Context, mode string) {
	ApplyAccent(c, mode, s.Color{})
}

func accentTextColor(fill s.Color) s.Color {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	lum := 0.2126*lin(fill.R) + 0.7152*lin(fill.G) + 0.0722*lin(fill.B)
	white := 1.05 / (lum + 0.05)
	black := (lum + 0.05) / 0.05
	if white >= black {
		return s.RGB(255, 255, 255)
	}
	return s.RGB(21, 20, 19)
}

var highContrast bool

func SetHighContrast(on bool) {
	highContrast = on
}

func HighContrast() bool {
	return highContrast
}

func applyAccentTheme(t *ui.Theme, accent s.Color) *ui.Theme {
	var u *ui.Theme
	if highContrast {
		u = t.WithPreferences(ui.Preferences{HighContrast: true, Accent: accent})
	} else {
		u = t.WithAccent(accent)
	}
	if accent.IsSet() {
		u.AccentText = accentTextColor(t.Resolve(accent))
	}
	return u
}

func ApplyAccent(c *ui.Context, mode string, accent s.Color) {
	c.SetMenuPresentation(ui.PopoverMenus)
	switch mode {
	case ModeLight:
		c.SetTheme(applyAccentTheme(Light(), accent))
	case ModeDark:
		c.SetTheme(applyAccentTheme(Dark(), accent))
	default:
		c.SetThemes(applyAccentTheme(Light(), accent), applyAccentTheme(Dark(), accent))
	}
}

func BackgroundColorCSS(mode string) string {
	switch mode {
	case ModeLight:
		return lightPaper
	case ModeDark:
		return darkPaper
	default:
		return "light-dark(" + lightPaper + ", " + darkPaper + ")"
	}
}

var folderTagColors = []s.Color{
	RouteDefault,
	RouteAI,
	RouteMedia,
	RouteDev,
	Good,
	Warn,
	Signal,
	RouteDirect,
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
		return ui.LinearGradient{From: LD("#edf1f4", "#181c20"), To: LD("#e3eaf0", "#14181c"), Angle: 180}
	case "warm":
		return ui.LinearGradient{From: LD("#f4efea", "#1d1916"), To: LD("#ebe2d9", "#151210"), Angle: 180}
	case "gray":
		return ui.LinearGradient{From: LD("#efefed", "#1a1a19"), To: LD("#e4e4e1", "#141413"), Angle: 180}
	default:
		return ui.LinearGradient{From: ChatTop, To: ChatBottom, Angle: 180}
	}
}

func MenuPanelStyle() s.Attr {
	return s.Of(
		s.Padding(5), s.MinWidth(190), s.Radius(12),
		s.Background(MenuBG), s.BorderWidth(1), s.BorderColor(MenuBorder),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: MenuShadow}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond}, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0)),
	)
}

func MenuRowStyle() s.Attr {
	return s.Of(
		s.Padding(6, 10), s.MinHeight(31), s.Radius(6), s.Gap(10),
		s.TextColor(MenuText),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond}, Colors: true}),
	)
}

func MenuSeparatorStyle() s.Attr {
	return s.Of(s.Margin(5, 7), s.Background(MenuDivider))
}

func PopoverPanelStyle() s.Attr {
	return s.Of(
		s.Padding(5), s.Gap(2), s.Radius(12),
		s.Background(MenuBG), s.BorderWidth(1), s.BorderColor(MenuBorder),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: MenuShadow}),
	)
}
