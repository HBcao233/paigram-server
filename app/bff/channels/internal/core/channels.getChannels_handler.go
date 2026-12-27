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

// ChannelsGetChannels
// channels.getChannels#a7f6bbb id:Vector<InputChannel> = messages.Chats;
func (c *ChannelsCore) ChannelsGetChannels(in *mtproto.TLChannelsGetChannels) (*mtproto.Messages_Chats, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	idList := make([]int64, 0, len(in.GetId()))
	accessHashMap := make(map[int64]int64, len(in.GetId()))
	for _, inputChannel := range in.GetId() {
		channelId, accessHash, err := parseInputChannel(inputChannel)
		if err != nil {
			continue
		}
		if _, ok := accessHashMap[channelId]; ok {
			continue
		}
		accessHashMap[channelId] = accessHash
		idList = append(idList, channelId)
	}

	chats := make([]*mtproto.Chat, 0, len(idList))
	if len(idList) > 0 {
		channelList, err := c.svcCtx.Dao.ChannelClient.ChannelGetChannelListByIdList(c.ctx, &channelpb.TLChannelGetChannelListByIdList{
			SelfUserId: selfId,
			IdList:     idList,
		})
		if err != nil {
			c.Logger.Errorf("channels.getChannels - error: %v", err)
			return nil, err
		}
		if channelList != nil {
			for _, m := range channelList.Datas {
				if m == nil {
					continue
				}
				if err = c.validateChannelAccess(m, m.Id(), accessHashMap[m.Id()], selfId, false); err != nil {
					continue
				}
				if chat := m.ToUnsafeChannel(selfId); chat != nil {
					chats = append(chats, chat)
				}
			}
		}
	}

	rValue := mtproto.MakeTLMessagesChats(&mtproto.Messages_Chats{
		Chats: chats,
	}).To_Messages_Chats()

	return rValue, nil
}
