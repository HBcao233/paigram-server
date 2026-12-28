package core

import (
	"context"
	"strconv"
	"strings"

	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/messenger/msg/msg/msg"
	"github.com/teamgram/teamgram-server/app/messenger/msg/msg/plugin"
	"github.com/teamgram/teamgram-server/app/messenger/sync/sync"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	userpb "github.com/teamgram/teamgram-server/app/service/biz/user/user"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (c *MsgCore) sendChannelOutgoingMessageV2(fromUserId, fromAuthKeyId, channelId int64, outBox *msg.OutboxMessage) (*mtproto.Updates, error) {
	return c.sendChannelOutgoingMessageList(fromUserId, fromAuthKeyId, channelId, []*msg.OutboxMessage{outBox})
}

func (c *MsgCore) sendChannelOutgoingMessageList(fromUserId, fromAuthKeyId, channelId int64, outBoxList []*msg.OutboxMessage) (*mtproto.Updates, error) {
	if len(outBoxList) == 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	m, err := c.loadChannelAll(channelId)
	if err != nil {
		return nil, err
	}
	if err = c.checkChannelSendPermission(m, fromUserId); err != nil {
		return nil, err
	}

	hasBot := false
	if users, err2 := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
		Id: []int64{fromUserId},
	}); err2 == nil && users != nil {
		if u, ok := users.GetImmutableUser(fromUserId); ok && u != nil && u.IsBot() {
			hasBot = true
		}
	}
	for _, outBox := range outBoxList {
		outBox.Message = plugin.RemakeMessage(
			c.ctx,
			c.svcCtx.MsgPlugin,
			outBox.Message,
			fromUserId,
			outBox.NoWebpage,
			func() bool { return hasBot })
		if outBox.Message != nil {
			outBox.Message.Post = m.Broadcast()
		}
	}

	var rUpdates *mtproto.Updates
	var idempotentKey string
	if len(outBoxList) == 1 {
		idempotentKey = strconv.FormatInt(outBoxList[0].RandomId, 10)
	} else {
		keys := make([]string, 0, len(outBoxList))
		for _, outBox := range outBoxList {
			keys = append(keys, strconv.FormatInt(outBox.RandomId, 10))
		}
		idempotentKey = strings.Join(keys, "-")
	}

	_, err = c.svcCtx.Dao.DoIdempotent(
		c.ctx,
		fromUserId,
		"channel:"+strconv.FormatInt(channelId, 10)+":"+idempotentKey,
		&rUpdates,
		func(ctx context.Context, v any) error {
			resList, err2 := c.svcCtx.Dao.SendChannelMessagesV2(ctx, fromUserId, channelId, outBoxList)
			if err2 != nil {
				return err2
			}
			results := make([]*channelMessageResultWrapper, 0, len(resList))
			for i, res := range resList {
				results = append(results, &channelMessageResultWrapper{
					Box:     res.Box,
					Message: res.Message,
					Pts:     res.Pts,
					Random:  outBoxList[i].RandomId,
				})
			}

			last := results[len(results)-1]
			topMessage := last.Message.Id
			date2 := int64(last.Message.Date)

			ids := c.channelRecipientIDs(m)
			for _, userId := range ids {
				mentioned := false
				for _, res := range results {
					if channelMessageMentionsUser(res.Message, userId) {
						mentioned = true
						break
					}
				}
				markRead := userId == fromUserId
				c.updateChannelDialog(userId, channelId, topMessage, date2, int32(len(results)), mentioned, markRead)
			}

			users := c.channelRecipientsUsers(m, fromUserId, last.Message)
			for _, userId := range ids {
				updateList := make([]*mtproto.Update, 0, len(results)*2)
				for _, res := range results {
					msgForUser := res.Box.ToMessage(userId)
					if userId == fromUserId {
						updateList = append(updateList, mtproto.MakeTLUpdateMessageID(&mtproto.Update{
							Id_INT32: res.Message.Id,
							RandomId: res.Random,
						}).To_Update())
					}
					updateList = append(updateList, mtproto.MakeTLUpdateNewChannelMessage(&mtproto.Update{
						Message_MESSAGE: msgForUser,
						Pts_INT32:       res.Pts,
						PtsCount:        1,
					}).To_Update())
				}
				var chats []*mtproto.Chat
				if chat := m.ToUnsafeChannel(userId); chat != nil {
					chats = []*mtproto.Chat{chat}
				}
				updates := mtproto.MakeUpdatesByUpdatesUsersChats(users, chats, updateList...)
				if userId == fromUserId {
					_, _ = c.svcCtx.Dao.SyncClient.SyncUpdatesNotMe(c.ctx, &sync.TLSyncUpdatesNotMe{
						UserId:        userId,
						PermAuthKeyId: fromAuthKeyId,
						Updates:       updates,
					})
					*v.(**mtproto.Updates) = updates
				} else {
					_, _ = c.svcCtx.Dao.SyncClient.SyncPushUpdates(c.ctx, &sync.TLSyncPushUpdates{
						UserId:  userId,
						Updates: updates,
					})
				}
			}
			if rUpdates == nil {
				updateList := make([]*mtproto.Update, 0, len(results))
				for _, res := range results {
					updateList = append(updateList, mtproto.MakeTLUpdateNewChannelMessage(&mtproto.Update{
						Message_MESSAGE: res.Box.ToMessage(fromUserId),
						Pts_INT32:       res.Pts,
						PtsCount:        1,
					}).To_Update())
				}
				var chats []*mtproto.Chat
				if chat := m.ToUnsafeChannel(fromUserId); chat != nil {
					chats = []*mtproto.Chat{chat}
				}
				*v.(**mtproto.Updates) = mtproto.MakeUpdatesByUpdatesUsersChats(users, chats, updateList...)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return rUpdates, nil
}

type channelMessageResultWrapper struct {
	Box     *mtproto.MessageBox
	Message *mtproto.Message
	Pts     int32
	Random  int64
}

func channelMessageMentionsUser(message *mtproto.Message, userId int64) bool {
	return channelmsg.MessageMentionsUser(message, userId)
}

func (c *MsgCore) editChannelOutgoingMessageV2(fromUserId, fromAuthKeyId, channelId int64, editBox *msg.OutboxMessage, dstMessage *mtproto.MessageBox) (*mtproto.Updates, error) {
	m, err := c.loadChannelAll(channelId)
	if err != nil {
		return nil, err
	}
	existing, err := c.svcCtx.Dao.ChannelStore.SelectByID(c.ctx, channelId, dstMessage.GetMessageId())
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, mtproto.ErrMessageIdInvalid
	}
	if err = c.channelMessagePermissions(m, fromUserId, existing.SenderUserId, false); err != nil {
		return nil, err
	}
	editBox.Message = plugin.RemakeMessage(
		c.ctx,
		c.svcCtx.MsgPlugin,
		editBox.Message,
		fromUserId,
		editBox.NoWebpage,
		func() bool { return false })
	editBox.Message.Id = existing.Id
	editBox.Message.PeerId = mtproto.MakePeerChannel(channelId)
	if editBox.Message.FromId == nil {
		editBox.Message.FromId = mtproto.MakePeerUser(existing.SenderUserId)
	}

	res, err := c.svcCtx.Dao.EditChannelMessageV2(c.ctx, fromUserId, channelId, existing.Id, editBox.Message)
	if err != nil {
		return nil, err
	}
	users := c.channelRecipientsUsers(m, fromUserId, res.Message)
	ids := c.channelRecipientIDs(m)
	var rUpdates *mtproto.Updates
	for _, userId := range ids {
		msgForUser := res.Box.ToMessage(userId)
		updateEdit := mtproto.MakeTLUpdateEditChannelMessage(&mtproto.Update{
			Message_MESSAGE: msgForUser,
			Pts_INT32:       res.Pts,
			PtsCount:        1,
		}).To_Update()
		var chats []*mtproto.Chat
		if chat := m.ToUnsafeChannel(userId); chat != nil {
			chats = []*mtproto.Chat{chat}
		}
		updates := mtproto.MakeUpdatesByUpdatesUsersChats(users, chats, updateEdit)
		if userId == fromUserId {
			_, _ = c.svcCtx.Dao.SyncClient.SyncUpdatesNotMe(c.ctx, &sync.TLSyncUpdatesNotMe{
				UserId:        userId,
				PermAuthKeyId: fromAuthKeyId,
				Updates:       updates,
			})
			rUpdates = updates
		} else {
			_, _ = c.svcCtx.Dao.SyncClient.SyncPushUpdates(c.ctx, &sync.TLSyncPushUpdates{
				UserId:  userId,
				Updates: updates,
			})
		}
	}
	if rUpdates == nil {
		rUpdates = mtproto.MakeUpdatesByUpdates(mtproto.MakeTLUpdateEditChannelMessage(&mtproto.Update{
			Message_MESSAGE: res.Box.ToMessage(fromUserId),
			Pts_INT32:       res.Pts,
			PtsCount:        1,
		}).To_Update())
	}
	return rUpdates, nil
}

func (c *MsgCore) deleteChannelMessages(in *msg.TLMsgDeleteMessages) (*mtproto.Messages_AffectedMessages, error) {
	if len(in.Id) == 0 {
		return mtproto.MakeTLMessagesAffectedMessages(&mtproto.Messages_AffectedMessages{
			Pts:      0,
			PtsCount: 0,
		}).To_Messages_AffectedMessages(), nil
	}
	m, err := c.loadChannelAll(in.PeerId)
	if err != nil {
		return nil, err
	}
	if !m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}
	rows, err := c.svcCtx.Dao.ChannelStore.SelectByIDs(c.ctx, in.PeerId, in.Id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, mtproto.ErrMessageIdInvalid
	}
	isAdmin := m.IsCreator(in.UserId)
	if !isAdmin {
		if p, ok := m.GetChannelParticipant(in.UserId); ok &&
			p.GetAdminRights() != nil && p.GetAdminRights().GetDeleteMessages() {
			isAdmin = true
		}
	}
	for _, row := range rows {
		if !isAdmin && row.SenderUserId != in.UserId {
			return nil, mtproto.ErrMessageDeleteForbidden
		}
	}
	ids := make([]int32, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.Id)
	}
	pts, err := c.svcCtx.Dao.DeleteChannelMessagesV2(c.ctx, in.PeerId, ids)
	if err != nil {
		return nil, err
	}
	// 更新所有成员会话的 top_message / pinned_msg_id，并重算删除后的未读数。
	topId, date2, pinnedId := c.channelTopState(in.PeerId)
	for _, userId := range c.channelRecipientIDs(m) {
		c.recountChannelDialog(userId, in.PeerId, topId, date2, false)
		c.updateChannelDialogPinned(userId, in.PeerId, pinnedId)
	}
	updateDelete := mtproto.MakeTLUpdateDeleteChannelMessages(&mtproto.Update{
		ChannelId: in.PeerId,
		Messages:  ids,
		Pts_INT32: pts,
		PtsCount:  int32(len(ids)),
	}).To_Update()
	c.pushChannelUpdate(m, in.UserId, in.AuthKeyId, updateDelete, c.channelUsersFromRaw(in.UserId, in.UserId, rows[len(rows)-1].MessageData))
	return mtproto.MakeTLMessagesAffectedMessages(&mtproto.Messages_AffectedMessages{
		Pts:      pts,
		PtsCount: int32(len(ids)),
	}).To_Messages_AffectedMessages(), nil
}

