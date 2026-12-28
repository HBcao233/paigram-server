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
	"sort"

	"github.com/teamgram/proto/mtproto"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
	"github.com/teamgram/teamgram-server/app/service/biz/message/message"
	userpb "github.com/teamgram/teamgram-server/app/service/biz/user/user"
)

// MessagesGetSearchResultsCalendar
// messages.getSearchResultsCalendar#49f0bde9 peer:InputPeer filter:MessagesFilter offset_id:int offset_date:int = messages.SearchResultsCalendar;
func (c *MessagesCore) MessagesGetSearchResultsCalendar(in *mtproto.TLMessagesGetSearchResultsCalendar) (*mtproto.Messages_SearchResultsCalendar, error) {
	peer := mtproto.FromInputPeer2(c.MD.UserId, in.GetPeer())
	if peer.IsChannel() {
		if _, err := c.loadParticipantChannel(peer.PeerId); err != nil {
			return nil, err
		}
		var boxes []*mtproto.MessageBox
		offsetId := in.GetOffsetId()
		inexact := false
		for page := 0; page < 100; page++ {
			pageBoxes := c.getChannelSearchBoxes(peer.PeerId, in.GetFilter(), offsetId, 100)
			if len(pageBoxes) == 0 {
				break
			}
			boxes = append(boxes, pageBoxes...)
			minId := int32(0)
			for _, box := range pageBoxes {
				if box != nil && box.MessageId > 0 && (minId == 0 || box.MessageId < minId) {
					minId = box.MessageId
				}
			}
			if minId <= 1 {
				break
			}
			offsetId = minId
			if page == 99 && len(pageBoxes) >= 100 {
				inexact = true
			}
		}
		if offsetDate := in.GetOffsetDate(); offsetDate > 0 {
			filtered := boxes[:0]
			for _, box := range boxes {
				if box != nil && box.Message != nil && box.Message.GetDate() <= offsetDate {
					filtered = append(filtered, box)
				}
			}
			boxes = filtered
		}
		sort.Slice(boxes, func(i, j int) bool {
			return boxes[i].MessageId < boxes[j].MessageId
		})

		periodMap := make(map[int32]*mtproto.SearchResultsCalendarPeriod)
		for _, box := range boxes {
			if box == nil || box.Message == nil {
				continue
			}
			day := (box.Message.GetDate() / 86400) * 86400
			p, ok := periodMap[day]
			if !ok {
				p = &mtproto.SearchResultsCalendarPeriod{
					Date:     day,
					MinMsgId: box.MessageId,
					MaxMsgId: box.MessageId,
				}
				periodMap[day] = p
			}
			if box.MessageId < p.MinMsgId {
				p.MinMsgId = box.MessageId
			}
			if box.MessageId > p.MaxMsgId {
				p.MaxMsgId = box.MessageId
			}
			p.Count++
		}
		periods := make([]*mtproto.SearchResultsCalendarPeriod, 0, len(periodMap))
		for _, p := range periodMap {
			periods = append(periods, p)
		}
		sort.Slice(periods, func(i, j int) bool {
			return periods[i].Date < periods[j].Date
		})

		totalCount := c.getChannelSearchCount(peer.PeerId, in.GetFilter())
		if totalCount < int32(len(boxes)) {
			totalCount = int32(len(boxes))
		}
		if int32(len(boxes)) < totalCount {
			inexact = true
		}
		rValues := mtproto.MakeTLMessagesSearchResultsCalendar(&mtproto.Messages_SearchResultsCalendar{
			Inexact:  inexact,
			Count:    totalCount,
			MinDate:  0,
			MinMsgId: 0,
			Periods:  periods,
			Messages: []*mtproto.Message{},
			Chats:    []*mtproto.Chat{},
			Users:    []*mtproto.User{},
		}).To_Messages_SearchResultsCalendar()
		for _, box := range boxes {
			if box == nil || box.Message == nil {
				continue
			}
			date := box.Message.GetDate()
			if rValues.MinDate == 0 || date < rValues.MinDate {
				rValues.MinDate = date
			}
			if rValues.MinMsgId == 0 || box.MessageId < rValues.MinMsgId {
				rValues.MinMsgId = box.MessageId
			}
		}
		boxList := &message.Vector_MessageBox{Datas: boxes}
		boxList.Visit(c.MD.UserId,
			func(messageList []*mtproto.Message) {
				rValues.Messages = append(rValues.Messages, messageList...)
			},
			func(userIdList []int64) {
				mUsers, _ := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx,
					&userpb.TLUserGetMutableUsers{
						Id: userIdList,
					})
				rValues.Users = append(rValues.Users, mUsers.GetUserListByIdList(c.MD.UserId, userIdList...)...)
			},
			func(chatIdList []int64) {
				mChats, _ := c.svcCtx.Dao.ChatClient.Client().ChatGetChatListByIdList(c.ctx,
					&chatpb.TLChatGetChatListByIdList{
						IdList: chatIdList,
					})
				rValues.Chats = append(rValues.Chats, mChats.GetChatListByIdList(c.MD.UserId, chatIdList...)...)
			},
			func(channelIdList []int64) {
				rValues.Chats = append(rValues.Chats, c.getChannelChatsByIds(channelIdList...)...)
			})
		return rValues, nil
	} else if peer.PeerType == mtproto.PEER_CHAT {
		if err := c.ensureChatNotMigrated(peer.PeerId); err != nil {
			return nil, err
		}
	} else if peer.PeerType != mtproto.PEER_SELF && peer.PeerType != mtproto.PEER_USER {
		return nil, mtproto.ErrPeerIdInvalid
	}
	return mtproto.MakeTLMessagesSearchResultsCalendar(&mtproto.Messages_SearchResultsCalendar{
		Inexact:  false,
		Count:    0,
		MinDate:  0,
		MinMsgId: 0,
		Periods:  []*mtproto.SearchResultsCalendarPeriod{},
		Messages: []*mtproto.Message{},
		Chats:    []*mtproto.Chat{},
		Users:    []*mtproto.User{},
	}).To_Messages_SearchResultsCalendar(), nil
}
