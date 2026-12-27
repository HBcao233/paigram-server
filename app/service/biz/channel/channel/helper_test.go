package channel

import (
	"math"
	"testing"

	"github.com/teamgram/proto/mtproto"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestMutableChannelHiddenPrehistoryAndConversions(t *testing.T) {
	creator := mtproto.MakeTLChannelParticipantCreator(&mtproto.ChannelParticipant{
		UserId:      1001,
		AdminRights: mtproto.MakeDefaultChatAdminRights(),
	}).To_ChannelParticipant()

	m := &MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:                      10,
			Title:                   "test",
			Megagroup:               true,
			AccessHash_FLAGINT64:    wrapperspb.Int64(123),
			ParticipantsCount_INT32: 1,
			Photo:                   mtproto.MakeTLChatPhotoEmpty(nil).To_ChatPhoto(),
		}).To_Chat(),
		ChannelFull: mtproto.MakeTLChannelFull(&mtproto.ChatFull{
			Id:               10,
			About:            "about",
			HiddenPrehistory: true,
			Pts:              7,
			ChatPhoto:        mtproto.MakeTLPhotoEmpty(nil).To_Photo(),
			NotifySettings:   mtproto.MakeTLPeerNotifySettings(&mtproto.PeerNotifySettings{}).To_PeerNotifySettings(),
		}).To_ChatFull(),
		ChannelParticipants: []*mtproto.ChannelParticipant{creator},
	}

	if !m.HiddenPrehistory() {
		t.Fatal("expected hidden prehistory")
	}
	if !m.IsCreator(1001) {
		t.Fatal("expected creator")
	}
	if !m.CanEditHistoryVisibility(1001) {
		t.Fatal("expected creator can edit history visibility")
	}
	if m.CanChangeInfo(2002) {
		t.Fatal("unexpected permission for non participant")
	}

	chat := m.ToUnsafeChannel(1001)
	if chat.GetId() != 10 || !chat.GetMegagroup() || !chat.GetCreator() {
		t.Fatalf("unexpected channel: %v", chat)
	}
	if chat.GetPredicateName() != mtproto.Predicate_channel {
		t.Fatalf("unexpected predicate: %s", chat.GetPredicateName())
	}

	full := m.ToChannelFull(1001)
	if full.GetId() != 10 || !full.GetHiddenPrehistory() || full.GetPts() != 7 {
		t.Fatalf("unexpected full channel: %v", full)
	}
	if full.GetPredicateName() != mtproto.Predicate_channelFull {
		t.Fatalf("unexpected full predicate: %s", full.GetPredicateName())
	}

	raw, err := proto.Marshal(m)
	if err != nil {
		t.Fatalf("marshal MutableChannel: %v", err)
	}
	var decoded MutableChannel
	if err := proto.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal MutableChannel: %v", err)
	}
	if decoded.Id() != 10 || !decoded.HiddenPrehistory() {
		t.Fatalf("unexpected decoded channel: %v", &decoded)
	}
}

func TestMutableChannelToUnsafeChannelKeepsRestrictedMemberLeftFalse(t *testing.T) {
	restricted := mtproto.MakeTLChannelParticipantBanned(&mtproto.ChannelParticipant{
		UserId:       2004,
		Left:         false,
		Peer:         mtproto.MakeTLPeerUser(&mtproto.Peer{UserId: 2004}).To_Peer(),
		BannedRights: &mtproto.ChatBannedRights{SendMessages: true, UntilDate: math.MaxInt32},
	}).To_ChannelParticipant()
	m := &MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:        10,
			Megagroup: true,
		}).To_Chat(),
		ChannelParticipants: []*mtproto.ChannelParticipant{restricted},
	}
	chat := m.ToUnsafeChannel(2004)
	if chat.GetLeft() {
		t.Fatal("restricted member should not be marked as left")
	}
	if chat.GetBannedRights() == nil || !chat.GetBannedRights().GetSendMessages() {
		t.Fatal("restricted member should retain banned rights")
	}
}

func TestMutableChannelCanInviteWithNilDefaultBannedRights(t *testing.T) {
	normal := mtproto.MakeTLChannelParticipant(&mtproto.ChannelParticipant{
		UserId: 2002,
	}).To_ChannelParticipant()
	m := &MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:        10,
			Megagroup: true,
		}).To_Chat(),
		ChannelParticipants: []*mtproto.ChannelParticipant{normal},
	}
	if !m.CanInvite(2002) {
		t.Fatal("expected nil default banned rights to mean no invite restriction")
	}
}

func TestMutableChannelRestrictedMemberCanInviteChecksParticipantRights(t *testing.T) {
	restricted := mtproto.MakeTLChannelParticipantBanned(&mtproto.ChannelParticipant{
		UserId:       2004,
		Left:         false,
		Peer:         mtproto.MakeTLPeerUser(&mtproto.Peer{UserId: 2004}).To_Peer(),
		BannedRights: &mtproto.ChatBannedRights{InviteUsers: true, UntilDate: math.MaxInt32},
	}).To_ChannelParticipant()
	m := &MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:        10,
			Megagroup: true,
		}).To_Chat(),
		ChannelParticipants: []*mtproto.ChannelParticipant{restricted},
	}
	if m.IsBanned(2004) {
		t.Fatal("restricted member should not be treated as kicked")
	}
	if !m.IsParticipant(2004) {
		t.Fatal("restricted member should still be a participant")
	}
	if m.CanInvite(2004) {
		t.Fatal("member banned from inviting must not be able to invite")
	}
}

func TestMutableChannelBroadcastInviteRequiresAdmin(t *testing.T) {
	normal := mtproto.MakeTLChannelParticipant(&mtproto.ChannelParticipant{
		UserId: 2002,
	}).To_ChannelParticipant()
	admin := mtproto.MakeTLChannelParticipantAdmin(&mtproto.ChannelParticipant{
		UserId:      2003,
		AdminRights: &mtproto.ChatAdminRights{InviteUsers: true},
	}).To_ChannelParticipant()
	m := &MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:        10,
			Broadcast: true,
		}).To_Chat(),
		ChannelParticipants: []*mtproto.ChannelParticipant{normal, admin},
	}
	if m.CanInvite(2002) {
		t.Fatal("broadcast channel subscriber must not be able to invite users")
	}
	if !m.CanInvite(2003) {
		t.Fatal("broadcast channel admin with invite rights should be able to invite users")
	}
}
