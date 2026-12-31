package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestBotCommandFilterAndPrefix(t *testing.T) {
	commands := []model.BotCommand{
		{Command: "start", Description: "Start"},
		{Command: "status", Description: "Status"},
		{Command: "help", Description: "Help"},
	}
	if got := filterBotCommands(commands, "st"); len(got) != 2 || got[0].Command != "start" {
		t.Fatalf("filter = %+v", got)
	}
	if got := filterBotCommands(commands, ""); len(got) != 3 {
		t.Fatalf("filter all = %+v", got)
	}
	if _, ok := parseBotCommandPrefix("/start args"); ok {
		t.Fatal("command with args should close popup")
	}
	if prefix, ok := parseBotCommandPrefix("/St"); !ok || prefix != "st" {
		t.Fatalf("prefix = %q %v", prefix, ok)
	}
}

func TestBotCommandPopupAndApply(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	bot := &model.Peer{
		Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bot", IsBot: true,
		BotCommands: []model.BotCommand{
			{Command: "start", Description: "Start bot"},
			{Command: "help", Description: "Show help"},
		},
	}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(bot)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(bot)}
	a.ready.Set(true)
	a.selected.Set(string(bot.Key))
	a.draft.Set("/he")
	a.commandQueryChanged("/he")
	if !a.commandOpen.Peek() {
		t.Fatal("command popup did not open")
	}
	a.applyBotCommand(bot.BotCommands[1])
	if a.commandOpen.Peek() || a.draft.Peek() != "/help " {
		t.Fatalf("after apply = open=%v draft=%q", a.commandOpen.Peek(), a.draft.Peek())
	}
	a.draft.Set("/")
	a.commandQueryChanged("/")
	if !a.commandOpen.Peek() || len(a.currentBotCommands()) != 2 {
		t.Fatalf("commands = %+v", a.currentBotCommands())
	}
	if !a.moveCommandSelection(1) || a.commandIndex.Peek() != 1 {
		t.Fatalf("index = %d", a.commandIndex.Peek())
	}
	if !a.applySelectedBotCommand() || a.draft.Peek() != "/help " {
		t.Fatalf("selected command draft=%q", a.draft.Peek())
	}
	a.draft.Set("/help now")
	a.commandQueryChanged("/help now")
	if a.commandOpen.Peek() {
		t.Fatal("command popup should close when args typed")
	}
}
