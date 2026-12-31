package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestBotProfileShowsCommands(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	bot := &model.Peer{
		Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Helper", IsBot: true, Bio: "I help.",
		BotCommands: []model.BotCommand{{Command: "start", Description: "Start the bot"}, {Command: "help", Description: "Show help"}},
	}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(bot)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(bot)}
	a.selected.Set(string(bot.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Info"); err != nil {
		t.Fatalf("open info: %v", err)
	}
	tt.Frame()
	if !tt.HasText("/start") || !tt.HasText("Start the bot") || !tt.HasText("I help.") {
		t.Fatalf("bot profile texts = %v", tt.Texts())
	}
}

func TestBotProfileShowsPrivacyPolicy(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	bot := &model.Peer{
		Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Helper", IsBot: true,
		BotPrivacyURL: "https://example.com/privacy",
	}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(bot)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(bot)}
	a.selected.Set(string(bot.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Info"); err != nil {
		t.Fatalf("open info: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Privacy policy") {
		t.Fatalf("bot privacy policy missing: %v", tt.Texts())
	}
}
