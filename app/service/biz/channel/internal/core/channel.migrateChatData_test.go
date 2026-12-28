package core

import (
	"context"
	"testing"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/proto/mtproto/rpc/metadata"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/zeromicro/go-zero/core/jsonx"
	"github.com/zeromicro/go-zero/core/logx"
)

func TestBuildChatMigrationBundleOrderAndMapping(t *testing.T) {
	userIds := []int64{2002, 1001}
	rowsByUser := map[int64][]dataobject.ChatMigrationMessageDO{
		1001: {
			{UserId: 1001, UserMessageBoxId: 10, DialogMessageId: 500, SenderUserId: 1001, MessageData: `{"message":"a"}`, Pinned: true, Date2: 100},
			{UserId: 1001, UserMessageBoxId: 11, DialogMessageId: 100, SenderUserId: 2002, MessageData: "", Mentioned: false, Date2: 50},
			{UserId: 1001, UserMessageBoxId: 12, DialogMessageId: 300, SenderUserId: 1001, MessageData: `{"message":"c"}`, Date2: 200},
		},
		2002: {
			{UserId: 2002, UserMessageBoxId: 20, DialogMessageId: 100, SenderUserId: 2002, MessageData: `{"message":"b"}`, Mentioned: true, Date2: 50},
			{UserId: 2002, UserMessageBoxId: 21, DialogMessageId: 500, SenderUserId: 1001, MessageData: `{"message":"a"}`, Pinned: false, Date2: 100, Reaction: "👍"},
			{UserId: 2002, UserMessageBoxId: 22, DialogMessageId: 300, SenderUserId: 1001, MessageData: `{"message":"c"}`, Date2: 200},
		},
	}

	bundle := buildChatMigrationBundle(nil, nil, userIds, rowsByUser)
	if bundle.maxMessageId != 3 || len(bundle.messages) != 3 {
		t.Fatalf("expected 3 messages, got max=%d len=%d", bundle.maxMessageId, len(bundle.messages))
	}
	// dialog_message_id 100 -> new id 1, 300 -> 2, 500 -> 3
	if bundle.messages[0].do.Id != 1 {
		t.Fatalf("unexpected first message: %+v", bundle.messages[0].do)
	}
	var firstMsg mtproto.Message
	if err := jsonx.UnmarshalFromString(bundle.messages[0].do.MessageData, &firstMsg); err != nil {
		t.Fatalf("unmarshal first message data: %v", err)
	}
	if firstMsg.GetId() != 1 || firstMsg.GetMessage() != "b" {
		t.Fatalf("unexpected rewritten first message: id=%d message=%q", firstMsg.GetId(), firstMsg.GetMessage())
	}
	if !bundle.messages[0].do.Mentioned {
		t.Fatal("mentioned should be OR-ed across user copies")
	}
	if bundle.messages[2].do.Id != 3 || !bundle.messages[2].do.Pinned || bundle.messages[2].do.Reactions != "👍" {
		t.Fatalf("unexpected pinned message: %+v", bundle.messages[2].do)
	}
	if got := mapMigrationMessageId(1001, 10, bundle, false); got != 3 {
		t.Fatalf("expected user 1001 old 10 -> 3, got %d", got)
	}
	if got := mapMigrationMessageId(2002, 20, bundle, false); got != 1 {
		t.Fatalf("expected user 2002 old 20 -> 1, got %d", got)
	}
}

func TestBuildChatMigrationBundleRewritesMessageIdsAndReplies(t *testing.T) {
	rowsByUser := map[int64][]dataobject.ChatMigrationMessageDO{
		1001: {
			{UserId: 1001, UserMessageBoxId: 10, DialogMessageId: 100, SenderUserId: 1001, MessageData: `{"id":10,"message":"a"}`, Date2: 50},
			{UserId: 1001, UserMessageBoxId: 11, DialogMessageId: 200, SenderUserId: 1001, MessageData: `{"id":11,"message":"b","reply_to":{"reply_to_msg_id":10}}`, Date2: 100},
		},
	}
	bundle := buildChatMigrationBundle(nil, nil, []int64{1001}, rowsByUser)
	if len(bundle.messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(bundle.messages))
	}
	var replyMsg mtproto.Message
	if err := jsonx.UnmarshalFromString(bundle.messages[1].do.MessageData, &replyMsg); err != nil {
		t.Fatalf("unmarshal reply message data: %v", err)
	}
	if replyMsg.GetId() != 2 {
		t.Fatalf("expected message id 2, got %d", replyMsg.GetId())
	}
	if replyMsg.GetReplyTo() == nil || replyMsg.GetReplyTo().GetFixedReplyToMsgId() != 1 {
		t.Fatalf("expected reply to message 1, got %+v", replyMsg.GetReplyTo())
	}
}

func TestMapMigrationMessageIdNearestAndFallback(t *testing.T) {
	bundle := &chatMigrationBundle{
		maxMessageId: 5,
		userMessageIdMap: map[int64]map[int32]int32{
			1001: {10: 2, 30: 5},
		},
		userSortedOldIds: map[int64][]int32{
			1001: {10, 30},
		},
	}
	if got := mapMigrationMessageId(1001, 20, bundle, false); got != 2 {
		t.Fatalf("expected nearest old id mapping 2, got %d", got)
	}
	if got := mapMigrationMessageId(1001, 40, bundle, false); got != 5 {
		t.Fatalf("expected old id greater than max mapping 5, got %d", got)
	}
	if got := mapMigrationMessageId(1001, 1, bundle, false); got != 0 {
		t.Fatalf("expected old id before first mapping 0, got %d", got)
	}
	if got := mapMigrationMessageId(2002, 99, bundle, true); got != 5 {
		t.Fatalf("expected user without messages fallback max 5, got %d", got)
	}
	if got := mapMigrationMessageId(2002, 0, bundle, true); got != 0 {
		t.Fatalf("expected zero old id map to 0, got %d", got)
	}
}

