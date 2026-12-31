package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestFolderPeerIncludeExcludePicker(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work"}})
	a.openFolderEditor(2, "Work", "")
	a.openFolderPeerPicker("include")
	a.toggleFolderPeer(alice.Key)
	a.toggleFolderPeer(bob.Key)
	a.saveFolderPeerPicker()
	rules := a.currentFolderEditRules()
	if len(rules.IncludePeers) != 2 {
		t.Fatalf("include peers = %v", rules.IncludePeers)
	}
	a.openFolderPeerPicker("exclude")
	a.toggleFolderPeer(alice.Key)
	a.saveFolderPeerPicker()
	rules = a.currentFolderEditRules()
	if len(rules.ExcludePeers) != 1 || rules.ExcludePeers[0] != alice.Key {
		t.Fatalf("exclude peers = %v", rules.ExcludePeers)
	}
	a.saveFolderEdit()
	if len(svc.folderRules.IncludePeers) != 2 || len(svc.folderRules.ExcludePeers) != 1 {
		t.Fatalf("saved rules = %+v", svc.folderRules)
	}
}

func TestCreateFolderWithCategoryRules(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.openFolderCreate()
	a.folderCreateTitle.Set("Groups")
	a.setFolderCreateFilters(model.FolderFilters{Groups: true, ExcludeMuted: true})
	a.saveFolderCreate()
	if a.folderCreateOpen.Peek() || !svc.createdFolderFilters.Groups || !svc.createdFolderFilters.ExcludeMuted || len(svc.createdFolderPeers) != 0 {
		t.Fatalf("create folder = open=%v filters=%+v peers=%v err=%q", a.folderCreateOpen.Peek(), svc.createdFolderFilters, svc.createdFolderPeers, a.folderCreateErr.Peek())
	}
}
