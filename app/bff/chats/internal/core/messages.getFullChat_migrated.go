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

func (c *ChatsCore) getMigratedChannelFull(channelId int64) (*mtproto.Messages_ChatFull, error) {
	m, err := c.svcCtx.Dao.ChannelClient.ChannelGetFullChannel(c.ctx, &channelpb.TLChannelGetFullChannel{
		ChannelId:  channelId,
		SelfUserId: c.MD.UserId,
	})
	if err != nil {
		c.Logger.Errorf("messages.getFullChat - get migrated channel %d error: %v", channelId, err)
		return nil, err
	}
	if m == nil || !m.IsParticipant(c.MD.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}

	full := m.ToChannelFull(c.MD.UserId)
	if settings, _ := c.svcCtx.Dao.UserClient.UserGetNotifySettings(c.ctx, &userpb.TLUserGetNotifySettings{
		UserId:   c.MD.UserId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   channelId,
	}); settings != nil {
		full.NotifySettings = settings
	}

	idList := make([]int64, 0, 1+len(m.ChannelParticipantsIDs()))
	idList = append(idList, c.MD.UserId)
	idList = append(idList, m.ChannelParticipantsIDs()...)

	users := []*mtproto.User{}
	if mUsers, err2 := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
		Id: idList,
	}); err2 == nil && mUsers != nil {
		users = mUsers.GetUserListByIdList(c.MD.UserId, idList...)
	}

	chats := []*mtproto.Chat{}
	if chat := m.ToUnsafeChannel(c.MD.UserId); chat != nil {
		chats = append(chats, chat)
	}

	return mtproto.MakeTLMessagesChatFull(&mtproto.Messages_ChatFull{
		FullChat: full,
		Chats:    chats,
		Users:    users,
	}).To_Messages_ChatFull(), nil
}
