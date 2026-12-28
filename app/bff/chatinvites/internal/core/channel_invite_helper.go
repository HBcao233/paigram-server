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
	"time"

	"github.com/teamgram/proto/mtproto"
	sync_service "github.com/teamgram/teamgram-server/app/messenger/sync/sync"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	userpb "github.com/teamgram/teamgram-server/app/service/biz/user/user"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (c *ChatInvitesCore) importChannelInvite(hash string) (*mtproto.Updates, error) {
	m, err := c.svcCtx.Dao.ChannelClient.ChannelImportChatInvite(c.ctx, &channelpb.TLChannelImportChatInvite{
		SelfId: c.MD.UserId,
		Hash:   hash,
	})
	if err != nil {
		c.Logger.Errorf("messages.importChatInvite - channel error: %v", err)
		return nil, err
	}
	c.ensureChannelDialog(c.MD.UserId, m.Id())
	return c.makeChannelUpdates(m, c.MD.UserId, []int64{c.MD.UserId}), nil
}

func (c *ChatInvitesCore) ensureChannelDialog(userId, channelId int64) {
	if userId <= 0 || channelId <= 0 {
		return
	}
	dlg, err := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
		UserId:   userId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   channelId,
	})
	if err == nil && dlg != nil && dlg.Dialog != nil {
		return
	}
	_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, &dialog.TLDialogInsertOrUpdateDialog{
		UserId:      userId,
		PeerType:    mtproto.PEER_CHANNEL,
		PeerId:      channelId,
		TopMessage:  wrapperspb.Int32(0),
		Date2:       wrapperspb.Int64(time.Now().Unix()),
		UnreadCount: wrapperspb.Int32(0),
		UnreadMark:  false,
	})
}

func (c *ChatInvitesCore) makeChannelUpdates(
	m *channelpb.MutableChannel,
	selfId int64,
	affectedUserIds []int64) *mtproto.Updates {
	updates := c.buildChannelUpdates(m, selfId, affectedUserIds)
	c.pushChannelUpdates(m, selfId, affectedUserIds)
	return updates
}

func (c *ChatInvitesCore) channelUpdateList(
	m *channelpb.MutableChannel,
	selfId int64,
	affectedUserIds []int64) []*mtproto.Update {
	if m == nil {
		return nil
	}
	updates := []*mtproto.Update{
		mtproto.MakeTLUpdateChannel(&mtproto.Update{
			ChannelId: m.Id(),
		}).To_Update(),
	}
	now := int32(time.Now().Unix())
	seen := make(map[int64]struct{}, len(affectedUserIds))
	for _, userId := range affectedUserIds {
		if userId <= 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		u := &mtproto.Update{
			ChannelId:  m.Id(),
			Date_INT32: now,
			ActorId:    selfId,
			UserId:     userId,
		}
		if p, ok := m.GetChannelParticipant(userId); ok && p != nil {
			u.NewParticipant_FLAGCHANNELPARTICIPANT = p
		}
		updates = append(updates, mtproto.MakeTLUpdateChannelParticipant(u).To_Update())
	}
	return updates
}

func (c *ChatInvitesCore) buildChannelUpdates(
	m *channelpb.MutableChannel,
	selfId int64,
	affectedUserIds []int64) *mtproto.Updates {
	if m == nil {
		return mtproto.MakeEmptyUpdates()
	}
	updates := c.channelUpdateList(m, selfId, affectedUserIds)
	idList := make([]int64, 0, 1+len(m.ChannelParticipantsIDs())+len(affectedUserIds))
	idList = append(idList, selfId)
	idList = append(idList, m.ChannelParticipantsIDs()...)
	idList = append(idList, affectedUserIds...)
	userIDs := make([]int64, 0, len(idList))
	seenUsers := make(map[int64]struct{}, len(idList))
	for _, id := range idList {
		if id <= 0 {
			continue
		}
		if _, ok := seenUsers[id]; ok {
			continue
		}
		seenUsers[id] = struct{}{}
		userIDs = append(userIDs, id)
	}
	users := []*mtproto.User{}
	if len(userIDs) > 0 {
		if mUsers, err := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
			Id: userIDs,
		}); err == nil && mUsers != nil {
			users = mUsers.GetUserListByIdList(selfId, userIDs...)
		}
	}
	chats := []*mtproto.Chat{}
	if chat := m.ToUnsafeChannel(selfId); chat != nil {
		chats = append(chats, chat)
	}
	return mtproto.MakeUpdatesByUpdatesUsersChats(users, chats, updates...)
}

func (c *ChatInvitesCore) pushChannelUpdates(
	m *channelpb.MutableChannel,
	callerId int64,
	affectedUserIds []int64) {
	if m == nil || m.Id() <= 0 {
		return
	}
	fullM := m
	if all, err := c.svcCtx.Dao.ChannelClient.ChannelGetMutableChannel(c.ctx, &channelpb.TLChannelGetMutableChannel{
		ChannelId: m.Id(),
	}); err == nil && all != nil && all.Channel != nil {
		fullM = all
	}
	recipients := make(map[int64]struct{}, len(fullM.ChannelParticipantsIDs())+1)
	userIds := make([]int64, 0, 1+len(fullM.ChannelParticipantsIDs())+len(affectedUserIds))
	addUser := func(userId int64) {
		if userId <= 0 {
			return
		}
		if _, ok := recipients[userId]; ok {
			return
		}
		recipients[userId] = struct{}{}
		userIds = append(userIds, userId)
	}
	for _, userId := range fullM.ChannelParticipantsIDs() {
		if fullM.IsParticipant(userId) || userId == callerId {
			addUser(userId)
		}
	}
	addUser(callerId)
	for _, userId := range affectedUserIds {
		addUser(userId)
	}
	updates := c.channelUpdateList(fullM, callerId, affectedUserIds)
	users := []*mtproto.User{}
	if len(userIds) > 0 {
		if mUsers, err := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
			Id: userIds,
		}); err == nil && mUsers != nil {
			users = mUsers.GetUserListByIdList(c.MD.UserId, userIds...)
		}
	}
	for userId := range recipients {
		chats := []*mtproto.Chat{}
		if chat := fullM.ToUnsafeChannel(userId); chat != nil {
			chats = append(chats, chat)
		}
		payload := mtproto.MakeUpdatesByUpdatesUsersChats(users, chats, updates...)
		if userId == callerId {
			_, _ = c.svcCtx.Dao.SyncClient.SyncUpdatesNotMe(c.ctx, &sync_service.TLSyncUpdatesNotMe{
				UserId:        userId,
				PermAuthKeyId: c.MD.PermAuthKeyId,
				Updates:       payload,
			})
		} else {
			_, _ = c.svcCtx.Dao.SyncClient.SyncPushUpdates(c.ctx, &sync_service.TLSyncPushUpdates{
				UserId:  userId,
				Updates: payload,
			})
		}
	}
}