func (c *MsgCore) channelUsersFromRaw(selfId, fromId int64, raw string) []*mtproto.User {
	msg := channelmsg.UnmarshalMessage(raw)
	if msg == nil {
		msg = mtproto.MakeTLMessageEmpty(&mtproto.Message{}).To_Message()
	}
	if msg.FromId == nil {
		msg.FromId = mtproto.MakePeerUser(fromId)
	}
	return c.channelUsers(selfId, msg)
}

func (c *MsgCore) updateChannelPinnedMessage(in *msg.TLMsgUpdatePinnedMessage) (*mtproto.Updates, error) {
	m, err := c.loadChannelAll(in.PeerId)
	if err != nil {
		return nil, err
	}
	if !m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}
	row, err := c.svcCtx.Dao.ChannelStore.SelectByID(c.ctx, in.PeerId, in.Id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, mtproto.ErrMsgIdInvalid
	}
	if !c.canPinChannelMessages(m, in.UserId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	pts, err := c.svcCtx.Dao.UpdateChannelPinnedMessageV2(c.ctx, in.PeerId, in.Id, !in.GetUnpin())
	if err != nil {
		return nil, err
	}
	pinnedId := int32(0)
	if !in.GetUnpin() {
		pinnedId = in.Id
	} else if ids, _ := c.svcCtx.Dao.ChannelStore.SelectLastTwoPinnedIDs(c.ctx, in.PeerId); len(ids) > 0 {
		pinnedId = ids[0]
	}
	for _, userId := range c.channelRecipientIDs(m) {
		_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, &dialog.TLDialogInsertOrUpdateDialog{
			UserId:      userId,
			PeerType:    mtproto.PEER_CHANNEL,
			PeerId:      in.PeerId,
			PinnedMsgId: wrapperspb.Int32(pinnedId),
		})
	}
	updatePinned := mtproto.MakeTLUpdatePinnedChannelMessages(&mtproto.Update{
		Pinned:    !in.GetUnpin(),
		ChannelId: in.PeerId,
		Messages:  []int32{in.Id},
		Pts_INT32: pts,
		PtsCount:  1,
	}).To_Update()
	users := c.channelUsersFromRaw(in.UserId, in.UserId, row.MessageData)
	c.pushChannelUpdate(m, in.UserId, in.AuthKeyId, updatePinned, users)
	return mtproto.MakeUpdatesByUpdatesUsersChats(users, []*mtproto.Chat{m.ToUnsafeChannel(in.UserId)}, updatePinned), nil
}

