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
	mediapb "github.com/teamgram/teamgram-server/app/service/media/media"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (c *ChannelsCore) selfId() int64 {
	if c.MD == nil {
		return 0
	}
	return c.MD.UserId
}

func parseInputChannel(in *mtproto.InputChannel) (channelId, accessHash int64, err error) {
	if in == nil || in.GetPredicateName() == mtproto.Predicate_inputChannelEmpty || in.GetChannelId() <= 0 {
		return 0, 0, mtproto.ErrChannelInvalid
	}
	return in.GetChannelId(), in.GetAccessHash(), nil
}

func inputUserId(selfId int64, in *mtproto.InputUser) (int64, error) {
	if in == nil {
		return 0, mtproto.ErrUserIdInvalid
	}
	peer := mtproto.FromInputUser(selfId, in)
	switch peer.PeerType {
	case mtproto.PEER_SELF:
		return selfId, nil
	case mtproto.PEER_USER:
		if peer.PeerId > 0 {
			return peer.PeerId, nil
		}
	}
	return 0, mtproto.ErrUserIdInvalid
}

func inputPeerUserId(selfId int64, in *mtproto.InputPeer) (int64, error) {
	if in == nil {
		return 0, mtproto.ErrPeerIdInvalid
	}
	peer := mtproto.FromInputPeer2(selfId, in)
	switch peer.PeerType {
	case mtproto.PEER_SELF:
		return selfId, nil
	case mtproto.PEER_USER:
		if peer.PeerId > 0 {
			return peer.PeerId, nil
		}
	}
	return 0, mtproto.ErrPeerIdInvalid
}

func (c *ChannelsCore) loadMutableChannel(channelId, selfId int64, extraIds ...int64) (*channelpb.MutableChannel, error) {
	ids := make([]int64, 0, 1+len(extraIds))
	if selfId > 0 {
		ids = append(ids, selfId)
	}
	seen := make(map[int64]struct{}, len(ids)+len(extraIds))
	for _, id := range ids {
		seen[id] = struct{}{}
	}
	for _, id := range extraIds {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	m, err := c.svcCtx.Dao.ChannelClient.ChannelGetMutableChannel(c.ctx, &channelpb.TLChannelGetMutableChannel{
		ChannelId: channelId,
		Id:        ids,
	})
	if err != nil {
		c.Logger.Errorf("channel - loadMutableChannel(%d) error: %v", channelId, err)
		return nil, err
	}
	return m, nil
}

func (c *ChannelsCore) validateChannelAccess(
	m *channelpb.MutableChannel,
	channelId, accessHash, selfId int64,
	requireParticipant bool) error {
	if m == nil || m.Channel == nil || m.Id() != channelId {
		return mtproto.ErrChannelInvalid
	}
	if m.Deactivated() {
		return mtproto.ErrChannelInvalid
	}
	channelHash := m.Channel.GetAccessHash_FLAGINT64().GetValue()
	if channelHash == 0 || accessHash != channelHash {
		return mtproto.ErrChannelInvalid
	}
	if requireParticipant && !m.IsParticipant(selfId) {
		return mtproto.ErrChannelPrivate
	}
	return nil
}

func (c *ChannelsCore) loadAndValidateChannel(
	channelId, accessHash, selfId int64,
	requireParticipant bool,
	extraIds ...int64) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(channelId, selfId, extraIds...)
	if err != nil {
		return nil, err
	}
	if err = c.validateChannelAccess(m, channelId, accessHash, selfId, requireParticipant); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *ChannelsCore) getUsers(selfId int64, ids ...int64) []*mtproto.User {
	idList := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		idList = append(idList, id)
	}
	if len(idList) == 0 {
		return []*mtproto.User{}
	}

	users, err := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
		Id: idList,
	})
	if err != nil || users == nil {
		c.Logger.Errorf("channel - getUsers(%v) error: %v", idList, err)
		return []*mtproto.User{}
	}
	return users.GetUserListByIdList(selfId, idList...)
}

func channelParticipantUserId(p *mtproto.ChannelParticipant) int64 {
	if p == nil {
		return 0
	}
	return channelpb.ChannelParticipantUserId(p)
}

