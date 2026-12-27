package core

import (
	"time"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelCheckChatInvite(in *channelpb.TLChannelCheckChatInvite) (*mtproto.ChatInvite, error) {
	hash := channelpb.GetInviteHashByLink(in.Hash)
	invite, err := c.svcCtx.Dao.ChannelInvitesDAO.SelectByLink(c.ctx, hash)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, mtproto.ErrInviteHashInvalid
	}
	if invite.Revoked {
		return nil, mtproto.ErrInviteHashExpired
	}
	if invite.ExpireDate != 0 && time.Now().Unix() > invite.ExpireDate {
		return nil, mtproto.ErrInviteHashExpired
	}
	if invite.UsageLimit > 0 && invite.Usage2 >= invite.UsageLimit {
		return nil, mtproto.ErrInviteHashExpired
	}

	m, err := c.loadMutableChannel(invite.ChannelId)
	if err != nil {
		return nil, mtproto.ErrInviteHashInvalid
	}

	if m.IsParticipant(in.SelfId) {
		return mtproto.MakeTLChatInviteAlready(&mtproto.ChatInvite{
			Chat: m.ToUnsafeChannel(in.SelfId),
		}).To_ChatInvite(), nil
	}

	full := m.ToChannelFull(in.SelfId)
	return mtproto.MakeTLChatInvite(&mtproto.ChatInvite{
		Channel:           true,
		Broadcast:         m.Broadcast(),
		Megagroup:         m.Megagroup(),
		RequestNeeded:     invite.RequestNeeded,
		Title:             m.Title(),
		About:             mtproto.MakeFlagsString(full.GetAbout()),
		Photo:             full.GetChatPhoto(),
		ParticipantsCount: m.Channel.GetParticipantsCount_INT32(),
	}).To_ChatInvite(), nil
}
