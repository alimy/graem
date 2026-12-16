package tg

import "testing"

func TestInputReplyForTopics(t *testing.T) {
	reply := inputReply(0, 5)
	if reply == nil || reply.ReplyToMsgID != 0 {
		t.Fatalf("new topic reply = %+v", reply)
	}
	if top, ok := reply.GetTopMsgID(); !ok || top != 5 {
		t.Fatalf("new topic top = %d %v", top, ok)
	}
	reply = inputReply(10, 5)
	if reply == nil || reply.ReplyToMsgID != 10 {
		t.Fatalf("topic reply = %+v", reply)
	}
	if top, ok := reply.GetTopMsgID(); !ok || top != 5 {
		t.Fatalf("topic reply top = %d %v", top, ok)
	}
	reply = inputReply(10, 1)
	if reply == nil || reply.ReplyToMsgID != 10 {
		t.Fatalf("general reply = %+v", reply)
	}
	if top, ok := reply.GetTopMsgID(); ok || top != 0 {
		t.Fatalf("general top = %d %v", top, ok)
	}
	if inputReply(0, 0) != nil {
		t.Fatal("plain message has a reply")
	}
}
