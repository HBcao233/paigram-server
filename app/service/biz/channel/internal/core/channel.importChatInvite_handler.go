package core

import (
	"errors"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelImportChatInvite(in *channelpb.TLChannelImportChatInvite) (*channelpb.MutableChannel, error) {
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
	now := unixNow()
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
		c.Logger.Errorf("channel.importChatInvite - load channel %d error: %v", invite.ChannelId, err)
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
		return c.loadMutableChannel(invite.ChannelId, in.SelfId)
	}
	if invite.RequestNeeded {
		var alreadyParticipant bool
		err = c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
			if err2 := c.lockActiveChannelTx(tx, invite.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
			existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, invite.ChannelId, in.SelfId)
			if err2 != nil {
				result.Err = err2
				return
			}
			if existing != nil {
				if existing.ParticipantType == mtproto.ChatMemberBanned && existing.State != mtproto.ChatMemberStateNormal {
					result.Err = mtproto.ErrChatWriteForbidden
					return
				}
				if existing.State == mtproto.ChatMemberStateNormal {
					alreadyParticipant = true
					return
				}
			}
			created, err2 := c.ensureJoinRequestPendingTx(tx, invite.ChannelId, in.SelfId, invite.Id, now)
			if err2 != nil {
				result.Err = err2
				return
			}
			if created {
				rowsAffected, err2 := c.svcCtx.Dao.ChannelInvitesDAO.IncrementUsage2Tx(tx, hash, now)
				if err2 != nil {
					result.Err = err2
					return
				}
				if rowsAffected == 0 {
					result.Err = mtproto.ErrInviteHashExpired
					return
				}
				if _, err2 = c.svcCtx.Dao.ChannelInvitesDAO.IncrementRequestedTx(tx, invite.Id); err2 != nil {
					result.Err = err2
					return
				}
			}
		})
		if err != nil {
			return nil, err
		}
		if alreadyParticipant {
			return c.loadMutableChannel(invite.ChannelId, in.SelfId)
		}
		return nil, mtproto.ErrInviteRequestSent
	}

	err = c.execTx(c.channelCacheKeys(invite.ChannelId, in.SelfId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if err2 := c.lockActiveChannelTx(tx, invite.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, invite.ChannelId, in.SelfId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if existing != nil {
			if existing.ParticipantType == mtproto.ChatMemberBanned && existing.State != mtproto.ChatMemberStateNormal {
				result.Err = mtproto.ErrChatWriteForbidden
				return
			}
			if existing.State == mtproto.ChatMemberStateNormal {
				return
			}
		}
		rowsAffected, err2 := c.svcCtx.Dao.ChannelInvitesDAO.IncrementUsage2Tx(tx, hash, now)
		if err2 != nil {
			result.Err = err2
			return
		}
		if rowsAffected == 0 {
			result.Err = mtproto.ErrInviteHashExpired
			return
		}
		do := c.makeParticipantDO(invite.ChannelId, in.SelfId, mtproto.ChatMemberNormal, invite.AdminId, false, 0, now)
		if _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.InsertOrUpdateTx(tx, do); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 = c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountDeltaTx(tx, 1, now, invite.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		var pts int32
		pts, err2 = c.bumpPtsTx(tx, invite.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if err2 = c.appendChannelUpdateTx(tx, invite.ChannelId, pts, in.SelfId, in.SelfId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(invite.ChannelId, in.SelfId)
}
