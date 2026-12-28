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
)

// MessagesGetSearchResultsPositions
// messages.getSearchResultsPositions#6e9583a3 peer:InputPeer filter:MessagesFilter offset_id:int limit:int = messages.SearchResultsPositions;
func (c *MessagesCore) MessagesGetSearchResultsPositions(in *mtproto.TLMessagesGetSearchResultsPositions) (*mtproto.Messages_SearchResultsPositions, error) {
	peer := mtproto.FromInputPeer2(c.MD.UserId, in.GetPeer())
	if peer.IsChannel() {
		if _, err := c.loadParticipantChannel(peer.PeerId); err != nil {
			return nil, err
		}
		limit := in.GetLimit()
		if limit <= 0 || limit > 100 {
			limit = 100
		}
		boxes := c.getChannelSearchBoxes(peer.PeerId, in.GetFilter(), in.GetOffsetId(), limit)
		positions := make([]*mtproto.SearchResultsPosition, 0, len(boxes))
		for i, box := range boxes {
			if box == nil || box.Message == nil {
				continue
			}
			positions = append(positions, &mtproto.SearchResultsPosition{
				MsgId:  box.MessageId,
				Date:   box.Message.GetDate(),
				Offset: int32(i),
			})
		}
		return mtproto.MakeTLMessagesSearchResultsPositions(&mtproto.Messages_SearchResultsPositions{
			Count:     c.getChannelSearchCount(peer.PeerId, in.GetFilter()),
			Positions: positions,
		}).To_Messages_SearchResultsPositions(), nil
	}
	return mtproto.MakeTLMessagesSearchResultsPositions(&mtproto.Messages_SearchResultsPositions{
		Count:     0,
		Positions: []*mtproto.SearchResultsPosition{},
	}).To_Messages_SearchResultsPositions(), nil
}
