/*
 * Created from 'scheme.tl' by 'mtprotoc'
 *
 * Copyright (c) 2021-present,  Teamgram Studio (https://teamgram.io).
 *  All rights reserved.
 *
 * Author: teamgramio (teamgram.io@gmail.com)
 */

package core

import (
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/message/message"
)

// MessageGetSearchCounter
// message.getSearchCounter user_id:long peer_type:int peer_id:long media_type:int = Int32;
func (c *MessageCore) MessageGetSearchCounter(in *message.TLMessageGetSearchCounter) (*mtproto.Int32, error) {
	var sz int32
	if in.PeerType == mtproto.PEER_CHANNEL {
		minId := c.channelMinId(in.UserId, in.PeerId, 0)
		var err error
		sz, err = c.svcCtx.Dao.ChannelStore.CountMessages(
			c.ctx, in.PeerId, minId, channelMediaPredicates(in.MediaType))
		if err != nil {
			c.Logger.Errorf("message.getSearchCounter - error: %v", err)
			return nil, err
		}
	} else {
		dialogId := mtproto.MakeDialogId(in.UserId, in.PeerType, in.PeerId)
		sz = int32(c.svcCtx.Dao.CommonDAO.CalcSize(
			c.ctx,
			c.svcCtx.Dao.MessagesDAO.CalcTableName(in.UserId),
			map[string]interface{}{
				"user_id":             in.UserId,
				"dialog_id1":          dialogId.A,
				"dialog_id2":          dialogId.B,
				"message_filter_type": in.MediaType,
				"deleted":             0,
			}))
	}

	return &mtproto.Int32{
		V: sz,
	}, nil
}
