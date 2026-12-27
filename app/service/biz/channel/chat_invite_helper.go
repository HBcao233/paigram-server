// Copyright (c) 2026-present, Teamgram Authors.
// All rights reserved.
//
// Author: teamgramio (teamgram.io@gmail.com)

package channel_helper

import (
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/pkg/env2"
)

func MakeChannelInviteExported(invite *mtproto.ExportedChatInvite, link string, date int32) *mtproto.ExportedChatInvite {
	if invite == nil {
		invite = &mtproto.ExportedChatInvite{}
	}
	invite.Link = "https://" + env2.TDotMe + "/+" + link
	invite.Date = date
	return mtproto.MakeTLChatInviteExported(invite).To_ExportedChatInvite()
}