func (c *MsgCore) unpinAllChannelMessages(in *msg.TLMsgUnpinAllMessages) (*mtproto.Messages_AffectedHistory, error) {
	m, err := c.loadChannelAll(in.PeerId)
	if err != nil {
		return nil, err
	}
	if !m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}
	if !c.canPinChannelMessages(m, in.UserId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	idList, pts, err := c.svcCtx.Dao.UnpinAllChannelMessagesV2(c.ctx, in.PeerId)
	if err != nil {
		return nil, err
	}
	for _, userId := range c.channelRecipientIDs(m) {
		_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, &dialog.TLDialogInsertOrUpdateDialog{
			UserId:      userId,
			PeerType:    mtproto.PEER_CHANNEL,
			PeerId:      in.PeerId,
			PinnedMsgId: wrapperspb.Int32(0),
		})
	}
	if len(idList) > 0 {
		updateUnpin := mtproto.MakeTLUpdatePinnedChannelMessages(&mtproto.Update{
			Pinned:    false,
			ChannelId: in.PeerId,
			Messages:  idList,
			Pts_INT32: pts,
			PtsCount:  int32(len(idList)),
		}).To_Update()
		c.pushChannelUpdate(m, in.UserId, in.AuthKeyId, updateUnpin, c.channelUsers(in.UserId, mtproto.MakeTLMessageEmpty(&mtproto.Message{}).To_Message()))
	}
	return mtproto.MakeTLMessagesAffectedHistory(&mtproto.Messages_AffectedHistory{
		Pts:      pts,
		PtsCount: int32(len(idList)),
		Offset:   0,
	}).To_Messages_AffectedHistory(), nil
}

