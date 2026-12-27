package dao

import (
	"testing"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func TestMakeChannelParticipantAdminWithoutRightsDoesNotGainDefaultRights(t *testing.T) {
	d := &Dao{}
	p := d.MakeChannelParticipantByDO(&dataobject.ChannelParticipantsDO{
		UserId:          1001,
		ParticipantType: mtproto.ChatMemberAdmin,
		AdminRights:     0,
		State:           mtproto.ChatMemberStateNormal,
		JoinedAt:        1700000000,
	})
	if p.GetPredicateName() != mtproto.Predicate_channelParticipantAdmin {
		t.Fatalf("unexpected predicate: %s", p.GetPredicateName())
	}
	if p.GetAdminRights().GetBanUsers() || p.GetAdminRights().GetInviteUsers() || p.GetAdminRights().GetChangeInfo() {
		t.Fatalf("admin with zero stored rights must not get default rights: %v", p.GetAdminRights())
	}
}

func TestMakeChannelParticipantRestrictedUsesBannedPredicateWithLeftFalse(t *testing.T) {
	d := &Dao{}
	rights := mtproto.MakeTLChatBannedRights(&mtproto.ChatBannedRights{
		SendMessages: true,
		UntilDate:    1800000000,
	}).To_ChatBannedRights()
	p := d.MakeChannelParticipantByDO(&dataobject.ChannelParticipantsDO{
		UserId:          1002,
		ParticipantType: mtproto.ChatMemberNormal,
		BannedRights:    int64(rights.ToBannedRights()),
		State:           mtproto.ChatMemberStateNormal,
		JoinedAt:        1700000000,
	})
	if p.GetPredicateName() != mtproto.Predicate_channelParticipantBanned {
		t.Fatalf("unexpected predicate: %s", p.GetPredicateName())
	}
	if p.GetLeft() {
		t.Fatal("restricted member should keep left=false")
	}
	if !p.GetBannedRights().GetSendMessages() {
		t.Fatal("restricted member should retain banned rights")
	}
}

func TestMakeChannelParticipantDateUsesKickedAtForBanned(t *testing.T) {
	d := &Dao{}
	p := d.MakeChannelParticipantByDO(&dataobject.ChannelParticipantsDO{
		UserId:          1003,
		ParticipantType: mtproto.ChatMemberBanned,
		State:           mtproto.ChatMemberStateKicked,
		JoinedAt:        1700000000,
		KickedAt:        1700001234,
	})
	if p.GetDate() != 1700001234 {
		t.Fatalf("expected kicked date, got %d", p.GetDate())
	}
	if !p.GetLeft() {
		t.Fatal("kicked member should have left=true")
	}
}
