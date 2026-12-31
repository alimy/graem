package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestChatListMultiSelectActions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob"}
	da := model.NewDialog(alice)
	db := model.NewDialog(bob)
	da.TopMessageID, da.Unread = 10, 2
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.SetDialogs([]*model.Dialog{da, db})
	a.selected.Set(string(alice.Key))
	a.startChatSelection(alice.Key)
	a.toggleChatSelection(bob.Key)
	if !a.chatSelecting.Peek() || len(a.chatSelected.Peek()) != 2 {
		t.Fatalf("selection = %v %v", a.chatSelecting.Peek(), a.chatSelected.Peek())
	}
	a.markSelectedChatsRead()
	if da.Unread != 0 || a.chatSelecting.Peek() {
		t.Fatalf("mark read = %d selecting=%v", da.Unread, a.chatSelecting.Peek())
	}
	a.startChatSelection(alice.Key)
	a.toggleChatSelection(bob.Key)
	a.muteSelectedChats()
	if len(svc.notifySettings) != 2 || !da.Muted || !db.Muted {
		t.Fatalf("mute = %d %v %v", len(svc.notifySettings), da.Muted, db.Muted)
	}
	a.startChatSelection(alice.Key)
	a.archiveSelectedChats()
	if svc.archivedPeer == "" || !svc.archived || da.FolderID != 1 || a.chatSelecting.Peek() {
		t.Fatalf("archive = %q %v folder=%d selecting=%v", svc.archivedPeer, svc.archived, da.FolderID, a.chatSelecting.Peek())
	}
}
