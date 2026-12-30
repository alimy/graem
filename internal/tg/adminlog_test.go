package tg

import (
	"testing"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func TestParseAdminLogEvent(t *testing.T) {
	event := parseAdminLogEvent(tg.ChannelAdminLogEvent{
		ID:     9,
		Date:   1700000000,
		UserID: 7,
		Action: &tg.ChannelAdminLogEventActionChangeTitle{PrevValue: "Old", NewValue: "New"},
	})
	if event.ID != 9 || event.Actor != model.UserKey(7) || event.Kind != "change_title" ||
		event.Prev != "Old" || event.New != "New" {
		t.Fatalf("event = %+v", event)
	}
	invite := parseAdminLogEvent(tg.ChannelAdminLogEvent{
		ID:     10,
		Date:   1700000001,
		UserID: 7,
		Action: &tg.ChannelAdminLogEventActionParticipantInvite{
			Participant: &tg.ChannelParticipant{UserID: 8},
		},
	})
	if invite.Kind != "invite" || invite.Target != model.UserKey(8) {
		t.Fatalf("invite = %+v", invite)
	}
	slow := parseAdminLogEvent(tg.ChannelAdminLogEvent{
		Action: &tg.ChannelAdminLogEventActionToggleSlowMode{PrevValue: 0, NewValue: 60},
	})
	if slow.Kind != "slow_mode" || slow.New != "60" {
		t.Fatalf("slow = %+v", slow)
	}
}