func TestBuildChatMigrationBundleIsStableForRetries(t *testing.T) {
	rows := map[int64][]dataobject.ChatMigrationMessageDO{
		1001: {
			{UserId: 1001, UserMessageBoxId: 1, DialogMessageId: 30, SenderUserId: 1001, MessageData: `{"message":"b"}`},
			{UserId: 1001, UserMessageBoxId: 2, DialogMessageId: 10, SenderUserId: 1001, MessageData: `{"message":"a"}`},
		},
	}
	a := buildChatMigrationBundle(nil, nil, []int64{1001}, rows)
	b := buildChatMigrationBundle(nil, nil, []int64{1001}, rows)
	if a.maxMessageId != b.maxMessageId || len(a.messages) != len(b.messages) {
		t.Fatal("bundle sizes differ across retries")
	}
	for i := range a.messages {
		if a.messages[i].do.Id != b.messages[i].do.Id ||
			a.messages[i].do.MessageData != b.messages[i].do.MessageData {
			t.Fatalf("message mapping changed across retries at %d", i)
		}
	}
}

func TestRewriteMigrationMessagePeer(t *testing.T) {
	raw, err := jsonx.MarshalToString(mtproto.MakeTLMessage(&mtproto.Message{
		Id:          3,
		PeerId:      mtproto.MakePeerChat(10),
		SavedPeerId: mtproto.MakePeerChat(10),
		ReplyTo: mtproto.MakeTLMessageReplyHeader(&mtproto.MessageReplyHeader{
			ReplyToMsgId:  2,
			ReplyToPeerId: mtproto.MakePeerChat(10),
		}).To_MessageReplyHeader(),
	}).To_Message())
	if err != nil {
		t.Fatalf("marshal message: %v", err)
	}

	rewritten := rewriteMigrationMessagePeer(raw, 10, 99)
	var msg mtproto.Message
	if err = jsonx.UnmarshalFromString(rewritten, &msg); err != nil {
		t.Fatalf("unmarshal rewritten message: %v", err)
	}
	if msg.GetPeerId().GetPredicateName() != mtproto.Predicate_peerChannel || msg.GetPeerId().GetChannelId() != 99 {
		t.Fatalf("peer_id should point to channel 99, got %+v", msg.GetPeerId())
	}
	if msg.GetSavedPeerId().GetChannelId() != 99 {
		t.Fatalf("saved_peer_id should point to channel 99, got %+v", msg.GetSavedPeerId())
	}
	if msg.GetReplyTo().GetReplyToPeerId().GetChannelId() != 99 {
		t.Fatalf("reply_to_peer_id should point to channel 99, got %+v", msg.GetReplyTo().GetReplyToPeerId())
	}
}

func TestMigrationAvailableMinId(t *testing.T) {
	if got := migrationAvailableMinId(true, 7); got != 7 {
		t.Fatalf("expected hidden prehistory available_min_id 7, got %d", got)
	}
	if got := migrationAvailableMinId(false, 7); got != 0 {
		t.Fatalf("expected visible prehistory available_min_id 0, got %d", got)
	}
	if got := migrationAvailableMinId(true, 0); got != 0 {
		t.Fatalf("expected zero migration point available_min_id 0, got %d", got)
	}
}

func TestCollectChatParticipantIds(t *testing.T) {
	chat := &mtproto.MutableChat{
		Chat: &mtproto.ImmutableChat{Id: 10, Creator: 1001, Title: "test"},
		ChatParticipants: []*mtproto.ImmutableChatParticipant{
			{UserId: 1001, ParticipantType: mtproto.ChatMemberCreator, State: mtproto.ChatMemberStateNormal},
			{UserId: 2002, ParticipantType: mtproto.ChatMemberNormal, State: mtproto.ChatMemberStateNormal},
			{UserId: 2002, ParticipantType: mtproto.ChatMemberNormal, State: mtproto.ChatMemberStateLeft},
			{UserId: 3003, ParticipantType: mtproto.ChatMemberBanned, State: mtproto.ChatMemberStateKicked},
		},
	}
	ids := (&ChannelCore{}).collectChatParticipantIds(chat)
	if len(ids) != 3 || ids[0] != 1001 || ids[1] != 2002 || ids[2] != 3003 {
		t.Fatalf("unexpected participant ids: %v", ids)
	}
}

func TestChannelMigrateFromChatRejectsNonCreator(t *testing.T) {
	chat := &mtproto.MutableChat{
		Chat: &mtproto.ImmutableChat{Id: 10, Creator: 1001, Title: "test"},
		ChatParticipants: []*mtproto.ImmutableChatParticipant{
			{UserId: 1001, ParticipantType: mtproto.ChatMemberCreator, State: mtproto.ChatMemberStateNormal},
			{UserId: 2002, ParticipantType: mtproto.ChatMemberAdmin, State: mtproto.ChatMemberStateNormal},
		},
	}
	c := &ChannelCore{
		ctx:    context.Background(),
		Logger: logx.WithContext(context.Background()),
		MD:     &metadata.RpcMetadata{UserId: 2002},
	}
	_, err := c.ChannelMigrateFromChat(&channelpb.TLChannelMigrateFromChat{
		ChatId:    10,
		CreatorId: 2002,
		Chat:      chat,
	})
	if err != mtproto.ErrChatAdminRequired {
		t.Fatalf("expected chat admin required, got %v", err)
	}
}
