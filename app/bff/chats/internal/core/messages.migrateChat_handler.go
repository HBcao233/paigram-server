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
	"github.com/teamgram/teamgram-server/app/messenger/sync/sync"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	userpb "github.com/teamgram/teamgram-server/app/service/biz/user/user"
)

// MessagesMigrateChat
// messages.migrateChat#a2875319 chat_id:long = Updates;
func (c *ChatsCore) MessagesMigrateChat(in *mtproto.TLMessagesMigrateChat) (*mtproto.Updates, error) {
	selfId := c.MD.UserId
	if selfId <= 0 || in.ChatId <= 0 {
		return nil, mtproto.ErrChatIdInvalid
	}

	chat, err := c.svcCtx.Dao.ChatClient.Client().ChatGetMutableChat(c.ctx, &chatpb.TLChatGetMutableChat{
		ChatId: in.ChatId,
	})
	if err != nil {
		c.Logger.Errorf("messages.migrateChat - get chat %d error: %v", in.ChatId, err)
		return nil, err
	}
	if _, ok := chat.GetImmutableChatParticipant(selfId); !ok {
		return nil, mtproto.ErrPeerIdInvalid
	}

	if migratedTo := chat.MigratedTo(); migratedTo != nil && migratedTo.GetChannelId() > 0 {
		channel, err2 := c.svcCtx.Dao.ChannelClient.ChannelGetMutableChannel(c.ctx, &channelpb.TLChannelGetMutableChannel{
			ChannelId: migratedTo.GetChannelId(),
			Id:        []int64{selfId},
		})
		if err2 != nil {
			c.Logger.Errorf("messages.migrateChat - get migrated channel %d error: %v", migratedTo.GetChannelId(), err2)
			return nil, err2
		}
		return c.buildMigratedChatUpdates(chat, channel, selfId), nil
	}

	if chat.Deactivated() {
		return nil, mtproto.ErrChatIdInvalid
	}
	if chat.Creator() != selfId {
		return nil, mtproto.ErrChatAdminRequired
	}

	memberIds := make([]int64, 0, chat.ParticipantsCount())
	chat.Walk(func(userId int64, participant *mtproto.ImmutableChatParticipant) error {
		if participant.IsChatMemberStateNormal() {
			memberIds = append(memberIds, userId)
		}
		return nil
	})

	var migratedFromMaxId int32
	if dlg, err2 := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
		UserId:   selfId,
		PeerType: mtproto.PEER_CHAT,
		PeerId:   in.ChatId,
	}); err2 == nil && dlg != nil && dlg.GetDialog() != nil {
		migratedFromMaxId = dlg.GetDialog().GetTopMessage()
	}

	channel, err := c.svcCtx.Dao.ChannelClient.ChannelMigrateFromChat(c.ctx, &channelpb.TLChannelMigrateFromChat{
		ChatId:            in.ChatId,
		CreatorId:         selfId,
		Chat:              chat,
		MigratedFromMaxId: migratedFromMaxId,
		HiddenPrehistory:  false,
	})
	if err != nil {
		c.Logger.Errorf("messages.migrateChat - migrate chat %d error: %v", in.ChatId, err)
		return nil, err
	}

	updatedChat, err := c.svcCtx.Dao.ChatClient.Client().ChatGetMutableChat(c.ctx, &chatpb.TLChatGetMutableChat{
		ChatId: in.ChatId,
	})
	if err != nil {
		c.Logger.Errorf("messages.migrateChat - reload chat %d error: %v", in.ChatId, err)
		return nil, err
	}

	reply := c.buildMigratedChatUpdates(updatedChat, channel, selfId)
	c.pushMigratedChatUpdates(updatedChat, channel, memberIds)
	return reply, nil
}

func (c *ChatsCore) migratedChatUsers(selfId, peerId int64, idList []int64) []*mtproto.User {
	if len(idList) == 0 {
		return []*mtproto.User{}
	}
	mUsers, err := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
		Id: idList,
	})
	if err != nil || mUsers == nil {
		c.Logger.Errorf("messages.migrateChat - get users error: %v", err)
		return []*mtproto.User{}
	}
	return mUsers.GetUserListByIdList(peerId, idList...)
}

func (c *ChatsCore) buildMigratedChatUpdates(
	chat *mtproto.MutableChat,
	channel *channelpb.MutableChannel,
	selfId int64) *mtproto.Updates {
	idList := []int64{selfId}
	idList = append(idList, chat.ParticipantIdList()...)
	if channel != nil {
		idList = append(idList, channel.ChannelParticipantsIDs()...)
	}

	chats := make([]*mtproto.Chat, 0, 2)
	if chat != nil {
		if chat2 := chat.ToUnsafeChat(selfId); chat2 != nil {
			chats = append(chats, chat2)
		}
	}
	if channel != nil {
		if channel2 := channel.ToUnsafeChannel(selfId); channel2 != nil {
			chats = append(chats, channel2)
		}
	}

	updates := make([]*mtproto.Update, 0, 2)
	if channel != nil {
		updates = append(updates, mtproto.MakeUpdateChannel(channel.Id()))
	}
	if chat != nil {
		updates = append(updates, mtproto.MakeUpdateChat(chat.Id()))
	}

	return mtproto.MakeUpdatesByUpdatesUsersChats(
		c.migratedChatUsers(selfId, selfId, idList),
		chats,
		updates...)
}

func (c *ChatsCore) pushMigratedChatUpdates(
	chat *mtproto.MutableChat,
	channel *channelpb.MutableChannel,
	memberIds []int64) {
	if chat == nil || channel == nil {
		return
	}
	seen := make(map[int64]struct{}, len(memberIds))
	for _, userId := range memberIds {
		if userId <= 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		updates := c.buildMigratedChatUpdates(chat, channel, userId)
		if _, err := c.svcCtx.Dao.SyncClient.SyncPushUpdates(c.ctx, &sync.TLSyncPushUpdates{
			UserId:  userId,
			Updates: updates,
		}); err != nil {
			c.Logger.Errorf("messages.migrateChat - push to user %d error: %v", userId, err)
		}
	}
}
