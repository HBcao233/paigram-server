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

func (c *ChannelsCore) inviteToChannel(
	inputChannel *mtproto.InputChannel,
	users []*mtproto.InputUser) (*mtproto.Updates, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	channelId, accessHash, err := parseInputChannel(inputChannel)
	if err != nil {
		return nil, err
	}

	userIds := make([]int64, 0, len(users))
	seen := make(map[int64]struct{}, len(users))
	for _, user := range users {
		userId, err2 := inputUserId(selfId, user)
		if err2 != nil {
			return nil, err2
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		userIds = append(userIds, userId)
	}
	if len(userIds) == 0 {
		return nil, mtproto.ErrUsersTooFew
	}

	checkIds := append([]int64{selfId}, userIds...)
	if mUsers, err2 := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
		Id: checkIds,
	}); err2 != nil || mUsers == nil {
		c.Logger.Errorf("channels.inviteToChannel - get users error: %v", err2)
		return nil, mtproto.ErrUserIdInvalid
	} else {
		for _, userId := range userIds {
			if _, ok := mUsers.GetImmutableUser(userId); !ok {
				return nil, mtproto.ErrUserIdInvalid
			}
		}
	}

	if _, err = c.loadAndValidateChannel(channelId, accessHash, selfId, true, userIds...); err != nil {
		return nil, err
	}

	m, err := c.svcCtx.Dao.ChannelClient.ChannelInviteToChannel(c.ctx, &channelpb.TLChannelInviteToChannel{
		ChannelId:  channelId,
		OperatorId: selfId,
		UserIdList: userIds,
	})
	if err != nil {
		c.Logger.Errorf("channels.inviteToChannel - error: %v", err)
		return nil, err
	}

	for _, userId := range userIds {
		c.ensureChannelDialog(userId, channelId)
	}
	return c.makeChannelUpdates(m, selfId, selfId, userIds), nil
}

// ChannelsInviteToChannelC9E33D54
// channels.inviteToChannel#c9e33d54 channel:InputChannel users:Vector<InputUser> = messages.InvitedUsers;
func (c *ChannelsCore) ChannelsInviteToChannelC9E33D54(in *mtproto.TLChannelsInviteToChannelC9E33D54) (*mtproto.Messages_InvitedUsers, error) {
	updates, err := c.inviteToChannel(in.GetChannel(), in.GetUsers())
	if err != nil {
		return nil, err
	}

	rValue := mtproto.MakeTLMessagesInvitedUsers(&mtproto.Messages_InvitedUsers{
		Updates:         updates,
		MissingInvitees: []*mtproto.MissingInvitee{},
	}).To_Messages_InvitedUsers()

	return rValue, nil
}

// ChannelsInviteToChannel199F3A6C
// channels.inviteToChannel#199f3a6c channel:InputChannel users:Vector<InputUser> = Updates;
func (c *ChannelsCore) ChannelsInviteToChannel199F3A6C(in *mtproto.TLChannelsInviteToChannel199F3A6C) (*mtproto.Updates, error) {
	return c.inviteToChannel(in.GetChannel(), in.GetUsers())
}
