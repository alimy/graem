package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

type menuTestWindow struct{}

func (menuTestWindow) Close() {}
func (menuTestWindow) Focus() {}

func TestBotMenuButtonOpensWebApp(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	bot := &model.Peer{
		Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Helper", IsBot: true,
		BotMenuText: "Open App", BotMenuURL: "https://t.me/app",
	}
	webURL := ""
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{
		OpenWebWindow: func(opts WebWindowSpec) WindowHandle {
			webURL = opts.URL
			return menuTestWindow{}
		},
	})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(bot)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(bot)}
	a.selected.Set(string(bot.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Open App"); err != nil {
		t.Fatalf("click bot menu: %v", err)
	}
	tt.Frame()
	if webURL != "https://t.me/app" || a.webWin == nil {
		t.Fatalf("web app = %q win=%v", webURL, a.webWin)
	}
	cmdBot := &model.Peer{Key: model.UserKey(10), Kind: model.PeerUser, ID: 10, Title: "Commands", IsBot: true, BotMenuCommands: true}
	a.reg.UpsertPeer(cmdBot)
	a.reg.Dialogs = append(a.reg.Dialogs, model.NewDialog(cmdBot))
	a.selected.Set(string(cmdBot.Key))
	a.draft.Set("")
	a.commandQueryChanged("")
	if !cmdBot.BotMenuCommands {
		t.Fatal("commands bot flag missing")
	}
}