func (c *ChannelsCore) makeChannelUpdates(
	m *channelpb.MutableChannel,
	selfId, actorId int64,
	affectedUserIds []int64) *mtproto.Updates {
	updates := c.buildChannelUpdates(m, selfId, actorId, affectedUserIds)
	c.pushChannelUpdates(m, selfId, actorId, affectedUserIds)
	return updates
}

func (c *ChannelsCore) channelUpdateList(
	m *channelpb.MutableChannel,
	actorId int64,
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
			ActorId:    actorId,
			UserId:     userId,
		}
		if p, ok := m.GetChannelParticipant(userId); ok && p != nil {
			u.NewParticipant_FLAGCHANNELPARTICIPANT = p
		}
		updates = append(updates, mtproto.MakeTLUpdateChannelParticipant(u).To_Update())
	}
	return updates
}

func (c *ChannelsCore) buildChannelUpdates(
	m *channelpb.MutableChannel,
	selfId, actorId int64,
	affectedUserIds []int64) *mtproto.Updates {
	if m == nil {
		return mtproto.MakeEmptyUpdates()
	}
	updates := c.channelUpdateList(m, actorId, affectedUserIds)
	userIds := make([]int64, 0, 1+len(m.ChannelParticipantsIDs())+len(affectedUserIds))
	userIds = append(userIds, selfId)
	userIds = append(userIds, m.ChannelParticipantsIDs()...)
	userIds = append(userIds, affectedUserIds...)
	users := c.getUsers(selfId, userIds...)
	chats := []*mtproto.Chat{}
	if chat := m.ToUnsafeChannel(selfId); chat != nil {
		chats = append(chats, chat)
	}
	return mtproto.MakeUpdatesByUpdatesUsersChats(users, chats, updates...)
}

func (c *ChannelsCore) pushChannelUpdates(
	m *channelpb.MutableChannel,
	callerId, actorId int64,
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
	userIdList := make([]int64, 0, 1+len(fullM.ChannelParticipantsIDs())+len(affectedUserIds))
	addUser := func(userId int64) {
		if userId <= 0 {
			return
		}
		if _, ok := recipients[userId]; ok {
			return
		}
		recipients[userId] = struct{}{}
		userIdList = append(userIdList, userId)
	}
	for _, userId := range fullM.ChannelParticipantsIDs() {
		if fullM.IsParticipant(userId) || fullM.Deactivated() || userId == callerId {
			addUser(userId)
		}
	}
	addUser(callerId)
	for _, userId := range affectedUserIds {
		addUser(userId)
	}

	updates := c.channelUpdateList(fullM, actorId, affectedUserIds)
	users := c.getUsers(c.MD.UserId, userIdList...)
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

func (c *ChannelsCore) ensureChannelDialog(userId, channelId int64) {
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

func (c *ChannelsCore) resolveInputChatPhoto(chatPhoto *mtproto.InputChatPhoto) (*mtproto.Photo, error) {
	photo := mtproto.MakeTLPhotoEmpty(nil).To_Photo()
	if chatPhoto == nil {
		return photo, nil
	}

	var err error
	switch chatPhoto.GetPredicateName() {
	case mtproto.Predicate_inputChatPhotoEmpty:
		return photo, nil
	case mtproto.Predicate_inputChatUploadedPhoto:
		photo, err = c.svcCtx.Dao.MediaClient.MediaUploadProfilePhotoFile(c.ctx, &mediapb.TLMediaUploadProfilePhotoFile{
			OwnerId:      c.MD.PermAuthKeyId,
			File:         chatPhoto.GetFile(),
			Video:        chatPhoto.GetVideo(),
			VideoStartTs: chatPhoto.GetVideoStartTs(),
		})
		if err != nil {
			return nil, err
		}
		return photo, nil
	case mtproto.Predicate_inputChatPhoto:
		id := chatPhoto.GetId()
		if id.GetPredicateName() == mtproto.Predicate_inputPhotoEmpty {
			return photo, nil
		}
		photo, err = c.svcCtx.Dao.MediaClient.MediaGetPhoto(c.ctx, &mediapb.TLMediaGetPhoto{
			PhotoId: id.GetId(),
		})
		if err != nil {
			return nil, err
		}
		return photo, nil
	default:
		return nil, mtproto.ErrInputRequestInvalid
	}
}
