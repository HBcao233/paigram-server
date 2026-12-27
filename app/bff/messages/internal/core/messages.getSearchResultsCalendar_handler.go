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

// MessagesGetSearchResultsCalendar
// messages.getSearchResultsCalendar#49f0bde9 peer:InputPeer filter:MessagesFilter offset_id:int offset_date:int = messages.SearchResultsCalendar;
func (c *MessagesCore) MessagesGetSearchResultsCalendar(in *mtproto.TLMessagesGetSearchResultsCalendar) (*mtproto.Messages_SearchResultsCalendar, error) {
	peer := mtproto.FromInputPeer2(c.MD.UserId, in.GetPeer())
	if peer.IsChannel() {
		if _, err := c.loadParticipantChannel(peer.PeerId); err != nil {
			return nil, err
		}
	} else if peer.PeerType == mtproto.PEER_CHAT {
		if err := c.ensureChatNotMigrated(peer.PeerId); err != nil {
			return nil, err
		}
	} else if peer.PeerType != mtproto.PEER_SELF && peer.PeerType != mtproto.PEER_USER {
		return nil, mtproto.ErrPeerIdInvalid
	}
	return mtproto.MakeTLMessagesSearchResultsCalendar(&mtproto.Messages_SearchResultsCalendar{
		Inexact:  false,
		Count:    0,
		MinDate:  0,
		MinMsgId: 0,
		Periods:  []*mtproto.SearchResultsCalendarPeriod{},
		Messages: []*mtproto.Message{},
		Chats:    []*mtproto.Chat{},
		Users:    []*mtproto.User{},
	}).To_Messages_SearchResultsCalendar(), nil
}
