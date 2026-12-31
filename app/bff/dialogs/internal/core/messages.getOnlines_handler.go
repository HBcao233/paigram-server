// Copyright 2026 Paigram Authors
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
// Author: HBcao (hbcaoqaq@outlook.com)
//

package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
	statuspb "github.com/teamgram/teamgram-server/app/service/status/status"
)

const (
	onlineParticipantsPageSize = int32(200)
	onlineUsersBatchSize       = 500
	maxOnlineParticipantScan   = 10000
)

// MessagesGetOnlines
// messages.getOnlines#6e2be050 peer:InputPeer = ChatOnlines;
func (c *DialogsCore) MessagesGetOnlines(in *mtproto.TLMessagesGetOnlines) (*mtproto.ChatOnlines, error) {
	selfId := int64(0)
	if c.MD != nil {
		selfId = c.MD.UserId
	}

	peer, err := onlinesInputPeer(selfId, in.GetPeer())
	if err != nil {
		c.Logger.Errorf("messages.getOnlines - invalid peer: %v", err)
		return nil, err
	}

	var onlines int32
	switch peer.PeerType {
	case mtproto.PEER_CHANNEL:
		onlines = c.getChannelOnlines(peer.PeerId)
	case mtproto.PEER_USER:
		onlines = c.getUserOnlines(peer.PeerId)
	case mtproto.PEER_SELF:
		onlines = c.getUserOnlines(selfId)
	case mtproto.PEER_CHAT:
		onlines = c.getChatOnlines(peer.PeerId)
	default:
		err = mtproto.ErrPeerIdInvalid
		c.Logger.Errorf("messages.getOnlines - invalid peer: %v", err)
		return nil, err
	}

	return mtproto.MakeTLChatOnlines(&mtproto.ChatOnlines{
		Onlines: onlines,
	}).To_ChatOnlines(), nil
}

func onlinesInputPeer(selfId int64, peer *mtproto.InputPeer) (*mtproto.PeerUtil, error) {
	if peer == nil {
		return nil, mtproto.ErrPeerIdInvalid
	}

	switch peer.GetPredicateName() {
	case mtproto.Predicate_inputPeerSelf,
		mtproto.Predicate_inputPeerUser,
		mtproto.Predicate_inputPeerChat,
		mtproto.Predicate_inputPeerChannel:
	default:
		return nil, mtproto.ErrPeerIdInvalid
	}

	p := mtproto.FromInputPeer2(selfId, peer)
	if p == nil {
		return nil, mtproto.ErrPeerIdInvalid
	}

	switch p.PeerType {
	case mtproto.PEER_SELF:
		if selfId <= 0 {
			return nil, mtproto.ErrPeerIdInvalid
		}
	case mtproto.PEER_USER, mtproto.PEER_CHAT, mtproto.PEER_CHANNEL:
		if p.PeerId <= 0 {
			return nil, mtproto.ErrPeerIdInvalid
		}
	default:
		return nil, mtproto.ErrPeerIdInvalid
	}

	return p, nil
}

func (c *DialogsCore) getChannelOnlines(channelId int64) int32 {
	if channelId <= 0 || c.svcCtx == nil || c.svcCtx.Dao == nil {
		return 0
	}

	if c.svcCtx.Dao.StatusClient != nil {
		r, err := c.svcCtx.Dao.StatusClient.StatusGetChannelOnlineUsers(c.ctx, &statuspb.TLStatusGetChannelOnlineUsers{
			ChannelId: channelId,
		})
		if err == nil {
			return countUniqueUserIds(r.GetDatas())
		}
		c.Logger.Debugf("messages.getOnlines - status.getChannelOnlineUsers(%d) error: %v, fallback to participants", channelId, err)
	}

	return c.getChannelOnlineParticipants(channelId)
}

