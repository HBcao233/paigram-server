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

// ChannelsCreateChannel
// channels.createChannel#91006707 flags:# broadcast:flags.0?true megagroup:flags.1?true for_import:flags.2?true forum:flags.3?true title:string about:string geo_point:flags.4?InputGeoPoint address:flags.5?string ttl_period:flags.6?int = Updates;
func (c *ChannelsCore) ChannelsCreateChannel(in *mtproto.TLChannelsCreateChannel) (*mtproto.Updates, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	if in.GetTitle() == "" {
		return nil, mtproto.ErrChatTitleEmpty
	}
	if in.GetBroadcast() && in.GetMegagroup() {
		return nil, mtproto.ErrInputRequestInvalid
	}

	var ttlPeriod int32
	if in.GetTtlPeriod() != nil {
		ttlPeriod = in.GetTtlPeriod().GetValue()
		if ttlPeriod < 0 {
			return nil, mtproto.ErrInputRequestInvalid
		}
	}

	m, err := c.svcCtx.Dao.ChannelClient.ChannelCreateChannel(c.ctx, &channelpb.TLChannelCreateChannel{
		CreatorId: selfId,
		Title:     in.GetTitle(),
		About:     in.GetAbout(),
		Megagroup: in.GetMegagroup(),
		Broadcast: in.GetBroadcast(),
		TtlPeriod: ttlPeriod,
	})
	if err != nil {
		c.Logger.Errorf("channels.createChannel - error: %v", err)
		return nil, err
	}

	c.ensureChannelDialog(selfId, m.Id())
	return c.makeChannelUpdates(m, selfId, selfId, []int64{selfId}), nil
}
