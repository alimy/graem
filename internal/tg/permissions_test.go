package tg

import (
	"testing"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func TestApplySelfChannelAccessBroadcast(t *testing.T) {
	channel := peerFromChannel(&tg.Channel{ID: 1, Broadcast: true, Megagroup: false})
	if channel.CanSendAnyMessage() || !channel.WriteKnown {
		t.Fatalf("broadcast default access = any %v known %v", channel.CanSendAnyMessage(), channel.WriteKnown)
	}
	cp := *channel
	applySelfChannelAccess(&cp, &tg.ChannelParticipantAdmin{
		AdminRights: tg.ChatAdminRights{PostMessages: true},
	}, model.DefaultGroupPermissions())
	if !cp.CanSendAnyMessage() || !cp.CanSendText() || !cp.CanSendMedia() {
		t.Fatalf("broadcast admin access = any %v text %v media %v", cp.CanSendAnyMessage(), cp.CanSendText(), cp.CanSendMedia())
	}
	noPost := *channel
	applySelfChannelAccess(&noPost, &tg.ChannelParticipantAdmin{
		AdminRights: tg.ChatAdminRights{DeleteMessages: true},
	}, model.DefaultGroupPermissions())
	if noPost.CanSendAnyMessage() || noPost.CanSendText() || noPost.CanSendMedia() {
		t.Fatalf("broadcast non-posting admin access = any %v", noPost.CanSendAnyMessage())
	}
}

func TestApplySelfChannelAccessGroupRestrictions(t *testing.T) {
	group := peerFromChannel(&tg.Channel{ID: 2, Megagroup: true})
	perms := model.DefaultGroupPermissions()
	perms.SendMessages = false
	cp := *group
	applySelfChannelAccess(&cp, &tg.ChannelParticipant{UserID: 9}, perms)
	if !cp.CanSendAnyMessage() || cp.CanSendText() || !cp.CanSendMedia() {
		t.Fatalf("media-only group access = any %v text %v media %v", cp.CanSendAnyMessage(), cp.CanSendText(), cp.CanSendMedia())
	}
	banned := *group
	applySelfChannelAccess(&banned, &tg.ChannelParticipantBanned{
		BannedRights: tg.ChatBannedRights{SendMedia: true},
	}, model.DefaultGroupPermissions())
	if banned.CanSendMedia() || !banned.CanSendText() {
		t.Fatalf("banned media access = text %v media %v", banned.CanSendText(), banned.CanSendMedia())
	}
	left := *group
	applySelfChannelAccess(&left, &tg.ChannelParticipantBanned{
		Left: true,
	}, model.DefaultGroupPermissions())
	if left.CanSendAnyMessage() || !left.Left {
		t.Fatalf("left group access = any %v left %v", left.CanSendAnyMessage(), left.Left)
	}
	admin := *group
	applySelfChannelAccess(&admin, &tg.ChannelParticipantAdmin{
		AdminRights: tg.ChatAdminRights{DeleteMessages: true},
	}, perms)
	if !admin.CanSendAnyMessage() || !admin.CanSendText() {
		t.Fatalf("admin group access = any %v text %v", admin.CanSendAnyMessage(), admin.CanSendText())
	}
}
