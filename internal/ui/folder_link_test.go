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
