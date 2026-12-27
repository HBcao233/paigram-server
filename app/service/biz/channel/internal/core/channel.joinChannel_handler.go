package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelJoinChannel(in *channelpb.TLChannelJoinChannel) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.UserId)
	if err != nil {
		return nil, err
	}
	if p, ok := m.GetChannelParticipant(in.UserId); ok && p.GetPredicateName() != mtproto.Predicate_channelParticipantLeft {
		if p.GetPredicateName() == mtproto.Predicate_channelParticipantBanned {
			return nil, mtproto.ErrUserAlreadyParticipant
		}
		return nil, mtproto.ErrUserAlreadyParticipant
	}

	now := unixNow()
	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		do := c.makeParticipantDO(in.ChannelId, in.UserId, mtproto.ChatMemberNormal, 0, false, 0, now)
		if _, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.InsertOrUpdateTx(tx, do); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountTx(tx, m.Channel.GetParticipantsCount_INT32()+1, now, in.ChannelId); err2 != nil {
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
