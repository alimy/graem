package appui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryPostWithAreas(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	a.openStoryPostDialog()
	a.storyPostPath.Set("/tmp/story.png")
	a.storyAreaKind.Set("url")
	a.storyAreaURL.Set("t.me/news")
	a.storyAreaAnchor.Set("top")
	a.addStoryArea()
	a.storyAreaKind.Set("weather")
	a.storyAreaEmoji.Set("🌤")
	a.storyAreaTemp.Set("21")
	a.addStoryArea()
	a.storyAreaKind.Set("reaction")
	a.storyAreaReaction.Set("🔥")
	a.addStoryArea()
	if areas := a.storyPostAreas.Peek(); len(areas) != 3 || areas[0].URL != "https://t.me/news" || areas[0].Y != 20 ||
		areas[1].Kind != "weather" || areas[1].Temperature != 21 || areas[1].Emoji != "🌤" ||
		areas[2].Kind != "reaction" || areas[2].Emoji != "🔥" {
		t.Fatalf("editor areas = %+v", areas)
	}
	a.storyAreaKind.Set("url")
	a.storyAreaURL.Set("invalid")
	a.addStoryArea()
	if a.storyAreaErr.Peek() != "Enter a valid link." || len(a.storyPostAreas.Peek()) != 3 {
		t.Fatalf("invalid url = err %q areas %+v", a.storyAreaErr.Peek(), a.storyPostAreas.Peek())
	}
	a.saveStoryPost()
	waitFor(t, func() bool { return !a.storyPostBusy.Peek() })
	if len(svc.storyPostedAreas) != 3 || svc.storyPostedAreas[0].Kind != "url" ||
		svc.storyPostedAreas[1].Kind != "weather" || svc.storyPostedAreas[2].Kind != "reaction" {
		t.Fatalf("posted areas = %+v", svc.storyPostedAreas)
	}
}

func TestStoryViewerShowsAreas(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 7
	m.StoryID = 7
	m.Peer = self.Key
	m.From = self.Key
	m.Media = model.Media{
		Kind: model.MediaPhoto, Width: 900, Height: 1600,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 7, AccessHash: 1},
	}
	m.Text = "Story caption"
	m.StoryAreas = []model.StoryArea{
		{Kind: "url", URL: "https://example.com"},
		{Kind: "weather", Emoji: "☀️", Temperature: 21},
		{Kind: "reaction", Emoji: "🔥"},
	}
	a.openPhoto(m)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Story caption") || !tt.HasText("Link: https://example.com") || !tt.HasText("Weather: ☀️ 21°C") || !tt.HasText("🔥") {
		t.Fatalf("story caption/areas missing: %v", tt.Texts())
	}
	if err := tt.Click("🔥"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return svc.storyReactionEmoji == "🔥" })
}

func TestStoryAreaHorizontalAnchors(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	a.openStoryPostDialog()
	a.storyAreaKind.Set("url")
	a.storyAreaURL.Set("https://example.com")
	a.storyAreaAnchorX.Set("left")
	a.addStoryArea()
	a.storyAreaURL.Set("https://example.org")
	a.storyAreaAnchorX.Set("right")
	a.addStoryArea()
	areas := a.storyPostAreas.Peek()
	if len(areas) != 2 || areas[0].X >= 50 || areas[1].X <= 50 {
		t.Fatalf("horizontal anchors = %+v", areas)
	}
}

func TestStoryPostPreviewLoads(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	path := filepath.Join(t.TempDir(), "story.png")
	if err := os.WriteFile(path, gradientPNG(t, 90, 160), 0o600); err != nil {
		t.Fatal(err)
	}
	a.openStoryPostDialog()
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.storyPostPath.Set(path)
	a.loadStoryPostPreview(path)
	waitFor(t, func() bool {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		return a.storyPostBitmap.Peek() != nil
	})
	if _, ok := tt.Find("Story preview"); !ok {
		t.Fatalf("story preview thumbnail missing: %v", tt.Texts())
	}
}

func TestStoryAreaDragInPreview(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	path := filepath.Join(t.TempDir(), "story.png")
	if err := os.WriteFile(path, gradientPNG(t, 90, 160), 0o600); err != nil {
		t.Fatal(err)
	}
	a.openStoryPostDialog()
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.storyPostPath.Set(path)
	a.loadStoryPostPreview(path)
	waitFor(t, func() bool {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		return a.storyPostBitmap.Peek() != nil
	})
	a.storyAreaKind.Set("url")
	a.storyAreaURL.Set("https://example.com")
	a.storyAreaAnchorX.Set("center")
	a.storyAreaAnchor.Set("bottom")
	a.addStoryArea()
	tt.Frame()
	rect, ok := tt.Find("Story preview")
	if !ok {
		t.Fatalf("preview missing: %v", tt.Texts())
	}
	start := ui.Point{X: rect.X + rect.W*0.5, Y: rect.Y + rect.H*0.74}
	tt.FingerDown(start)
	tt.Advance(16 * time.Millisecond)
	tt.FingerMove(ui.Point{X: start.X + rect.W*0.15, Y: start.Y - rect.H*0.1})
	tt.Advance(16 * time.Millisecond)
	tt.FingerUp(ui.Point{X: start.X + rect.W*0.15, Y: start.Y - rect.H*0.1})
	tt.Frame()
	areas := a.storyPostAreas.Peek()
	if len(areas) != 1 || areas[0].X <= 55 || areas[0].Y >= 74 {
		t.Fatalf("dragged area = %+v", areas)
	}
}

func TestStoryLocationAreaOpensMap(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	var opened []string
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{OpenURL: func(url string) { opened = append(opened, url) }})
	a.openStoryArea(model.StoryArea{Kind: "location", Lat: 55.75, Lon: 37.62})
	if len(opened) != 1 || !strings.Contains(opened[0], "openstreetmap.org/?mlat=55.750000") {
		t.Fatalf("map opened = %v", opened)
	}
	a.openStoryArea(model.StoryArea{Kind: "location"})
	if len(opened) != 1 {
		t.Fatalf("zero location should not open map: %v", opened)
	}
}