func (c *MsgCore) readChannelHistory(in *msg.TLMsgReadHistoryV2) (*mtproto.Messages_AffectedMessages, error) {
	m, err := c.loadChannelAll(in.PeerId)
	if err != nil {
		return nil, err
	}
	if !m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}
	dlg, err := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
		UserId:   in.UserId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   in.PeerId,
	})
	maxId := in.MaxId
	if maxId == 0 || maxId >= 1000000000 {
		if dlg != nil && dlg.Dialog != nil {
			maxId = dlg.Dialog.GetTopMessage()
		}
	}
	if maxId == 0 {
		pts, _ := c.svcCtx.Dao.ChannelStore.SelectPts(c.ctx, in.PeerId)
		return mtproto.MakeTLMessagesAffectedMessages(&mtproto.Messages_AffectedMessages{
			Pts:      pts,
			PtsCount: 0,
		}).To_Messages_AffectedMessages(), nil
	}
	if dlg != nil && dlg.Dialog != nil && dlg.Dialog.GetReadInboxMaxId() >= maxId {
		pts, _ := c.svcCtx.Dao.ChannelStore.SelectPts(c.ctx, in.PeerId)
		return mtproto.MakeTLMessagesAffectedMessages(&mtproto.Messages_AffectedMessages{
			Pts:      pts,
			PtsCount: 0,
		}).To_Messages_AffectedMessages(), nil
	}

	minId, _ := c.svcCtx.Dao.ChannelStore.SelectAvailableMinID(c.ctx, in.PeerId, in.UserId)
	if err = c.svcCtx.Dao.ChannelStore.MarkMentionsReadUpTo(c.ctx, in.PeerId, in.UserId, minId, maxId); err != nil {
		c.Logger.Errorf("msg.readChannelHistory - MarkMentionsReadUpTo error: %v", err)
		return nil, err
	}
	remainingUnread, _ := c.svcCtx.Dao.ChannelStore.CountUnreadAfter(c.ctx, in.PeerId, in.UserId, minId, maxId)
	remainingMentions, _ := c.svcCtx.Dao.ChannelStore.CountMentionsAfter(c.ctx, in.PeerId, in.UserId, minId, maxId)
	var reactions int32
	if dlg != nil && dlg.Dialog != nil {
		reactions = dlg.Dialog.GetUnreadReactionsCount()
	}

	_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, &dialog.TLDialogInsertOrUpdateDialog{
		UserId:         in.UserId,
		PeerType:       mtproto.PEER_CHANNEL,
		PeerId:         in.PeerId,
		ReadInboxMaxId: wrapperspb.Int32(maxId),
		UnreadCount:    wrapperspb.Int32(remainingUnread),
		UnreadMark:     false,
	})
	_, _ = c.svcCtx.Dao.DialogClient.DialogUpdateUnreadCount(c.ctx, &dialog.TLDialogUpdateUnreadCount{
		UserId:               in.UserId,
		PeerType:             mtproto.PEER_CHANNEL,
		PeerId:               in.PeerId,
		UnreadCount:          wrapperspb.Int32(remainingUnread),
		UnreadMentionsCount:  wrapperspb.Int32(remainingMentions),
		UnreadReactionsCount: wrapperspb.Int32(reactions),
	})
	pts, _ := c.svcCtx.Dao.ChannelStore.SelectPts(c.ctx, in.PeerId)
	updateRead := mtproto.MakeTLUpdateReadChannelInbox(&mtproto.Update{
		ChannelId:        in.PeerId,
		MaxId:            maxId,
		StillUnreadCount: remainingUnread,
		Pts_INT32:        pts,
		PtsCount:         0,
	}).To_Update()
	_, _ = c.svcCtx.Dao.SyncClient.SyncUpdatesNotMe(c.ctx, &sync.TLSyncUpdatesNotMe{
		UserId:        in.UserId,
		PermAuthKeyId: in.AuthKeyId,
		Updates:       mtproto.MakeUpdatesByUpdates(updateRead),
	})
	return mtproto.MakeTLMessagesAffectedMessages(&mtproto.Messages_AffectedMessages{
		Pts:      pts,
		PtsCount: 0,
	}).To_Messages_AffectedMessages(), nil
}

