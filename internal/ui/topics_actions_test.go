package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestTopicRenameCloseAndPin(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	forum := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Forum", IsGroup: true, IsForum: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(forum)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(forum.Key))
	a.OnTopics(forum.Key, []*model.Topic{{ID: 7, Title: "Old", TopMessage: 7}})
	topic := a.topics.Peek()[0]
	a.openTopicRename(topic)
	if !a.topicCreateOpen.Peek() || a.topicCreateTitle.Peek() != "Old" {
		t.Fatalf("rename dialog = %v %q", a.topicCreateOpen.Peek(), a.topicCreateTitle.Peek())
	}
	a.topicCreateTitle.Set("New title")
	a.saveTopicCreate()
	waitFor(t, func() bool { return !a.topicCreateBusy.Peek() && !a.topicCreateOpen.Peek() })
	if svc.topicRenamePeer != forum.Key || svc.topicRenameID != 7 || svc.topicRenameTitle != "New title" {
		t.Fatalf("rename call = %q %d %q", svc.topicRenamePeer, svc.topicRenameID, svc.topicRenameTitle)
	}
	if topics := a.topics.Peek(); len(topics) != 1 || topics[0].Title != "New title" {
		t.Fatalf("renamed topics = %+v", topics)
	}
	a.toggleTopicClosed(a.topics.Peek()[0])
	waitFor(t, func() bool { return svc.topicClosedID == 7 && a.topics.Peek()[0].Closed })
	if !svc.topicClosedValue {
		t.Fatal("topic not closed")
	}
	a.toggleTopicPinned(a.topics.Peek()[0])
	waitFor(t, func() bool { return svc.topicPinnedID == 7 && a.topics.Peek()[0].Pinned })
	if !svc.topicPinnedValue {
		t.Fatal("topic not pinned")
	}
}

func TestCreateTopicWithIconColor(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	forum := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Forum", IsGroup: true, IsForum: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(forum)
	a.ready.Set(true)
	a.selected.Set(string(forum.Key))
	a.openTopicCreate()
	if a.topicCreateColor.Peek() != 0x6FB9F0 {
		t.Fatalf("default topic color = %x", a.topicCreateColor.Peek())
	}
	a.topicCreateTitle.Set("Design")
	a.topicCreateColor.Set(0xCB86DB)
	a.saveTopicCreate()
	if svc.createdTopicPeer != forum.Key || svc.createdTopicTitle != "Design" || svc.createdTopicColor != 0xCB86DB {
		t.Fatalf("create topic = %s %q %x", svc.createdTopicPeer, svc.createdTopicTitle, svc.createdTopicColor)
	}
	a.openTopicCreate()
	a.topicCreateTitle.Set("Invalid")
	a.topicCreateColor.Set(123)
	a.saveTopicCreate()
	if svc.createdTopicColor != 0x6FB9F0 {
		t.Fatalf("invalid color fallback = %x", svc.createdTopicColor)
	}
}
