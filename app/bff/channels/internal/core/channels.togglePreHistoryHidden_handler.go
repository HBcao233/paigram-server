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

// ChannelsTogglePreHistoryHidden
// channels.togglePreHistoryHidden#eabbb94c channel:InputChannel enabled:Bool = Updates;
func (c *ChannelsCore) ChannelsTogglePreHistoryHidden(in *mtproto.TLChannelsTogglePreHistoryHidden) (*mtproto.Updates, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}
	if _, err = c.loadAndValidateChannel(channelId, accessHash, selfId, true); err != nil {
		return nil, err
	}

	m, err := c.svcCtx.Dao.ChannelClient.ChannelTogglePreHistoryHidden(c.ctx, &channelpb.TLChannelTogglePreHistoryHidden{
		ChannelId:  channelId,
		OperatorId: selfId,
		Enabled:    mtproto.FromBool(in.GetEnabled()),
	})
	if err != nil {
		c.Logger.Errorf("channels.togglePreHistoryHidden - error: %v", err)
		return nil, err
	}

	return c.makeChannelUpdates(m, selfId, selfId, nil), nil
}
