package appui

import (
	"testing"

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
