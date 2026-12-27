package core

import (
	"errors"
	"time"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelCheckChatInvite(in *channelpb.TLChannelCheckChatInvite) (*mtproto.ChatInvite, error) {
	if in.SelfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	hash := channelpb.GetInviteHashByLink(in.Hash)
	invite, err := c.svcCtx.Dao.ChannelInvitesDAO.SelectByLink(c.ctx, hash)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, mtproto.ErrInviteHashInvalid
	}
	now := time.Now().Unix()
	if invite.Revoked ||
		(invite.ExpireDate != 0 && now > invite.ExpireDate) ||
		(invite.StartDate != 0 && now < invite.StartDate) {
		return nil, mtproto.ErrInviteHashExpired
	}
	if invite.UsageLimit > 0 && invite.Usage2 >= invite.UsageLimit {
		return nil, mtproto.ErrInviteHashExpired
	}

	m, err := c.loadMutableChannel(invite.ChannelId, in.SelfId, invite.AdminId)
	if err != nil {
		if errors.Is(err, mtproto.ErrChannelInvalid) {
			return nil, mtproto.ErrInviteHashInvalid
		}
		c.Logger.Errorf("channel.checkChatInvite - load channel %d error: %v", invite.ChannelId, err)
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		if errors.Is(err, mtproto.ErrChannelInvalid) {
			return nil, mtproto.ErrInviteHashInvalid
		}
		return nil, err
	}
	if invite.AdminId != 0 {
		admin, ok := m.GetChannelParticipant(invite.AdminId)
		if !ok || admin == nil || !m.CanInvite(invite.AdminId) {
			return nil, mtproto.ErrInviteHashExpired
		}
	}
	if m.IsBanned(in.SelfId) {
		return nil, mtproto.ErrChatWriteForbidden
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