func (c *MsgCore) deleteChannelHistory(in *msg.TLMsgDeleteHistory) (*mtproto.Messages_AffectedHistory, error) {
	m, err := c.loadChannelAll(in.PeerId)
	if err != nil {
		return nil, err
	}
	if !m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}
	forEveryone := in.Revoke && (m.IsCreator(in.UserId) || func() bool {
		p, ok := m.GetChannelParticipant(in.UserId)
		return ok && p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin &&
			p.GetAdminRights().GetDeleteMessages()
	}())
	if forEveryone {
		ids, pts, err := c.svcCtx.Dao.DeleteChannelHistoryForEveryoneV2(c.ctx, in.PeerId, in.MaxId)
		if err != nil {
			return nil, err
		}
		topId, date2, pinnedId := c.channelTopState(in.PeerId)
		for _, userId := range c.channelRecipientIDs(m) {
			c.recountChannelDialog(userId, in.PeerId, topId, date2, topId == 0)
			c.updateChannelDialogPinned(userId, in.PeerId, pinnedId)
		}
		if len(ids) > 0 {
			update := mtproto.MakeTLUpdateDeleteChannelMessages(&mtproto.Update{
				ChannelId: in.PeerId,
				Messages:  ids,
				Pts_INT32: pts,
				PtsCount:  int32(len(ids)),
			}).To_Update()
			c.pushChannelUpdate(m, in.UserId, in.AuthKeyId, update, c.channelUsers(in.UserId, mtproto.MakeTLMessageEmpty(&mtproto.Message{}).To_Message()))
		}
		return mtproto.MakeTLMessagesAffectedHistory(&mtproto.Messages_AffectedHistory{
			Pts:      pts,
			PtsCount: int32(len(ids)),
			Offset:   0,
		}).To_Messages_AffectedHistory(), nil
	}
	pts, err := c.svcCtx.Dao.ClearChannelHistoryForUserV2(c.ctx, in.UserId, in.PeerId, in.MaxId)
	if err != nil {
		return nil, err
	}
	var reactions int32
	if dlg, _ := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
		UserId:   in.UserId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   in.PeerId,
	}); dlg != nil && dlg.Dialog != nil {
		reactions = dlg.Dialog.GetUnreadReactionsCount()
	}
	_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, &dialog.TLDialogInsertOrUpdateDialog{
		UserId:      in.UserId,
		PeerType:    mtproto.PEER_CHANNEL,
		PeerId:      in.PeerId,
		UnreadCount: wrapperspb.Int32(0),
	})
	_, _ = c.svcCtx.Dao.DialogClient.DialogUpdateUnreadCount(c.ctx, &dialog.TLDialogUpdateUnreadCount{
		UserId:               in.UserId,
		PeerType:             mtproto.PEER_CHANNEL,
		PeerId:               in.PeerId,
		UnreadCount:          wrapperspb.Int32(0),
		UnreadMentionsCount:  wrapperspb.Int32(0),
		UnreadReactionsCount: wrapperspb.Int32(reactions),
	})
	return mtproto.MakeTLMessagesAffectedHistory(&mtproto.Messages_AffectedHistory{
		Pts:      pts,
		PtsCount: 0,
		Offset:   0,
	}).To_Messages_AffectedHistory(), nil
}

