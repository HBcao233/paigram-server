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
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func mapParticipantsFilter(filter *mtproto.ChannelParticipantsFilter) (int32, string, error) {
	participantType := int32(0)
	q := ""
	if filter == nil {
		return participantType, q, nil
	}

	q = filter.GetQ_STRING()
	if q == "" && filter.GetQ_FLAGSTRING() != nil {
		q = filter.GetQ_FLAGSTRING().GetValue()
	}

	switch filter.GetPredicateName() {
	case "", mtproto.Predicate_channelParticipantsRecent:
	case mtproto.Predicate_channelParticipantsAdmins:
		participantType = channelpb.ChannelParticipantFilterAdmins
	case mtproto.Predicate_channelParticipantsKicked, mtproto.Predicate_channelParticipantsBanned:
		participantType = mtproto.ChatMemberBanned
	case mtproto.Predicate_channelParticipantsBots:
		participantType = channelpb.ChannelParticipantFilterBots
	case mtproto.Predicate_channelParticipantsSearch,
		mtproto.Predicate_channelParticipantsContacts,
		mtproto.Predicate_channelParticipantsMentions:
	default:
		return 0, "", mtproto.ErrInputRequestInvalid
	}
	return participantType, q, nil
}

// ChannelsGetParticipants
// channels.getParticipants#77ced9d0 channel:InputChannel filter:ChannelParticipantsFilter offset:int limit:int hash:long = channels.ChannelParticipants;
func (c *ChannelsCore) ChannelsGetParticipants(in *mtproto.TLChannelsGetParticipants) (*mtproto.Channels_ChannelParticipants, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}
	m, err := c.loadAndValidateChannel(channelId, accessHash, selfId, true)
	if err != nil {
		return nil, err
	}

	participantType, q, err := mapParticipantsFilter(in.GetFilter())
	if err != nil {
		return nil, err
	}

	res, err := c.svcCtx.Dao.ChannelClient.ChannelGetParticipants(c.ctx, &channelpb.TLChannelGetParticipants{
		ChannelId:       channelId,
		SelfUserId:      selfId,
		Offset:          in.GetOffset(),
		Limit:           in.GetLimit(),
		Q:               q,
		ParticipantType: participantType,
	})
	if err != nil {
		c.Logger.Errorf("channels.getParticipants - error: %v", err)
		return nil, err
	}
	if res == nil {
		res = &channelpb.ChannelParticipants{}
	}

	userIds := make([]int64, 0, 1+len(res.Participants))
	userIds = append(userIds, selfId)
	for _, p := range res.Participants {
		if userId := channelParticipantUserId(p); userId > 0 {
			userIds = append(userIds, userId)
		}
	}
	users := c.getUsers(selfId, userIds...)
	chats := []*mtproto.Chat{}
	if chat := m.ToUnsafeChannel(selfId); chat != nil {
		chats = append(chats, chat)
	}

	rValue := mtproto.MakeTLChannelsChannelParticipants(&mtproto.Channels_ChannelParticipants{
		Count:        res.Count,
		Participants: res.Participants,
		Chats:        chats,
		Users:        users,
	}).To_Channels_ChannelParticipants()

	return rValue, nil
}