func (c *DialogsCore) getChannelOnlineParticipants(channelId int64) int32 {
	if c.svcCtx == nil || c.svcCtx.Dao == nil || c.svcCtx.Dao.ChannelClient == nil || c.svcCtx.Dao.StatusClient == nil {
		return 0
	}

	selfId := int64(0)
	if c.MD != nil {
		selfId = c.MD.UserId
	}

	seen := make(map[int64]struct{})
	userIds := make([]int64, 0)
	for offset := int32(0); len(userIds) < maxOnlineParticipantScan; {
		r, err := c.svcCtx.Dao.ChannelClient.ChannelGetParticipants(c.ctx, &channelpb.TLChannelGetParticipants{
			ChannelId:  channelId,
			SelfUserId: selfId,
			Offset:     offset,
			Limit:      onlineParticipantsPageSize,
		})
		if err != nil {
			c.Logger.Errorf("messages.getOnlines - channel.getParticipants(%d) error: %v", channelId, err)
			break
		}
		if r == nil {
			break
		}

		participants := r.GetParticipants()
		if len(participants) == 0 {
			break
		}

		for _, p := range participants {
			userId := channelpb.ChannelParticipantUserId(p)
			if userId <= 0 {
				continue
			}
			if _, ok := seen[userId]; ok {
				continue
			}
			seen[userId] = struct{}{}
			userIds = append(userIds, userId)
			if len(userIds) >= maxOnlineParticipantScan {
				break
			}
		}

		offset += int32(len(participants))
		if offset >= r.GetCount() || len(participants) < int(onlineParticipantsPageSize) {
			break
		}
	}

	return c.countOnlineUserIds(userIds)
}

func (c *DialogsCore) getChatOnlines(chatId int64) int32 {
	if chatId <= 0 || c.svcCtx == nil || c.svcCtx.Dao == nil ||
		c.svcCtx.Dao.ChatClient == nil || c.svcCtx.Dao.StatusClient == nil {
		return 0
	}

	r, err := c.svcCtx.Dao.ChatClient.ChatGetChatParticipantIdList(c.ctx, &chatpb.TLChatGetChatParticipantIdList{
		ChatId: chatId,
	})
	if err != nil {
		c.Logger.Errorf("messages.getOnlines - chat.getChatParticipantIdList(%d) error: %v", chatId, err)
		return 0
	}
	if r == nil {
		return 0
	}

	return c.countOnlineUserIds(r.GetDatas())
}

func (c *DialogsCore) countOnlineUserIds(ids []int64) int32 {
	if c.svcCtx == nil || c.svcCtx.Dao == nil || c.svcCtx.Dao.StatusClient == nil {
		return 0
	}

	userIds := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		userIds = append(userIds, id)
		if len(userIds) >= maxOnlineParticipantScan {
			break
		}
	}
	if len(userIds) == 0 {
		return 0
	}

	var (
		onlines int32
		counted = make(map[int64]struct{}, len(userIds))
	)
	for start := 0; start < len(userIds); start += onlineUsersBatchSize {
		end := start + onlineUsersBatchSize
		if end > len(userIds) {
			end = len(userIds)
		}
		batch := userIds[start:end]

		r, err := c.svcCtx.Dao.StatusClient.StatusGetUsersOnlineSessionsList(c.ctx, &statuspb.TLStatusGetUsersOnlineSessionsList{
			Users: batch,
		})
		if err != nil {
			c.Logger.Errorf("messages.getOnlines - status.getUsersOnlineSessionsList error: %v", err)
			continue
		}
		if r == nil {
			continue
		}

		batchSet := make(map[int64]struct{}, len(batch))
		for _, userId := range batch {
			batchSet[userId] = struct{}{}
		}
		for _, entry := range r.GetDatas() {
			if entry == nil || len(entry.GetUserSessions()) == 0 {
				continue
			}
			userId := entry.GetUserId()
			if _, ok := batchSet[userId]; !ok {
				continue
			}
			if _, ok := counted[userId]; ok {
				continue
			}
			counted[userId] = struct{}{}
			onlines++
		}
	}

	return onlines
}

func (c *DialogsCore) getUserOnlines(userId int64) int32 {
	if userId <= 0 || c.svcCtx == nil || c.svcCtx.Dao == nil || c.svcCtx.Dao.StatusClient == nil {
		return 0
	}

	r, err := c.svcCtx.Dao.StatusClient.StatusGetUserOnlineSessions(c.ctx, &statuspb.TLStatusGetUserOnlineSessions{
		UserId: userId,
	})
	if err != nil {
		c.Logger.Errorf("messages.getOnlines - status.getUserOnlineSessions(%d) error: %v", userId, err)
		return 0
	}
	if r != nil && len(r.GetUserSessions()) > 0 {
		return 1
	}
	return 0
}

func countUniqueUserIds(ids []int64) int32 {
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id > 0 {
			seen[id] = struct{}{}
		}
	}
	return int32(len(seen))
}
