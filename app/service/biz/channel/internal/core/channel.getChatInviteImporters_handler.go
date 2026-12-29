package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
)

// ChannelGetChatInviteImporters
// chat.getChatInviteImporters flags:# self_id:long chat_id:long requested:flags.0?true link:flags.1?string q:flags.2?string offset_date:int offset_user:long limit:int = Vector<ChatInviteImporter>;
func (c *ChannelCore) ChannelGetChatInviteImporters(in *chatpb.TLChatGetChatInviteImporters) (*chatpb.Vector_ChatInviteImporter, error) {
	limit := in.GetLimit()
	if limit <= 0 {
		limit = 50
	}

	m, err := c.loadMutableChannel(in.ChatId, in.SelfId)
	if err != nil {
		c.Logger.Errorf("channel.getChatInviteImporters - loadMutableChannel error: %v", err)
		return nil, mtproto.ErrPeerIdInvalid
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.CanInvite(in.SelfId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	rImporters := make([]*mtproto.ChatInviteImporter, 0)

	// 目前 channel 只记录了通过邀请链接产生的加入申请，未记录链接加入者的归属信息。
	// 非 requested 的查询返回空列表，避免客户端因 PEER_ID_INVALID 无法打开邀请链接页面。
	if !in.GetRequested() {
		return &chatpb.Vector_ChatInviteImporter{
			Datas: rImporters,
		}, nil
	}

	var inviteId int64
	if link := in.GetLink().GetValue(); link != "" {
		hash := channelpb.GetInviteHashByLink(link)
		invite, err2 := c.selectChannelInviteByLink(hash)
		if err2 != nil {
			c.Logger.Errorf("channel.getChatInviteImporters - selectChannelInviteByLink error: %v", err2)
			return nil, err2
		}
		if invite == nil || invite.ChannelId != in.ChatId {
			return &chatpb.Vector_ChatInviteImporter{
				Datas: rImporters,
			}, nil
		}
		inviteId = invite.Id
	}

	// TODO: 支持按 q 过滤用户名/昵称
	doList, err := c.svcCtx.Dao.ChannelJoinRequestsDAO.SelectPendingByChannel(c.ctx, in.ChatId, inviteId)
	if err != nil {
		c.Logger.Errorf("channel.getChatInviteImporters - SelectPendingByChannel error: %v", err)
		return nil, err
	}

	for i := range doList {
		v := &doList[i]
		rImporters = append(rImporters, mtproto.MakeTLChatInviteImporter(&mtproto.ChatInviteImporter{
			Requested:  true,
			UserId:     v.UserId,
			Date:       int32(v.Date2),
			About:      nil,
			ApprovedBy: nil,
		}).To_ChatInviteImporter())
	}

	offset := 0
	if in.OffsetUser != 0 {
		for i, v := range rImporters {
			if v.UserId == in.OffsetUser && (in.OffsetDate == 0 || v.Date == in.OffsetDate) {
				offset = i + 1
				break
			}
		}
	}
	if offset >= len(rImporters) {
		rImporters = rImporters[0:0]
	} else if len(rImporters) > offset+int(limit) {
		rImporters = rImporters[offset : offset+int(limit)]
	} else {
		rImporters = rImporters[offset:]
	}

	return &chatpb.Vector_ChatInviteImporter{
		Datas: rImporters,
	}, nil
}
