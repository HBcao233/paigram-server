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
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// MessagesReadMentions
// messages.readMentions#f0189d3 peer:InputPeer = messages.AffectedHistory;
func (c *MessagesCore) MessagesReadMentions(in *mtproto.TLMessagesReadMentions) (*mtproto.Messages_AffectedHistory, error) {
	peer := mtproto.FromInputPeer2(c.MD.UserId, in.GetPeer())
	pts := c.svcCtx.Dao.IDGenClient2.CurrentPtsId(c.ctx, c.MD.UserId)
	if peer.IsChannel() {
		if _, err := c.loadParticipantChannel(peer.PeerId); err != nil {
			return nil, err
		}
		dlg, _ := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
			UserId:   c.MD.UserId,
			PeerType: mtproto.PEER_CHANNEL,
			PeerId:   peer.PeerId,
		})
		var reactions int32
		if dlg != nil && dlg.Dialog != nil {
			reactions = dlg.Dialog.GetUnreadReactionsCount()
		}
		_, _ = c.svcCtx.Dao.DialogClient.DialogUpdateUnreadCount(c.ctx, &dialog.TLDialogUpdateUnreadCount{
			UserId:               c.MD.UserId,
			PeerType:             mtproto.PEER_CHANNEL,
			PeerId:               peer.PeerId,
			UnreadCount:          wrapperspb.Int32(0),
			UnreadMentionsCount:  wrapperspb.Int32(0),
			UnreadReactionsCount: wrapperspb.Int32(reactions),
		})
	}
	return mtproto.MakeTLMessagesAffectedHistory(&mtproto.Messages_AffectedHistory{
		Pts:      pts,
		PtsCount: 0,
		Offset:   0,
	}).To_Messages_AffectedHistory(), nil
}
