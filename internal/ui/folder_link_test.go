package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestExportFolderInviteLink(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "News"}
	svc := &fakeService{ready: true, self: self, folderInviteURL: "https://t.me/addlist/abc123"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.OnReady(self)
	a.folders.Set([]model.Folder{{
		ID: 2, Title: "Reading",
		Filters: model.FolderFilters{IncludePeers: []model.PeerKey{channel.Key}},
	}})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.exportFolderLink(2)
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return svc.folderInviteID == 2
	})
	if len(svc.folderInvitePeers) != 1 || svc.folderInvitePeers[0] != channel.Key {
		t.Fatalf("folder invite peers = %v", svc.folderInvitePeers)
	}
	if got := tt.Clipboard(); got != "https://t.me/addlist/abc123" {
		t.Fatalf("clipboard = %q", got)
	}
}

func TestOpenAndJoinFolderInvite(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "News", Sig: ui.NewSignal(0)}
	data := &model.FolderInvite{Title: "Reading", Emoticon: "📚", Peers: []*model.Peer{channel}}
	svc := &fakeService{ready: true, self: self, folderInvite: data, folderInviteCheckPeers: []*model.Peer{channel}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if slug, ok := parseFolderInviteLink("https://t.me/addlist/abc123"); !ok || slug != "abc123" {
		t.Fatalf("parse addlist = %q %v", slug, ok)
	}
	a.openFolderInvite("abc123")
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return !a.folderInviteLoading.Peek() && a.folderInviteData.Peek() != nil
	})
	if !a.folderInviteOpen.Peek() || !tt.HasText("Reading") || !tt.HasText("News") {
		t.Fatalf("folder invite dialog texts = %v", tt.Texts())
	}
	if err := tt.Click("Add folder"); err != nil {
		t.Fatalf("click add folder: %v", err)
	}
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return svc.folderInviteJoinSlug == "abc123" && !a.folderInviteOpen.Peek()
	})
	if len(svc.folderInviteJoinPeers) != 1 || svc.folderInviteJoinPeers[0] != channel.Key || a.folderInviteOpen.Peek() {
		t.Fatalf("joined folder = slug %q peers %v open=%v", svc.folderInviteJoinSlug, svc.folderInviteJoinPeers, a.folderInviteOpen.Peek())
	}
}

func TestFolderLinksDialogCopyAndDelete(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, folderLinks: []model.FolderLink{{
		URL: "https://t.me/addlist/abc", Title: "Reading", PeerCount: 2,
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.ready.Set(true)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openFolderLinks(2)
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return !a.folderLinksLoading.Peek() && len(a.folderLinksData.Peek()) == 1
	})
	if !a.folderLinksOpen.Peek() || !tt.HasText("Reading") || !tt.HasText("https://t.me/addlist/abc") {
		t.Fatalf("folder links texts = %v", tt.Texts())
	}
	if err := tt.Click("Copy link"); err != nil {
		t.Fatalf("click copy link: %v", err)
	}
	if got := tt.Clipboard(); got != "https://t.me/addlist/abc" {
		t.Fatalf("clipboard = %q", got)
	}
	if err := tt.Click("Delete link"); err != nil {
		t.Fatalf("click delete link: %v", err)
	}
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return svc.folderLinkDeleteSlug == "abc" && len(a.folderLinksData.Peek()) == 0
	})
	if svc.folderLinkDeleteID != 2 || svc.folderLinksID != 2 {
		t.Fatalf("folder link ids = delete %d load %d", svc.folderLinkDeleteID, svc.folderLinksID)
	}
}
