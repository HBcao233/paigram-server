package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelLeaveChannel(in *channelpb.TLChannelLeaveChannel) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.UserId)
	if err != nil {
		return nil, err
	}
	p, ok := m.GetChannelParticipant(in.UserId)
	if !ok {
		return nil, mtproto.ErrUserNotParticipant
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return nil, mtproto.ErrChatAdminRequired
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantLeft {
		return m, nil
	}

	now := unixNow()
	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.UpdateParticipantTx(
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
		count := m.Channel.GetParticipantsCount_INT32() - 1
		if count < 0 {
			count = 0
		}
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountTx(tx, count, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		c.bumpPtsTx(tx, in.ChannelId)
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId)
}
