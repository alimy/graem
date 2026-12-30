package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestChannelCommentsDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43,
		Title: "News", IsChannel: true, LinkedChatID: 99,
	}
	discussion := &model.Peer{
		Key: model.ChannelKey(99), Kind: model.PeerChannel, ID: 99, AccessHash: 100,
		Title: "Discussion", IsGroup: true,
	}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	comment := model.NewMessage()
	comment.ID = 2
	comment.Peer = discussion.Key
	comment.From = alice.Key
	comment.Date = time.Now()
	comment.Text = "Nice post"
	svc := &fakeService{ready: true, self: self, commentsPeers: []*model.Peer{alice}, commentsData: &model.Comments{
		DiscussionPeer: discussion,
		RootID:         11,
		Messages:       []*model.Message{comment},
		Total:          1,
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(discussion)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	post := model.NewMessage()
	post.ID = 5
	post.Peer = channel.Key
	post.From = channel.Key
	post.Date = time.Now()
	post.Text = "Post text"
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(channel)}
	a.selected.Set(string(channel.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openComments(post)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.commentsLoading.Peek() || a.commentsData.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if svc.commentsPeer != channel.Key || svc.commentsID != 5 || !a.commentsOpen.Peek() {
		t.Fatalf("comments = peer %q id %d open %v", svc.commentsPeer, svc.commentsID, a.commentsOpen.Peek())
	}
	if !tt.HasText("Nice post") || !tt.HasText("Post text") {
		t.Fatalf("comments texts = %v", tt.Texts())
	}
	a.commentsDraft.Set("Thanks")
	a.sendComment()
	if len(svc.sent) != 1 || svc.sent[0] != "Thanks" || svc.sentTopics[0] != 0 {
		t.Fatalf("sent comment = %v topics=%v", svc.sent, svc.sentTopics)
	}
	data := a.commentsData.Peek()
	if data == nil || len(data.Messages) != 2 || data.Messages[1].Text != "Thanks" {
		t.Fatalf("pending comment not appended: %+v", data)
	}
	a.closeComments()
}
