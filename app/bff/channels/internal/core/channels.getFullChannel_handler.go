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
	userpb "github.com/teamgram/teamgram-server/app/service/biz/user/user"
)

// ChannelsGetFullChannel
// channels.getFullChannel#5b17a1a1 channel:InputChannel = messages.ChatFull;
func (c *ChannelsCore) ChannelsGetFullChannel(in *mtproto.TLChannelsGetFullChannel) (*mtproto.Messages_ChatFull, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}

	m, err := c.svcCtx.Dao.ChannelClient.ChannelGetFullChannel(c.ctx, &channelpb.TLChannelGetFullChannel{
		ChannelId:  channelId,
		SelfUserId: selfId,
	})
	if err != nil {
		c.Logger.Errorf("channels.getFullChannel - get channel %d error: %v", channelId, err)
		return nil, err
	}
	if err = c.validateChannelAccess(m, channelId, accessHash, selfId, true); err != nil {
		return nil, err
	}

	full := m.ToChannelFull(selfId)
	if settings, _ := c.svcCtx.Dao.UserClient.UserGetNotifySettings(c.ctx, &userpb.TLUserGetNotifySettings{
		UserId:   selfId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   channelId,
	}); settings != nil {
		full.NotifySettings = settings
	}

	userIds := append([]int64{selfId}, m.ChannelParticipantsIDs()...)
	users := c.getUsers(selfId, userIds...)
	chats := []*mtproto.Chat{}
	if chat := m.ToUnsafeChannel(selfId); chat != nil {
		chats = append(chats, chat)
	}

	rValue := mtproto.MakeTLMessagesChatFull(&mtproto.Messages_ChatFull{
		FullChat: full,
		Chats:    chats,
		Users:    users,
	}).To_Messages_ChatFull()

	return rValue, nil
}
