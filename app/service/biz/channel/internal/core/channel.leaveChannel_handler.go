package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelLeaveChannel(in *channelpb.TLChannelLeaveChannel) (*channelpb.MutableChannel, error) {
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
	p, ok := m.GetChannelParticipant(in.UserId)
	if !ok {
		return nil, mtproto.ErrUserNotParticipant
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return nil, mtproto.ErrChatAdminRequired
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantBanned {
		return nil, mtproto.ErrChatWriteForbidden
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantLeft {
		return c.loadMutableChannel(in.ChannelId, in.UserId)
	}

	now := unixNow()
	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, in.ChannelId, in.UserId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if existing == nil {
			result.Err = mtproto.ErrUserNotParticipant
			return
		}
		if existing.ParticipantType == mtproto.ChatMemberBanned {
			result.Err = mtproto.ErrChatWriteForbidden
			return
		}
		if existing.ParticipantType == mtproto.ChatMemberCreator {
			result.Err = mtproto.ErrChatAdminRequired
			return
		}
		if existing.State == mtproto.ChatMemberStateLeft {
			return
		}
		if _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.UpdateParticipantTx(
			tx,
			mtproto.ChatMemberNormal,
			0,
			0,
			mtproto.ChatMemberStateLeft,
			now,
			0,
			"",
			in.ChannelId,
			in.UserId,
		); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountDeltaTx(tx, -1, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 := c.bumpPtsTx(tx, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId, in.UserId)
}
