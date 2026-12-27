package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditBanned(in *channelpb.TLChannelEditBanned) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId, in.UserId)
	if err != nil {
		return nil, err
	}
	if !m.CanBanUsers(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	target, ok := m.GetChannelParticipant(in.UserId)
	if !ok {
		return nil, mtproto.ErrUserNotParticipant
	}
	if target.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	var bannedRights int64
	if in.BannedRights != nil {
		bannedRights = int64(in.BannedRights.ToBannedRights())
	}
	participantType := int32(mtproto.ChatMemberNormal)
	state := int32(mtproto.ChatMemberStateNormal)
	if bannedRights != 0 && (in.BannedRights == nil || !in.BannedRights.NoBanRights()) {
		participantType = mtproto.ChatMemberBanned
		state = mtproto.ChatMemberStateKicked
	}

	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.UpdateParticipantTx(
			tx,
			participantType,
			0,
			bannedRights,
			state,
			0,
			now,
			"",
			in.ChannelId,
			in.UserId,
		); err2 != nil {
			result.Err = err2
			return
		}
		c.bumpPtsTx(tx, in.ChannelId)
	})
	if err != nil {
		return nil, err
	}

	m2, err := c.loadMutableChannel(in.ChannelId)
	if err != nil {
		return nil, err
	}
	c.touchChannel(m2, now)
	return m2, nil
}
