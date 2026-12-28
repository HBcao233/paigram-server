// Copyright (c) 2021-present,  Teamgram Studio (https://teamgram.io).
//  All rights reserved.
//
// Author: teamgramio (teamgram.io@gmail.com)
//

package dao

import (
	"context"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/message/internal/dal/dataobject"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
	"github.com/zeromicro/go-zero/core/logx"
)

// GetOffsetIdBackwardHistoryMessages offset
func (d *Dao) GetOffsetIdBackwardHistoryMessages(ctx context.Context, userId int64, peer *mtproto.PeerUtil, offsetId, minId, maxId, limit int32, hash int64) (messages []*mtproto.MessageBox) {
	switch peer.PeerType {
	case mtproto.PEER_SELF, mtproto.PEER_USER, mtproto.PEER_CHAT:
		var (
			did = mtproto.MakeDialogId(userId, peer.PeerType, peer.PeerId)
		)

		rList, _ := d.MessagesDAO.SelectBackwardByOffsetIdLimitWithCB(
			ctx,
			userId,
			did.A,
			did.B,
			offsetId,
			limit,
			func(sz, i int, v *dataobject.MessagesDO) {
				messages = append(messages, d.MakeMessageBox(ctx, userId, v))
			})
		_ = rList
	case mtproto.PEER_CHANNEL:
		minId = d.channelHistoryMinId(ctx, userId, peer.PeerId, minId)
		rows, err := d.ChannelStore.BackwardByOffsetID(ctx, peer.PeerId, offsetId, minId, maxId, limit)
		if err != nil {
			logChannelError(ctx, "GetOffsetIdBackwardHistoryMessages", peer.PeerId, err)
		}
		messages = append(messages, d.channelMessageBoxes(ctx, userId, peer.PeerId, rows)...)
	}

	messages = mtproto.ToSafeMessageBoxList(messages)
	return
}

func (d *Dao) GetOffsetIdForwardHistoryMessages(ctx context.Context, userId int64, peer *mtproto.PeerUtil, offsetId, minId, maxId, limit int32, hash int64) (messages []*mtproto.MessageBox) {
	switch peer.PeerType {
	case mtproto.PEER_SELF, mtproto.PEER_USER, mtproto.PEER_CHAT:
		var (
			did = mtproto.MakeDialogId(userId, peer.PeerType, peer.PeerId)
		)

		rList, _ := d.MessagesDAO.SelectForwardByOffsetIdLimitWithCB(
			ctx,
			userId,
			did.A,
			did.B,
			offsetId,
			limit,
			func(sz, i int, v *dataobject.MessagesDO) {
				messages = append(messages, d.MakeMessageBox(ctx, userId, v))
			})
		_ = rList
	case mtproto.PEER_CHANNEL:
		minId = d.channelHistoryMinId(ctx, userId, peer.PeerId, minId)
		rows, err := d.ChannelStore.ForwardByOffsetID(ctx, peer.PeerId, offsetId, minId, maxId, limit)
		if err != nil {
			logChannelError(ctx, "GetOffsetIdForwardHistoryMessages", peer.PeerId, err)
		}
		messages = append(messages, d.channelMessageBoxes(ctx, userId, peer.PeerId, rows)...)
	}

	messages = mtproto.ToSafeMessageBoxList(messages)
	return
}

func (d *Dao) GetOffsetDateBackwardHistoryMessages(ctx context.Context, userId int64, peer *mtproto.PeerUtil, offsetDate, minId, maxId, limit int32, hash int64) (messages []*mtproto.MessageBox) {
	switch peer.PeerType {
	case mtproto.PEER_SELF, mtproto.PEER_USER, mtproto.PEER_CHAT:
		var (
			did = mtproto.MakeDialogId(userId, peer.PeerType, peer.PeerId)
		)

		rList, _ := d.MessagesDAO.SelectBackwardByOffsetDateLimitWithCB(
			ctx,
			userId,
			did.A,
			did.B,
			int64(offsetDate),
			limit,
			func(sz, i int, v *dataobject.MessagesDO) {
				messages = append(messages, d.MakeMessageBox(ctx, userId, v))
			})
		_ = rList
	case mtproto.PEER_CHANNEL:
		minId = d.channelHistoryMinId(ctx, userId, peer.PeerId, minId)
		rows, err := d.ChannelStore.BackwardByOffsetDate(ctx, peer.PeerId, offsetDate, minId, maxId, limit)
		if err != nil {
			logChannelError(ctx, "GetOffsetDateBackwardHistoryMessages", peer.PeerId, err)
		}
		messages = append(messages, d.channelMessageBoxes(ctx, userId, peer.PeerId, rows)...)
	}

	messages = mtproto.ToSafeMessageBoxList(messages)
	return
}

