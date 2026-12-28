package core

import (
	"math"
	"testing"
	"time"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func testChannel(participants ...*mtproto.ChannelParticipant) *channelpb.MutableChannel {
	return &channelpb.MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:        99,
			Megagroup: true,
			DefaultBannedRights: mtproto.MakeTLChatBannedRights(&mtproto.ChatBannedRights{
				UntilDate: math.MaxInt32,
			}).To_ChatBannedRights(),
		}).To_Chat(),
		ChannelParticipants: participants,
	}
}

func TestCheckChannelSendPermission(t *testing.T) {
	c := &MsgCore{}
	creator := mtproto.MakeTLChannelParticipantCreator(&mtproto.ChannelParticipant{
		UserId: 1,
	}).To_ChannelParticipant()
	normal := mtproto.MakeTLChannelParticipant(&mtproto.ChannelParticipant{
		UserId: 2,
	}).To_ChannelParticipant()
	m := testChannel(creator, normal)

	if err := c.checkChannelSendPermission(m, 1); err != nil {
		t.Fatalf("creator should be allowed to send: %v", err)
	}
	if err := c.checkChannelSendPermission(m, 2); err != nil {
		t.Fatalf("normal megagroup participant should be allowed to send: %v", err)
	}
	if err := c.checkChannelSendPermission(m, 3); err != mtproto.ErrChannelPrivate {
		t.Fatalf("non participant should get channel private, got %v", err)
	}

	until := int32(time.Now().Unix()) + 3600
	restricted := mtproto.MakeTLChannelParticipantBanned(&mtproto.ChannelParticipant{
		UserId:       4,
		Peer:         mtproto.MakeTLPeerUser(&mtproto.Peer{UserId: 4}).To_Peer(),
		BannedRights: mtproto.MakeTLChatBannedRights(&mtproto.ChatBannedRights{SendMessages: true, UntilDate: until}).To_ChatBannedRights(),
		Left:         false,
	}).To_ChannelParticipant()
	m = testChannel(creator, restricted)
	if err := c.checkChannelSendPermission(m, 4); err != mtproto.ErrChatWriteForbidden {
		t.Fatalf("restricted participant should get chat write forbidden, got %v", err)
	}
}

func TestChannelMessagePermissions(t *testing.T) {
	c := &MsgCore{}
	creator := mtproto.MakeTLChannelParticipantCreator(&mtproto.ChannelParticipant{
		UserId:      1,
		AdminRights: mtproto.MakeDefaultChatAdminRights(),
	}).To_ChannelParticipant()
	normal := mtproto.MakeTLChannelParticipant(&mtproto.ChannelParticipant{
		UserId: 2,
	}).To_ChannelParticipant()
	admin := mtproto.MakeTLChannelParticipantAdmin(&mtproto.ChannelParticipant{
		UserId: 3,
		AdminRights: mtproto.MakeTLChatAdminRights(&mtproto.ChatAdminRights{
			EditMessages: true,
		}).To_ChatAdminRights(),
	}).To_ChannelParticipant()
	m := testChannel(creator, normal, admin)

	if err := c.channelMessagePermissions(m, 1, 2, false); err != nil {
		t.Fatalf("creator should be allowed to edit others' message: %v", err)
	}
	if err := c.channelMessagePermissions(m, 2, 2, false); err != nil {
		t.Fatalf("author should be allowed to edit own message: %v", err)
	}
	if err := c.channelMessagePermissions(m, 2, 1, false); err != mtproto.ErrChatAdminRequired {
		t.Fatalf("normal member should not edit others' message, got %v", err)
	}
	if err := c.channelMessagePermissions(m, 3, 2, false); err != nil {
		t.Fatalf("admin with edit_messages should be allowed to edit: %v", err)
	}
	if err := c.channelMessagePermissions(m, 2, 2, true); err != mtproto.ErrChatAdminRequired {
		t.Fatalf("normal member should not be allowed to pin own message, got %v", err)
	}
	if err := c.channelMessagePermissions(m, 1, 1, true); err != nil {
		t.Fatalf("creator should be allowed to pin: %v", err)
	}
}

func TestChannelMessageMentionsUser(t *testing.T) {
	msg := mtproto.MakeTLMessage(&mtproto.Message{
		Message: "hi",
		Entities: []*mtproto.MessageEntity{
			mtproto.MakeTLMessageEntityMentionName(&mtproto.MessageEntity{
				Offset:       0,
				Length:       2,
				UserId_INT64: 7,
			}).To_MessageEntity(),
		},
	}).To_Message()

	if !channelMessageMentionsUser(msg, 7) {
		t.Fatal("target user should be mentioned")
	}
	if channelMessageMentionsUser(msg, 8) {
		t.Fatal("other user should not be mentioned")
	}
	if channelMessageMentionsUser(nil, 7) {
		t.Fatal("nil message should not mention anyone")
	}
}

func TestChannelMessageMentionsResolvedUsername(t *testing.T) {
	msg := mtproto.MakeTLMessage(&mtproto.Message{
		Message: "hi @alice",
		Entities: []*mtproto.MessageEntity{
			mtproto.MakeTLMessageEntityMention(&mtproto.MessageEntity{
				Offset:       3,
				Length:       6,
				UserId_INT64: 7,
			}).To_MessageEntity(),
		},
	}).To_Message()
	if !channelMessageMentionsUser(msg, 7) {
		t.Fatal("resolved messageEntityMention should mention target user")
	}
}
