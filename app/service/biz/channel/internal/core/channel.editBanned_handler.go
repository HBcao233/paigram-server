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

	targetBanned := target.GetPredicateName() == mtproto.Predicate_channelParticipantBanned
	targetActive := m.IsParticipant(in.UserId)
	if !isBan {
		if targetBanned {
			if !noBanRights {
				return nil, mtproto.ErrUserNotParticipant
			}
		} else if !targetActive {
			return nil, mtproto.ErrUserNotParticipant
		} else if target.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin {
			return nil, mtproto.ErrChatAdminRequired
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
	} else if targetBanned {
		// 解封只移除封禁，不应把用户恢复为频道成员。
		state = mtproto.ChatMemberStateLeft
		leftAt = now
	} else if noBanRights {
		// 解除已有发言/媒体等限制，保持正常成员状态。
		state = mtproto.ChatMemberStateNormal
	}

	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.UpdateParticipantTx(
			tx,
			participantType,
			0,
			bannedRights,
			state,
			leftAt,
			kickedAt,
			target.GetRank().GetValue(),
			in.ChannelId,
			in.UserId,
		); err2 != nil {
			result.Err = err2
			return
		}
		if countDelta != 0 {
			if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountDeltaTx(tx, countDelta, now, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
		} else {
			if _, err2 := c.svcCtx.Dao.ChannelsDAO.TouchTx(tx, now, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
		}
		if _, err2 := c.bumpPtsTx(tx, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId, in.OperatorId, in.UserId)
}
