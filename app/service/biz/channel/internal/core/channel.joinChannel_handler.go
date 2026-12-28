package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelJoinChannel(in *channelpb.TLChannelJoinChannel) (*channelpb.MutableChannel, error) {
	if in.UserId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	m, err := c.loadMutableChannel(in.ChannelId, in.UserId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if m.IsBanned(in.UserId) {
		return nil, mtproto.ErrChatWriteForbidden
	}
	if m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrUserAlreadyParticipant
	}
	now := unixNow()
	if m.JoinRequest() {
		var alreadyParticipant bool
		err = c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
			if err2 := c.lockActiveChannelTx(tx, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
			existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, in.ChannelId, in.UserId)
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
			if _, err2 = c.ensureJoinRequestPendingTx(tx, in.ChannelId, in.UserId, 0, now); err2 != nil {
				result.Err = err2
				return
			}
		})
		if err != nil {
			return nil, err
		}
		if alreadyParticipant {
			return c.loadMutableChannel(in.ChannelId, in.UserId)
		}
		return nil, mtproto.ErrInviteRequestSent
	}

	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if err2 := c.lockActiveChannelTx(tx, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, in.ChannelId, in.UserId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if existing != nil {
			if existing.ParticipantType == mtproto.ChatMemberBanned {
				result.Err = mtproto.ErrChatWriteForbidden
				return
			}
			if existing.State == mtproto.ChatMemberStateNormal {
				result.Err = mtproto.ErrUserAlreadyParticipant
				return
			}
		}
		do := c.makeParticipantDO(in.ChannelId, in.UserId, mtproto.ChatMemberNormal, 0, false, 0, now)
		if _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.InsertOrUpdateTx(tx, do); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 = c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountDeltaTx(tx, 1, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		var pts int32
		pts, err2 = c.bumpPtsTx(tx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if err2 = c.appendChannelUpdateTx(tx, in.ChannelId, pts, in.UserId, in.UserId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId, in.UserId)
}
