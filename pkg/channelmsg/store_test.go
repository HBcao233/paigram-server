package channelmsg

import (
	"testing"

	"github.com/teamgram/proto/mtproto"
)

func TestMakeMessageBoxForChannel(t *testing.T) {
	msg := mtproto.MakeTLMessage(&mtproto.Message{
		Id:      7,
		PeerId:  mtproto.MakePeerChannel(99),
		FromId:  mtproto.MakePeerUser(1001),
		Message: "hello",
		Date:    1700000000,
	}).To_Message()
	data := MarshalMessage(msg)
	do := &MessageDO{
		ChannelId:    99,
		Id:           7,
		Pts:          12,
		SenderUserId: 1001,
		MessageData:  data,
		Date2:        1700000000,
	}
	box := MakeMessageBox(1001, do)
	if box.GetPeerType() != mtproto.PEER_CHANNEL || box.GetPeerId() != 99 {
		t.Fatalf("unexpected peer: %+v", box)
	}
	if box.GetMessageId() != 7 || box.GetSenderUserId() != 1001 || box.GetPts() != 12 {
		t.Fatalf("unexpected box fields: %+v", box)
	}
	m := box.ToMessage(1001)
	if !m.GetOut() {
		t.Fatal("sender's own channel message should be out=true")
	}
	if m.GetPeerId().GetChannelId() != 99 {
		t.Fatalf("message peer_id should point to channel 99, got %+v", m.GetPeerId())
	}
	if other := box.ToMessage(1002); other.GetOut() {
		t.Fatal("other user's channel message should be out=false")
	}
}

func TestNormalizeMessageAndMention(t *testing.T) {
	msg := mtproto.MakeTLMessage(&mtproto.Message{
		Message: "hi",
		Entities: []*mtproto.MessageEntity{
			mtproto.MakeTLMessageEntityMention(&mtproto.MessageEntity{
				Offset: 0,
				Length: 3,
			}).To_MessageEntity(),
		},
	}).To_Message()
	msg = NormalizeMessage(msg, 99, 1001)
	if msg.GetPeerId().GetChannelId() != 99 {
		t.Fatalf("unexpected peer: %+v", msg.GetPeerId())
	}
	if msg.GetFromId().GetUserId() != 1001 {
		t.Fatalf("unexpected from_id: %+v", msg.GetFromId())
	}
	if !HasAnyMention(msg) {
		t.Fatal("message with mention entity should be detected as mention")
	}
}

func TestMessageMentionsUserWithResolvedUsernameMention(t *testing.T) {
	msg := mtproto.MakeTLMessage(&mtproto.Message{
		Message: "hi @alice",
		Entities: []*mtproto.MessageEntity{
			mtproto.MakeTLMessageEntityMention(&mtproto.MessageEntity{
				Offset:       3,
				Length:       6,
				UserId_INT64: 1001,
			}).To_MessageEntity(),
		},
	}).To_Message()
	if !MessageMentionsUser(msg, 1001) {
		t.Fatal("resolved messageEntityMention should match its user id")
	}
	if MessageMentionsUser(msg, 1002) {
		t.Fatal("other user should not match")
	}
}
