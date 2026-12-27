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

// ChannelsEditPhoto
// channels.editPhoto#f12e57c9 channel:InputChannel photo:InputChatPhoto = Updates;
func (c *ChannelsCore) ChannelsEditPhoto(in *mtproto.TLChannelsEditPhoto) (*mtproto.Updates, error) {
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
	if !m.CanChangeInfo(selfId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	photo, err := c.resolveInputChatPhoto(in.GetPhoto())
	if err != nil {
		c.Logger.Errorf("channels.editPhoto - resolve photo error: %v", err)
		return nil, err
	}

	updated, err := c.svcCtx.Dao.ChannelClient.ChannelEditPhoto(c.ctx, &channelpb.TLChannelEditPhoto{
		ChannelId:  channelId,
		OperatorId: selfId,
		Photo:      photo,
	})
	if err != nil {
		c.Logger.Errorf("channels.editPhoto - error: %v", err)
		return nil, err
	}

	return c.makeChannelUpdates(updated, selfId, selfId, nil), nil
}
