package appui

import (
	"github.com/egoist/mygo/ui"
)

func svg(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	iconSend     = svg(`<path d="M4 12 20 4l-5.5 16-3.5-6.5L4 12Z"/><path d="m11 13.5 4-4"/>`)
	iconAttach   = svg(`<path d="M20 11.5 12.5 19a5 5 0 0 1-7-7l7.4-7.4a3.5 3.5 0 0 1 5 5L10.7 16a2 2 0 0 1-2.8-2.8l6.6-6.6"/>`)
	iconSearch   = svg(`<circle cx="11" cy="11" r="6.5"/><path d="m16 16 4 4"/>`)
	iconMenu     = svg(`<path d="M4 7h16M4 12h16M4 17h16"/>`)
	iconMore     = svg(`<circle cx="12" cy="5" r="1.5"/><circle cx="12" cy="12" r="1.5"/><circle cx="12" cy="19" r="1.5"/>`)
	iconBack     = svg(`<path d="m14 6-6 6 6 6"/>`)
	iconNext     = svg(`<path d="m10 6 6 6-6 6"/>`)
	iconClose    = svg(`<path d="m6 6 12 12M18 6 6 18"/>`)
	iconCheck    = svg(`<path d="m5 12 4.5 4.5L19 7"/>`)
	iconChecks   = svg(`<path d="m3 12 4 4 8-8"/><path d="m11 16 1 1 9-9"/>`)
	iconClock    = svg(`<circle cx="12" cy="12" r="8"/><path d="M12 7v5l3 2"/>`)
	iconPin      = svg(`<path d="m14 3 7 7-3 1-4 4-1 4-3-3-4 4-1-1 4-4-3-3 4-1 4-4 1-3Z"/>`)
	iconMute     = svg(`<path d="M5 9v6h4l5 4V5L9 9H5Z"/><path d="m17 9 4 6M21 9l-4 6"/>`)
	iconDelete   = svg(`<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6"/>`)
	iconEdit     = svg(`<path d="M4 20h4L20 8l-4-4L4 16v4Z"/><path d="m14 6 4 4"/>`)
	iconReply    = svg(`<path d="M9 7 4 12l5 5"/><path d="M4 12h9a6 6 0 0 1 6 6v1"/>`)
	iconForward  = svg(`<path d="m15 6 6 6-6 6"/><path d="M21 12H8a5 5 0 0 0-5 5"/>`)
	iconCopy     = svg(`<rect x="8" y="8" width="11" height="12" rx="2"/><path d="M16 8V5a1 1 0 0 0-1-1H5a1 1 0 0 0-1 1v11a1 1 0 0 0 1 1h3"/>`)
	iconDownload = svg(`<path d="M12 4v11M8 11l4 4 4-4M5 20h14"/>`)
	iconFile     = svg(`<path d="M6 3h8l4 4v14H6V3Z"/><path d="M14 3v5h5"/>`)
	iconEmoji    = svg(`<circle cx="12" cy="12" r="8"/><path d="M9 10h.01M15 10h.01M8.5 14a4.5 4.5 0 0 0 7 0"/>`)
	iconSettings = svg(`<circle cx="12" cy="12" r="3"/><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6 7 7M17 17l1.4 1.4M18.4 5.6 17 7M7 17l-1.4 1.4"/>`)
	iconDown     = svg(`<path d="m6 9 6 6 6-6"/>`)
	iconSidebar  = svg(`<rect x="3.5" y="5" width="17" height="14" rx="4"/><path d="M14.5 5v14"/>`)
	iconPlus     = svg(`<path d="M12 5v14M5 12h14"/>`)
	iconUser     = svg(`<circle cx="12" cy="8" r="3.5"/><path d="M5 20a7 7 0 0 1 14 0"/>`)
	iconVolume   = svg(`<path d="M4 9v6h4l5 4V5L8 9H4Z"/><path d="M16 9a4 4 0 0 1 0 6"/>`)
	iconPhoto    = svg(`<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="9" cy="10" r="1.6"/><path d="m4 18 5-5 4 4 3-3 4 4"/>`)
	iconPlay     = svg(`<path d="m9 6 9 6-9 6V6Z"/>`)
	iconPause    = svg(`<path d="M9 6v12M15 6v12"/>`)
	iconNetwork  = svg(`<circle cx="12" cy="12" r="8"/><path d="M4 12h16M12 4a13 13 0 0 1 0 16M12 4a13 13 0 0 0 0 16"/>`)
	iconLock     = svg(`<rect x="5" y="10" width="14" height="10" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/>`)
)
