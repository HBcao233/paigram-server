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
	msgpb "github.com/teamgram/teamgram-server/app/messenger/msg/msg/msg"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	messagepb "github.com/teamgram/teamgram-server/app/service/biz/message/message"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// MessagesReadMentions
// messages.readMentions#f0189d3 peer:InputPeer = messages.AffectedHistory;
func (c *MessagesCore) MessagesReadMentions(in *mtproto.TLMessagesReadMentions) (*mtproto.Messages_AffectedHistory, error) {
	peer := mtproto.FromInputPeer2(c.MD.UserId, in.GetPeer())
	pts := c.svcCtx.Dao.IDGenClient2.CurrentPtsId(c.ctx, c.MD.UserId)
	switch peer.PeerType {
	case mtproto.PEER_CHANNEL:
		if _, err := c.loadParticipantChannel(peer.PeerId); err != nil {
			return nil, err
		}
	case mtproto.PEER_CHAT:
		if err := c.ensureChatNotMigrated(peer.PeerId); err != nil {
			return nil, err
		}
	case mtproto.PEER_SELF, mtproto.PEER_USER:
		return mtproto.MakeTLMessagesAffectedHistory(&mtproto.Messages_AffectedHistory{
			Pts:      pts,
			PtsCount: 0,
			Offset:   0,
		}).To_Messages_AffectedHistory(), nil
	default:
		return nil, mtproto.ErrPeerIdInvalid
	}

	offsetId := int32(0)
	for {
		mentions, err := c.svcCtx.Dao.MessageClient.MessageGetUnreadMentions(c.ctx, &messagepb.TLMessageGetUnreadMentions{
			UserId:    c.MD.UserId,
			PeerType:  peer.PeerType,
			PeerId:    peer.PeerId,
			OffsetId:  offsetId,
			AddOffset: 0,
			Limit:     100,
			MinId:     0,
			MaxInt:    0,
		})
		if err != nil {
			return nil, err
		}
		if mentions == nil || len(mentions.Datas) == 0 {
			break
		}
		contents := make([]*msgpb.ContentMessage, 0, len(mentions.Datas))
		minId := int32(0)
		for _, box := range mentions.Datas {
			if box == nil || box.MessageId <= 0 {
				continue
			}
			if minId == 0 || box.MessageId < minId {
				minId = box.MessageId
			}
			contents = append(contents, &msgpb.ContentMessage{
				Id:              box.MessageId,
				SendUserId:      box.SenderUserId,
				DialogMessageId: box.GetDialogMessageId(),
				Mentioned:       true,
			})
		}
		if len(contents) == 0 {
			break
		}
		if _, err = c.svcCtx.Dao.MsgClient.MsgReadMessageContents(c.ctx, &msgpb.TLMsgReadMessageContents{
			UserId:    c.MD.UserId,
			AuthKeyId: c.MD.PermAuthKeyId,
			PeerType:  peer.PeerType,
			PeerId:    peer.PeerId,
			Id:        contents,
		}); err != nil {
			return nil, err
		}
		if minId <= 1 {
			break
		}
		offsetId = minId
	}

	if peer.PeerType == mtproto.PEER_CHANNEL {
		dlg, _ := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
			UserId:   c.MD.UserId,
			PeerType: mtproto.PEER_CHANNEL,
			PeerId:   peer.PeerId,
		})
		if dlg != nil && dlg.Dialog != nil {
			remaining, _ := c.svcCtx.Dao.MessageClient.MessageGetUnreadMentionsCount(c.ctx, &messagepb.TLMessageGetUnreadMentionsCount{
				UserId:   c.MD.UserId,
				PeerType: mtproto.PEER_CHANNEL,
				PeerId:   peer.PeerId,
			})
			remainingMentions := int32(0)
			if remaining != nil {
				remainingMentions = remaining.GetV()
			}
			_, _ = c.svcCtx.Dao.DialogClient.DialogUpdateUnreadCount(c.ctx, &dialog.TLDialogUpdateUnreadCount{
				UserId:               c.MD.UserId,
				PeerType:             mtproto.PEER_CHANNEL,
				PeerId:               peer.PeerId,
				UnreadCount:          wrapperspb.Int32(dlg.Dialog.GetUnreadCount()),
				UnreadMentionsCount:  wrapperspb.Int32(remainingMentions),
				UnreadReactionsCount: wrapperspb.Int32(dlg.Dialog.GetUnreadReactionsCount()),
			})
		}
	}
	return mtproto.MakeTLMessagesAffectedHistory(&mtproto.Messages_AffectedHistory{
		Pts:      pts,
		PtsCount: 0,
		Offset:   0,
	}).To_Messages_AffectedHistory(), nil
}
