package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelTogglePreHistoryHidden(in *channelpb.TLChannelTogglePreHistoryHidden) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId)
	if err != nil {
		return nil, err
	}
	if !m.CanEditHistoryVisibility(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	if m.HiddenPrehistory() == in.Enabled {
		return m, nil
	}

	now := unixNow()
	var pts int32
	err = c.execTx(c.channelCacheKeys(in.ChannelId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateHiddenPrehistory(c.ctx, in.Enabled, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		pts = c.bumpPtsTx(tx, in.ChannelId)
	})
	if err != nil {
		return nil, err
	}

	if m.ChannelFull != nil {
		m.ChannelFull.HiddenPrehistory = in.Enabled
		m.ChannelFull.Pts = pts
	}
	c.touchChannel(m, now)
	_ = c.svcCtx.Dao.PutMutableChannel(c.ctx, m)
	return m, nil
}
