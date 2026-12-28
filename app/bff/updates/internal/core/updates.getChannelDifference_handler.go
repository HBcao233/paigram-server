// Copyright 2022 Teamgram Authors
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
//

package core

import (
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/updates/updates"
)

// UpdatesGetChannelDifference
// updates.getChannelDifference#3173d78 flags:# force:flags.0?true channel:InputChannel filter:ChannelMessagesFilter pts:int limit:int = updates.ChannelDifference;
func (c *UpdatesCore) UpdatesGetChannelDifference(in *mtproto.TLUpdatesGetChannelDifference) (*mtproto.Updates_ChannelDifference, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}

	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}

	m, err := c.loadMutableChannel(channelId, selfId)
	if err != nil {
		c.Logger.Errorf("updates.getChannelDifference - load channel %d error: %v", channelId, err)
		return nil, err
	}
	if err = validateChannelAccess(m, channelId, accessHash, selfId, true); err != nil {
		return nil, err
	}

	limit := in.GetLimit()
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	diff, err := c.svcCtx.Dao.UpdatesClient.UpdatesGetChannelDifferenceV2(c.ctx, &updates.TLUpdatesGetChannelDifferenceV2{
		AuthKeyId: c.MD.PermAuthKeyId,
		UserId:    selfId,
		ChannelId: channelId,
		Pts:       in.GetPts(),
		Limit:     limit,
	})
	if err != nil {
		c.Logger.Errorf("updates.getChannelDifference - biz error: %v", err)
		return nil, err
	}

	channelChat := m.ToUnsafeChannel(selfId)
	if diff.GetPredicateName() == updates.Predicate_channelDifferenceEmpty {
		return buildChannelDifferenceResponse(diff, channelChat, nil, nil, nil, nil), nil
	}

	var (
		tooLongDialog   *mtproto.Dialog
		tooLongMessages []*mtproto.Message
	)
	if diff.GetPredicateName() == updates.Predicate_channelDifferenceTooLong {
		tooLongDialog, tooLongMessages = c.loadChannelDifferenceTooLong(selfId, channelId, diff.GetPts(), channelChat)
		fixChannelMessageOut(tooLongMessages, selfId)
	} else {
		diff.NewMessages = applyChannelDifferenceFilter(in.GetFilter(), diff.GetNewMessages())
		fixChannelMessageOut(diff.NewMessages, selfId)
	}

	idHelper := mtproto.NewIDListHelper(selfId)
	idHelper.PickByMessages(diff.GetNewMessages()...)
	idHelper.PickByMessages(tooLongMessages...)
	idHelper.PickByUpdates(diff.GetOtherUpdates()...)
	collectChannelParticipantUserIds(idHelper, diff.GetOtherUpdates())

	channelIds := append([]int64{channelId}, idHelper.ChannelIdList...)
	chats := c.getChats(selfId, idHelper.ChatIdList, channelIds)
	if channelChat != nil {
		found := false
		for _, chat := range chats {
			if chat != nil && chat.GetId() == channelChat.GetId() {
				found = true
				break
			}
		}
		if !found {
			chats = append(chats, channelChat)
		}
	}
	users := c.getUsers(selfId, idHelper.UserIdList...)

	return buildChannelDifferenceResponse(diff, channelChat, tooLongDialog, tooLongMessages, users, chats), nil
}
