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
		for i := range rows {
			messages = append(messages, channelmsg.MakeMessageBox(userId, &rows[i]))
		}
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
		for i := range rows {
			messages = append(messages, channelmsg.MakeMessageBox(userId, &rows[i]))
		}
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
		for i := range rows {
			messages = append(messages, channelmsg.MakeMessageBox(userId, &rows[i]))
		}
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
		for i := range rows {
			messages = append(messages, channelmsg.MakeMessageBox(userId, &rows[i]))
		}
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
			messages = append(messages, channelmsg.MakeMessageBox(userId, &rows[i]))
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
			messages = append(messages, channelmsg.MakeMessageBox(userId, &rows[i]))
		}
	}
	return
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
