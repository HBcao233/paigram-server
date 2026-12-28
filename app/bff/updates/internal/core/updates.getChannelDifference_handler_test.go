package core

import (
	"testing"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/updates/updates"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func testMutableChannel() *channelpb.MutableChannel {
	creator := mtproto.MakeTLChannelParticipantCreator(&mtproto.ChannelParticipant{
		UserId:      1001,
		AdminRights: mtproto.MakeDefaultChatAdminRights(),
	}).To_ChannelParticipant()
	member := mtproto.MakeTLChannelParticipant(&mtproto.ChannelParticipant{
		UserId: 1002,
	}).To_ChannelParticipant()
	return &channelpb.MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:                      10,
			Megagroup:               true,
			AccessHash_FLAGINT64:    wrapperspb.Int64(123),
			ParticipantsCount_INT32: 2,
		}).To_Chat(),
		ChannelParticipants: []*mtproto.ChannelParticipant{creator, member},
	}
}

func TestValidateChannelAccess(t *testing.T) {
	m := testMutableChannel()
	if err := validateChannelAccess(m, 10, 123, 1001, true); err != nil {
		t.Fatalf("expected valid access, got %v", err)
	}
	if err := validateChannelAccess(m, 10, 456, 1001, true); err != mtproto.ErrChannelInvalid {
		t.Fatalf("expected channel invalid for access hash mismatch, got %v", err)
	}
	if err := validateChannelAccess(m, 10, 123, 2002, true); err != mtproto.ErrChannelPrivate {
		t.Fatalf("expected channel private for non participant, got %v", err)
	}
	deactivated := testMutableChannel()
	deactivated.Channel.Deactivated = true
	if err := validateChannelAccess(deactivated, 10, 123, 1001, true); err != mtproto.ErrChannelInvalid {
		t.Fatalf("expected channel invalid for deactivated channel, got %v", err)
	}
}

func TestParseInputChannel(t *testing.T) {
	id, hash, err := parseInputChannel(mtproto.MakeTLInputChannel(&mtproto.InputChannel{
		ChannelId:  10,
		AccessHash: 123,
	}).To_InputChannel())
	if err != nil || id != 10 || hash != 123 {
		t.Fatalf("unexpected parse result: id=%d hash=%d err=%v", id, hash, err)
	}
	if _, _, err = parseInputChannel(mtproto.MakeTLInputChannelEmpty(nil).To_InputChannel()); err != mtproto.ErrChannelInvalid {
		t.Fatalf("expected channel invalid for empty input, got %v", err)
	}
}

func TestApplyChannelDifferenceFilter(t *testing.T) {
	msgs := []*mtproto.Message{
		mtproto.MakeTLMessage(&mtproto.Message{Id: 1}).To_Message(),
		mtproto.MakeTLMessage(&mtproto.Message{Id: 5}).To_Message(),
		mtproto.MakeTLMessage(&mtproto.Message{Id: 9}).To_Message(),
	}

	emptyFilter := mtproto.MakeTLChannelMessagesFilterEmpty(nil).To_ChannelMessagesFilter()
	if got := applyChannelDifferenceFilter(emptyFilter, msgs); len(got) != 3 {
		t.Fatalf("empty filter should keep messages, got %d", len(got))
	}

	excludeFilter := mtproto.MakeTLChannelMessagesFilter(&mtproto.ChannelMessagesFilter{
		ExcludeNewMessages: true,
	}).To_ChannelMessagesFilter()
	if got := applyChannelDifferenceFilter(excludeFilter, msgs); len(got) != 0 {
		t.Fatalf("excludeNewMessages should drop new messages, got %d", len(got))
	}

	rangeFilter := mtproto.MakeTLChannelMessagesFilter(&mtproto.ChannelMessagesFilter{
		ExcludeNewMessages: false,
		Ranges: []*mtproto.MessageRange{
			mtproto.MakeTLMessageRange(&mtproto.MessageRange{MinId: 4, MaxId: 6}).To_MessageRange(),
		},
	}).To_ChannelMessagesFilter()
	got := applyChannelDifferenceFilter(rangeFilter, msgs)
	if len(got) != 1 || got[0].GetId() != 5 {
		t.Fatalf("unexpected range filter result: %+v", got)
	}
}

func TestBuildChannelDifferenceResponseVariants(t *testing.T) {
	channelChat := testMutableChannel().ToUnsafeChannel(1001)
	users := []*mtproto.User{mtproto.MakeTLUser(&mtproto.User{Id: 1001}).To_User()}
	chats := []*mtproto.Chat{channelChat}

	empty := buildChannelDifferenceResponse(updates.MakeChannelDifferenceEmpty(3), channelChat, users, chats)
	if empty.GetPredicateName() != mtproto.Predicate_updates_channelDifferenceEmpty || empty.GetPts() != 3 {
		t.Fatalf("unexpected empty response: %+v", empty)
	}

	tooLong := buildChannelDifferenceResponse(updates.MakeChannelDifferenceTooLong(8), channelChat, users, chats)
	if tooLong.GetPredicateName() != mtproto.Predicate_updates_channelDifferenceTooLong || !tooLong.GetFinal() {
		t.Fatalf("unexpected tooLong response: %+v", tooLong)
	}
	if tooLong.GetDialog() == nil || tooLong.GetDialog().GetPeer().GetChannelId() != 10 {
		t.Fatalf("tooLong should include channel dialog: %+v", tooLong.GetDialog())
	}
	if tooLong.GetDialog().GetPts().GetValue() != 8 {
		t.Fatalf("tooLong dialog should carry current pts, got %v", tooLong.GetDialog().GetPts())
	}

	msg := mtproto.MakeTLMessage(&mtproto.Message{Id: 11}).To_Message()
	slice := buildChannelDifferenceResponse(
		updates.MakeChannelDifferenceSlice(5, []*mtproto.Message{msg}, []*mtproto.Update{}),
		channelChat, users, chats)
	if slice.GetPredicateName() != mtproto.Predicate_updates_channelDifference || slice.GetFinal() {
		t.Fatalf("non-final slice should map to non-final difference: %+v", slice)
	}
	if len(slice.GetNewMessages()) != 1 || slice.GetNewMessages()[0].GetId() != 11 {
		t.Fatalf("unexpected slice messages: %+v", slice.GetNewMessages())
	}

	finalDiff := buildChannelDifferenceResponse(
		updates.MakeChannelDifference(6, []*mtproto.Message{msg}, []*mtproto.Update{}),
		channelChat, users, chats)
	if !finalDiff.GetFinal() || finalDiff.GetPts() != 6 {
		t.Fatalf("unexpected final difference: %+v", finalDiff)
	}
}
