package tg

import (
	"testing"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func TestMemberRolesAndRights(t *testing.T) {
	creatorParticipant := &tg.ChannelParticipantCreator{
		UserID:      1,
		AdminRights: tg.ChatAdminRights{Other: true, AddAdmins: true},
	}
	creatorParticipant.SetRank("Owner")
	creatorID, creator, ok := memberRoleOf(creatorParticipant)
	if !ok || creatorID != 1 || !creator.creator || !creator.canEdit || creator.rank != "Owner" {
		t.Fatalf("creator = %d %+v %v", creatorID, creator, ok)
	}
	adminParticipant := &tg.ChannelParticipantAdmin{
		CanEdit:     true,
		UserID:      2,
		AdminRights: tg.ChatAdminRights{BanUsers: true},
	}
	adminParticipant.SetRank("Moderator")
	adminID, admin, ok := memberRoleOf(adminParticipant)
	if !ok || adminID != 2 || admin.creator || !admin.canEdit || admin.rank != "Moderator" {
		t.Fatalf("admin = %d %+v %v", adminID, admin, ok)
	}
	if admin.rights.BanUsers != true || admin.rights.ChangeInfo {
		t.Fatalf("admin rights = %+v", admin.rights)
	}
	if _, _, ok := memberRoleOf(&tg.ChannelParticipant{UserID: 3}); ok {
		t.Fatal("plain member reported as an admin")
	}
	rights := model.DefaultAdminRights()
	if back := adminRightsFromTG(adminRightsToTG(rights)); back != rights {
		t.Fatalf("rights round trip = %+v, want %+v", back, rights)
	}
}
