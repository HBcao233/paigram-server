// Copyright 2026 Teamgram Authors
//  All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// Author: teamgramio (teamgram.io@gmail.com)

package core

import (
	"testing"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestParseInputChannel(t *testing.T) {
	input := mtproto.MakeTLInputChannel(&mtproto.InputChannel{
		ChannelId:  100,
		AccessHash: 200,
	}).To_InputChannel()
	id, hash, err := parseInputChannel(input)
	if err != nil || id != 100 || hash != 200 {
		t.Fatalf("unexpected parse result: id=%d hash=%d err=%v", id, hash, err)
	}

	if _, _, err = parseInputChannel(nil); err != mtproto.ErrChannelInvalid {
		t.Fatalf("expected channel invalid for nil input, got %v", err)
	}
}

func TestMapParticipantsFilter(t *testing.T) {
	participantType, q, err := mapParticipantsFilter(mtproto.MakeTLChannelParticipantsAdmins(nil).To_ChannelParticipantsFilter())
	if err != nil || participantType != channelpb.ChannelParticipantFilterAdmins || q != "" {
		t.Fatalf("unexpected admins filter: type=%d q=%q err=%v", participantType, q, err)
	}

	participantType, q, err = mapParticipantsFilter(mtproto.MakeTLChannelParticipantsSearch(&mtproto.ChannelParticipantsFilter{
		Q_STRING: "alice",
	}).To_ChannelParticipantsFilter())
	if err != nil || participantType != 0 || q != "alice" {
		t.Fatalf("unexpected search filter: type=%d q=%q err=%v", participantType, q, err)
	}

	participantType, _, err = mapParticipantsFilter(mtproto.MakeTLChannelParticipantsBots(nil).To_ChannelParticipantsFilter())
	if err != nil || participantType != channelpb.ChannelParticipantFilterBots {
		t.Fatalf("unexpected bots filter: type=%d err=%v", participantType, err)
	}

	participantType, _, err = mapParticipantsFilter(mtproto.MakeTLChannelParticipantsKicked(nil).To_ChannelParticipantsFilter())
	if err != nil || participantType != mtproto.ChatMemberBanned {
		t.Fatalf("unexpected kicked filter: type=%d err=%v", participantType, err)
	}
}

func TestValidateChannelAccess(t *testing.T) {
	creator := mtproto.MakeTLChannelParticipantCreator(&mtproto.ChannelParticipant{
		UserId:      1001,
		AdminRights: mtproto.MakeDefaultChatAdminRights(),
	}).To_ChannelParticipant()
	m := &channelpb.MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:                      10,
			Megagroup:               true,
			AccessHash_FLAGINT64:    wrapperspb.Int64(123),
			ParticipantsCount_INT32: 1,
		}).To_Chat(),
		ChannelParticipants: []*mtproto.ChannelParticipant{creator},
	}

	c := &ChannelsCore{}
	if err := c.validateChannelAccess(m, 10, 123, 1001, true); err != nil {
		t.Fatalf("expected valid access, got %v", err)
	}
	if err := c.validateChannelAccess(m, 10, 456, 1001, true); err != mtproto.ErrChannelInvalid {
		t.Fatalf("expected channel invalid for access hash mismatch, got %v", err)
	}
	if err := c.validateChannelAccess(m, 10, 0, 1001, true); err != mtproto.ErrChannelInvalid {
		t.Fatalf("expected channel invalid for zero access hash, got %v", err)
	}
	if err := c.validateChannelAccess(m, 10, 123, 2002, true); err != mtproto.ErrChannelPrivate {
		t.Fatalf("expected channel private for non participant, got %v", err)
	}
}

func TestChannelUpdateListIncludesParticipantUpdate(t *testing.T) {
	participant := mtproto.MakeTLChannelParticipant(&mtproto.ChannelParticipant{
		UserId: 2002,
	}).To_ChannelParticipant()
	m := &channelpb.MutableChannel{
		Channel: mtproto.MakeTLChannel(&mtproto.Chat{
			Id:        10,
			Megagroup: true,
		}).To_Chat(),
		ChannelParticipants: []*mtproto.ChannelParticipant{participant},
	}
	updates := (&ChannelsCore{}).channelUpdateList(m, 1001, []int64{2002, 2002})
	if len(updates) != 2 {
		t.Fatalf("expected updateChannel + one participant update, got %d", len(updates))
	}
	if updates[0].GetPredicateName() != mtproto.Predicate_updateChannel || updates[0].GetChannelId() != 10 {
		t.Fatalf("unexpected channel update: %+v", updates[0])
	}
	if updates[1].GetPredicateName() != mtproto.Predicate_updateChannelParticipant ||
		updates[1].GetChannelId() != 10 || updates[1].GetUserId() != 2002 || updates[1].GetActorId() != 1001 {
		t.Fatalf("unexpected participant update: %+v", updates[1])
	}
}

func TestInputPeerUserId(t *testing.T) {
	userId, err := inputPeerUserId(10, mtproto.MakeTLInputPeerUser(&mtproto.InputPeer{UserId: 20}).To_InputPeer())
	if err != nil || userId != 20 {
		t.Fatalf("unexpected user peer result: %d, %v", userId, err)
	}
	userId, err = inputPeerUserId(10, mtproto.MakeTLInputPeerSelf(nil).To_InputPeer())
	if err != nil || userId != 10 {
		t.Fatalf("unexpected self peer result: %d, %v", userId, err)
	}
	if _, err = inputPeerUserId(10, mtproto.MakeTLInputPeerChat(&mtproto.InputPeer{ChatId: 1}).To_InputPeer()); err != mtproto.ErrPeerIdInvalid {
		t.Fatalf("expected peer invalid for chat peer, got %v", err)
	}
}
