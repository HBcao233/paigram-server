package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelImportChatInvite(in *channelpb.TLChannelImportChatInvite) (*channelpb.MutableChannel, error) {
	hash := channelpb.GetInviteHashByLink(in.Hash)
	invite, err := c.svcCtx.Dao.ChannelInvitesDAO.SelectByLink(c.ctx, hash)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, mtproto.ErrInviteHashInvalid
	}
	now := unixNow()
	if invite.Revoked || (invite.ExpireDate != 0 && now > invite.ExpireDate) {
		return nil, mtproto.ErrInviteHashExpired
	}
	if invite.UsageLimit > 0 && invite.Usage2 >= invite.UsageLimit {
		return nil, mtproto.ErrInviteHashExpired
	}

	m, err := c.loadMutableChannel(invite.ChannelId, in.SelfId)
	if err != nil {
		return nil, mtproto.ErrInviteHashInvalid
	}
	if m.IsParticipant(in.SelfId) {
		return m, nil
	}

	err = c.execTx(c.channelCacheKeys(invite.ChannelId, in.SelfId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		do := c.makeParticipantDO(invite.ChannelId, in.SelfId, mtproto.ChatMemberNormal, invite.AdminId, false, 0, now)
		if _, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.InsertOrUpdateTx(tx, do); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountTx(tx, m.Channel.GetParticipantsCount_INT32()+1, now, invite.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		if err2 := c.svcCtx.Dao.ChannelInvitesDAO.IncrementUsage2(c.ctx, hash); err2 != nil {
			result.Err = err2
			return
		}
		c.bumpPtsTx(tx, invite.ChannelId)
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(invite.ChannelId)
}
