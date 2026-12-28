package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelDeleteChannel(in *channelpb.TLChannelDeleteChannel) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if in.OperatorId <= 0 || !m.IsCreator(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	keys := c.channelCacheKeys(in.ChannelId, m.ChannelParticipantsIDs()...)
	err = c.execTx(keys, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		channelDO, err2 := c.svcCtx.Dao.ChannelsDAO.SelectForUpdateTx(tx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if channelDO == nil || channelDO.Deactivated {
			result.Err = mtproto.ErrChannelInvalid
			return
		}
		if channelDO.CreatorUserId != in.OperatorId {
			result.Err = mtproto.ErrChatAdminRequired
			return
		}
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountTx(tx, 0, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateDeactivatedTx(tx, true, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.UpdateStateByChannelTx(tx, mtproto.ChatMemberStateKicked, now, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		pts, err2 := c.bumpPtsTx(tx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if err2 = c.appendChannelUpdateTx(tx, in.ChannelId, pts, in.OperatorId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId, in.OperatorId)
}
