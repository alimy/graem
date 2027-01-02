package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestFolderUnreadCounts(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	group := &model.Peer{Key: model.ChannelKey(1), Kind: model.PeerChannel, ID: 1, Title: "Group", IsGroup: true}
	muted := &model.Peer{Key: model.ChannelKey(2), Kind: model.PeerChannel, ID: 2, Title: "Muted", IsGroup: true}
	alice := &model.Peer{Key: model.UserKey(3), Kind: model.PeerUser, ID: 3, Title: "Alice", IsContact: true}
	news := &model.Peer{Key: model.ChannelKey(4), Kind: model.PeerChannel, ID: 4, Title: "News", IsChannel: true}
	dGroup := &model.Dialog{Peer: group, Unread: 3}
	dMuted := &model.Dialog{Peer: muted, Unread: 5, Muted: true}
	dAlice := &model.Dialog{Peer: alice, Unread: 2}
	dNews := &model.Dialog{Peer: news, Unread: 4}
	dArchived := &model.Dialog{Peer: &model.Peer{Key: model.ChannelKey(5), Kind: model.PeerChannel, ID: 5, Title: "Old", IsChannel: true}, Unread: 6, FolderID: 1}
	a.reg.DialogsSig.Set([]*model.Dialog{dGroup, dMuted, dAlice, dNews, dArchived})
	a.folders.Set([]model.Folder{
		{ID: 2, Title: "Work", Filters: model.FolderFilters{Groups: true, ExcludeMuted: true}},
		{ID: 3, Title: "Press", Filters: model.FolderFilters{IncludePeers: []model.PeerKey{news.Key}}},
		{ID: 4, Title: "People", Filters: model.FolderFilters{Contacts: true}},
	})
	if got := a.folderUnreadCount(2); got != 3 {
		t.Fatalf("work unread = %d", got)
	}
	if got := a.folderUnreadCount(3); got != 4 {
		t.Fatalf("press unread = %d", got)
	}
	if got := a.folderUnreadCount(4); got != 2 {
		t.Fatalf("people unread = %d", got)
	}
	if got := a.folderUnreadCount(1); got != 6 {
		t.Fatalf("archive unread = %d", got)
	}
	if got := a.folderUnreadCount(0); got != 0 {
		t.Fatalf("all chats unread = %d", got)
	}
}
