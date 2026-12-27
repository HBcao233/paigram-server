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
	if in.BannedRights != nil {
		bannedRights = int64(in.BannedRights.ToBannedRights())
	}
	isBan := bannedRights != 0 && (in.BannedRights == nil || !in.BannedRights.NoBanRights())
	if !isBan {
		bannedRights = 0
	}

	targetBanned := target.GetPredicateName() == mtproto.Predicate_channelParticipantBanned
	targetActive := m.IsParticipant(in.UserId)
	if !isBan && target.GetPredicateName() == mtproto.Predicate_channelParticipantLeft {
		return nil, mtproto.ErrUserNotParticipant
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
			"",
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
