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

func (c *ChannelsCore) joinChannel(inputChannel *mtproto.InputChannel) (*mtproto.Updates, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	channelId, accessHash, err := parseInputChannel(inputChannel)
	if err != nil {
		return nil, err
	}
	if _, err = c.loadAndValidateChannel(channelId, accessHash, selfId, false); err != nil {
		return nil, err
	}

	m, err := c.svcCtx.Dao.ChannelClient.ChannelJoinChannel(c.ctx, &channelpb.TLChannelJoinChannel{
		ChannelId: channelId,
		UserId:    selfId,
	})
	if err != nil {
		c.Logger.Errorf("channels.joinChannel - error: %v", err)
		return nil, err
	}

	c.ensureChannelDialog(selfId, m.Id())
	return c.makeChannelUpdates(m, selfId, selfId, []int64{selfId}), nil
}

// ChannelsJoinChannel24B524C5
// channels.joinChannel#24b524c5 channel:InputChannel = Updates;
func (c *ChannelsCore) ChannelsJoinChannel24B524C5(in *mtproto.TLChannelsJoinChannel24B524C5) (*mtproto.Updates, error) {
	return c.joinChannel(in.GetChannel())
}

// ChannelsJoinChannel7F6A1E22
// channels.joinChannel#7f6a1e22 channel:InputChannel = messages.ChatInviteJoinResult;
func (c *ChannelsCore) ChannelsJoinChannel7F6A1E22(in *mtproto.TLChannelsJoinChannel7F6A1E22) (*mtproto.Messages_ChatInviteJoinResult, error) {
	updates, err := c.joinChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}

	rValue := mtproto.MakeTLMessagesChatInviteJoinResultOk(&mtproto.Messages_ChatInviteJoinResult{
		Updates: updates,
	}).To_Messages_ChatInviteJoinResult()

	return rValue, nil
}