func (d *Dao) GetOffsetDateForwardHistoryMessages(ctx context.Context, userId int64, peer *mtproto.PeerUtil, offsetDate, minId, maxId, limit int32, hash int64) (messages []*mtproto.MessageBox) {
	switch peer.PeerType {
	case mtproto.PEER_SELF, mtproto.PEER_USER, mtproto.PEER_CHAT:
		var (
			did = mtproto.MakeDialogId(userId, peer.PeerType, peer.PeerId)
		)

		rList, _ := d.MessagesDAO.SelectForwardByOffsetDateLimitWithCB(
			ctx,
			userId,
			did.A,
			did.B,
			int64(offsetDate),
			limit,
			func(sz, i int, v *dataobject.MessagesDO) {
				messages = append(messages, d.MakeMessageBox(ctx, userId, v))
			})
		_ = rList
	case mtproto.PEER_CHANNEL:
		minId = d.channelHistoryMinId(ctx, userId, peer.PeerId, minId)
		rows, err := d.ChannelStore.ForwardByOffsetDate(ctx, peer.PeerId, offsetDate, minId, maxId, limit)
		if err != nil {
			logChannelError(ctx, "GetOffsetDateForwardHistoryMessages", peer.PeerId, err)
		}
		messages = append(messages, d.channelMessageBoxes(ctx, userId, peer.PeerId, rows)...)
	}

	messages = mtproto.ToSafeMessageBoxList(messages)
	return
}

// GetOffsetIdBackwardUnreadMentions GetOffsetIdBackwardUnreadMentions
func (d *Dao) GetOffsetIdBackwardUnreadMentions(ctx context.Context, userId int64, peer *mtproto.PeerUtil, offsetId, minId, maxId, limit int32) (messages []*mtproto.MessageBox) {
	switch peer.PeerType {
	case mtproto.PEER_CHAT:
		var (
			did = mtproto.MakeDialogId(userId, peer.PeerType, peer.PeerId)
		)

		rList, _ := d.MessagesDAO.SelectBackwardUnreadMentionsByOffsetIdLimitWithCB(
			ctx,
			userId,
			did.A,
			did.B,
			offsetId,
			limit,
			func(sz, i int, v *dataobject.MessagesDO) {
				messages = append(messages, d.MakeMessageBox(ctx, userId, v))
			})
		_ = rList
	case mtproto.PEER_CHANNEL:
		minId = d.channelHistoryMinId(ctx, userId, peer.PeerId, minId)
		rows, err := d.ChannelStore.MentionedUnread(ctx, peer.PeerId, minId, offsetId, maxId, limit, false)
		if err != nil {
			logChannelError(ctx, "GetOffsetIdBackwardUnreadMentions", peer.PeerId, err)
		}
		for i := range rows {
			msg := channelmsg.UnmarshalMessage(rows[i].MessageData)
			if !channelmsg.MessageMentionsUser(msg, userId) {
				continue
			}
			messages = append(messages, d.channelMessageBox(ctx, userId, peer.PeerId, &rows[i], nil))
		}
	}
	return
}

func (d *Dao) GetOffsetIdForwardUnreadMentions(ctx context.Context, userId int64, peer *mtproto.PeerUtil, offsetId, minId, maxId, limit int32) (messages []*mtproto.MessageBox) {
	switch peer.PeerType {
	case mtproto.PEER_CHAT:
		var (
			did = mtproto.MakeDialogId(userId, peer.PeerType, peer.PeerId)
		)

		rList, _ := d.MessagesDAO.SelectForwardUnreadMentionsByOffsetIdLimitWithCB(
			ctx,
			userId,
			did.A,
			did.B,
			offsetId,
			limit,
			func(sz, i int, v *dataobject.MessagesDO) {
				messages = append(messages, d.MakeMessageBox(ctx, userId, v))
			})
		_ = rList
	case mtproto.PEER_CHANNEL:
		minId = d.channelHistoryMinId(ctx, userId, peer.PeerId, minId)
		rows, err := d.ChannelStore.MentionedUnread(ctx, peer.PeerId, minId, offsetId, maxId, limit, true)
		if err != nil {
			logChannelError(ctx, "GetOffsetIdForwardUnreadMentions", peer.PeerId, err)
		}
		for i := range rows {
			msg := channelmsg.UnmarshalMessage(rows[i].MessageData)
			if !channelmsg.MessageMentionsUser(msg, userId) {
				continue
			}
			messages = append(messages, d.channelMessageBox(ctx, userId, peer.PeerId, &rows[i], nil))
		}
	}
	return
}

func (d *Dao) channelMessageBoxes(ctx context.Context, userId, channelId int64, rows []channelmsg.MessageDO) []*mtproto.MessageBox {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]int32, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].Id)
	}
	readSet, err := d.ChannelStore.SelectReadContentIDs(ctx, channelId, userId, ids)
	if err != nil {
		logChannelError(ctx, "SelectReadContentIDs", channelId, err)
		readSet = nil
	}
	boxes := make([]*mtproto.MessageBox, 0, len(rows))
	for i := range rows {
		boxes = append(boxes, d.channelMessageBox(ctx, userId, channelId, &rows[i], readSet))
	}
	return boxes
}

func (d *Dao) channelMessageBox(ctx context.Context, userId, channelId int64, row *channelmsg.MessageDO, readSet map[int32]struct{}) *mtproto.MessageBox {
	box := channelmsg.MakeMessageBox(userId, row)
	if box != nil && box.Message != nil {
		if _, ok := readSet[row.Id]; ok {
			box.Message.MediaUnread = false
			box.MediaUnread = false
		}
	}
	return box
}

func (d *Dao) channelHistoryMinId(ctx context.Context, userId, channelId int64, minId int32) int32 {
	availableMinId, err := d.ChannelStore.SelectAvailableMinID(ctx, channelId, userId)
	if err == nil && availableMinId > minId {
		return availableMinId
	}
	return minId
}

func logChannelError(ctx context.Context, method string, channelId int64, err error) {
	if err == nil {
		return
	}
	logx.WithContext(ctx).Errorf("%s - channel %d error: %v", method, channelId, err)
}
