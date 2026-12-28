package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditBanned(in *channelpb.TLChannelEditBanned) (*channelpb.MutableChannel, error) {
	if in.OperatorId <= 0 || in.UserId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	if in.OperatorId == in.UserId {
		return nil, mtproto.ErrChatAdminRequired
	}
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId, in.UserId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.CanBanUsers(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	target, ok := m.GetChannelParticipant(in.UserId)
	if !ok {
		return nil, mtproto.ErrUserNotParticipant
	}
	if target.GetPredicateName() == mtproto.Predicate_channelParticipantCreator ||
		(target.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin && !m.IsCreator(in.OperatorId)) {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	var bannedRights int64
	noBanRights := in.BannedRights == nil || in.BannedRights.NoBanRights()
	if !noBanRights {
		bannedRights = int64(in.BannedRights.ToBannedRights())
	}
	// 禁止查看消息才视为封禁/踢出；仅禁止发言、发媒体等属于限制，成员仍留在频道中。
	isBan := !noBanRights && in.BannedRights.GetViewMessages()
	if noBanRights || !isBan {
		// 保留限制类 banned_rights；完全解封/解限时清空。
		if noBanRights {
			bannedRights = 0
		}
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
		if existing == nil {
			result.Err = mtproto.ErrUserNotParticipant
			return
		}
		if existing.ParticipantType == mtproto.ChatMemberCreator ||
			(existing.ParticipantType == mtproto.ChatMemberAdmin && !m.IsCreator(in.OperatorId)) {
			result.Err = mtproto.ErrChatAdminRequired
			return
		}

		targetBanned := existing.ParticipantType == mtproto.ChatMemberBanned
		targetActive := existing.State == mtproto.ChatMemberStateNormal
		if !isBan {
			if !targetActive {
				if !targetBanned || !noBanRights {
					result.Err = mtproto.ErrUserNotParticipant
					return
				}
			} else if existing.ParticipantType == mtproto.ChatMemberAdmin {
				result.Err = mtproto.ErrChatAdminRequired
				return
			}
		}

		participantType := int32(mtproto.ChatMemberNormal)
		state := int32(mtproto.ChatMemberStateNormal)
		leftAt := int64(0)
		kickedAt := int64(0)
		var countDelta int32
		if isBan {
			participantType = mtproto.ChatMemberBanned
			state = mtproto.ChatMemberStateKicked
			kickedAt = now
			if targetActive {
				countDelta = -1
			}
		} else if targetBanned && !targetActive {
			// 解封只移除封禁，不应把用户恢复为频道成员。
			state = mtproto.ChatMemberStateLeft
			leftAt = now
		} else if noBanRights {
			// 解除已有发言/媒体等限制，保持正常成员状态。
			state = mtproto.ChatMemberStateNormal
		}

		if _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.UpdateParticipantTx(
			tx,
			participantType,
			0,
			bannedRights,
			state,
			leftAt,
			kickedAt,
			existing.Rank,
			in.ChannelId,
			in.UserId,
		); err2 != nil {
			result.Err = err2
			return
		}
		if countDelta != 0 {
			if _, err2 = c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountDeltaTx(tx, countDelta, now, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
		} else {
			if _, err2 = c.svcCtx.Dao.ChannelsDAO.TouchTx(tx, now, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
		}
		var pts int32
		pts, err2 = c.bumpPtsTx(tx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if err2 = c.appendChannelUpdateTx(tx, in.ChannelId, pts, in.OperatorId, in.UserId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId, in.OperatorId, in.UserId)
}