func (c *MsgCore) readChannelMessageContents(in *msg.TLMsgReadMessageContents) (*mtproto.Messages_AffectedMessages, error) {
	m, err := c.loadChannelAll(in.PeerId)
	if err != nil {
		return nil, err
	}
	if !m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}

	const maxReadIDs = 1000
	if len(in.Id) > maxReadIDs {
		return nil, mtproto.ErrInputRequestInvalid
	}
	ids := make([]int32, 0, len(in.Id))
	mentionIds := make([]int32, 0, len(in.Id))
	for _, content := range in.Id {
		if content == nil || content.Id <= 0 {
			continue
		}
		ids = append(ids, content.Id)
		if content.Mentioned {
			mentionIds = append(mentionIds, content.Id)
		}
	}
	minId, _ := c.svcCtx.Dao.ChannelStore.SelectAvailableMinID(c.ctx, in.PeerId, in.UserId)
	existingIDs, err := c.svcCtx.Dao.ChannelStore.SelectExistingIDs(c.ctx, in.PeerId, minId, ids)
	if err != nil {
		c.Logger.Errorf("msg.readChannelMessageContents - SelectExistingIDs error: %v", err)
		return nil, err
	}
	existingSet := make(map[int32]struct{}, len(existingIDs))
	for _, id := range existingIDs {
		existingSet[id] = struct{}{}
	}
	validMentionIDs := make([]int32, 0, len(mentionIds))
	for _, id := range mentionIds {
		if _, ok := existingSet[id]; ok {
			validMentionIDs = append(validMentionIDs, id)
		}
	}
	mentionedRead := len(validMentionIDs) > 0
	// 按用户记录已读内容，避免一个用户读取后影响其他成员的 media_unread 状态。
	if err = c.svcCtx.Dao.ChannelStore.MarkContentsRead(c.ctx, in.PeerId, in.UserId, existingIDs); err != nil {
		c.Logger.Errorf("msg.readChannelMessageContents - MarkContentsRead error: %v", err)
		return nil, err
	}
	if err = c.svcCtx.Dao.ChannelStore.MarkMentionsRead(c.ctx, in.PeerId, in.UserId, validMentionIDs); err != nil {
		c.Logger.Errorf("msg.readChannelMessageContents - MarkMentionsRead error: %v", err)
		return nil, err
	}

	pts, _ := c.svcCtx.Dao.ChannelStore.SelectPts(c.ctx, in.PeerId)
	if len(existingIDs) == 0 {
		return mtproto.MakeTLMessagesAffectedMessages(&mtproto.Messages_AffectedMessages{
			Pts:      pts,
			PtsCount: 0,
		}).To_Messages_AffectedMessages(), nil
	}
	ids = existingIDs

	dlg, _ := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
		UserId:   in.UserId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   in.PeerId,
	})
	if mentionedRead && dlg != nil && dlg.Dialog != nil {
		remainingMentions, _ := c.svcCtx.Dao.ChannelStore.CountMentions(c.ctx, in.PeerId, in.UserId, minId)
		_, _ = c.svcCtx.Dao.DialogClient.DialogUpdateUnreadCount(c.ctx, &dialog.TLDialogUpdateUnreadCount{
			UserId:               in.UserId,
			PeerType:             mtproto.PEER_CHANNEL,
			PeerId:               in.PeerId,
			UnreadCount:          wrapperspb.Int32(dlg.Dialog.GetUnreadCount()),
			UnreadMentionsCount:  wrapperspb.Int32(remainingMentions),
			UnreadReactionsCount: wrapperspb.Int32(dlg.Dialog.GetUnreadReactionsCount()),
		})
	}

	updateRead := mtproto.MakeTLUpdateReadMessagesContents(&mtproto.Update{
		Messages:  ids,
		Pts_INT32: pts,
		PtsCount:  0,
	}).To_Update()
	_, _ = c.svcCtx.Dao.SyncClient.SyncUpdatesNotMe(c.ctx, &sync.TLSyncUpdatesNotMe{
		UserId:        in.UserId,
		PermAuthKeyId: in.AuthKeyId,
		Updates:       mtproto.MakeUpdatesByUpdates(updateRead),
	})
	return mtproto.MakeTLMessagesAffectedMessages(&mtproto.Messages_AffectedMessages{
		Pts:      pts,
		PtsCount: 0,
	}).To_Messages_AffectedMessages(), nil
}

