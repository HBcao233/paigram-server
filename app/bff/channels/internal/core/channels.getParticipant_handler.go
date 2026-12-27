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

// ChannelsGetParticipant
// channels.getParticipant#a0ab6cc6 channel:InputChannel participant:InputPeer = channels.ChannelParticipant;
func (c *ChannelsCore) ChannelsGetParticipant(in *mtproto.TLChannelsGetParticipant) (*mtproto.Channels_ChannelParticipant, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}
	userId, err := inputPeerUserId(selfId, in.GetParticipant())
	if err != nil {
		return nil, err
	}

	m, err := c.loadAndValidateChannel(channelId, accessHash, selfId, true, userId)
	if err != nil {
		return nil, err
	}

	participant, err := c.svcCtx.Dao.ChannelClient.ChannelGetParticipant(c.ctx, &channelpb.TLChannelGetParticipant{
		ChannelId:  channelId,
		UserId:     userId,
		SelfUserId: selfId,
	})
	if err != nil {
		c.Logger.Errorf("channels.getParticipant - error: %v", err)
		return nil, err
	}

	users := c.getUsers(selfId, selfId, userId)
	chats := []*mtproto.Chat{}
	if chat := m.ToUnsafeChannel(selfId); chat != nil {
		chats = append(chats, chat)
	}

	rValue := mtproto.MakeTLChannelsChannelParticipant(&mtproto.Channels_ChannelParticipant{
		Participant: participant,
		Chats:       chats,
		Users:       users,
	}).To_Channels_ChannelParticipant()

	return rValue, nil
}