func (c *MsgCore) channelTopState(channelId int64) (topId int32, date2 int64, pinnedId int32) {
	topId, _ = c.svcCtx.Dao.ChannelStore.MaxActiveMessageID(c.ctx, channelId)
	if topId > 0 {
		if row, _ := c.svcCtx.Dao.ChannelStore.SelectByID(c.ctx, channelId, topId); row != nil {
			date2 = row.Date2
		}
	}
	if ids, _ := c.svcCtx.Dao.ChannelStore.SelectLastTwoPinnedIDs(c.ctx, channelId); len(ids) > 0 {
		pinnedId = ids[0]
	}
	return
}

func (c *MsgCore) updateChannelDialogPinned(userId, channelId int64, pinnedId int32) {
	_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, &dialog.TLDialogInsertOrUpdateDialog{
		UserId:      userId,
		PeerType:    mtproto.PEER_CHANNEL,
		PeerId:      channelId,
		PinnedMsgId: wrapperspb.Int32(pinnedId),
	})
}

func (c *MsgCore) canPinChannelMessages(m *channelpb.MutableChannel, userId int64) bool {
	if m == nil || !m.IsParticipant(userId) {
		return false
	}
	if m.IsCreator(userId) {
		return true
	}
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	return p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin &&
		p.GetAdminRights().GetPinMessages()
}

var _ = channelmsg.MarshalMessage
