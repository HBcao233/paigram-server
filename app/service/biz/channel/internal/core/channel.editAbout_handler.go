package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditAbout(in *channelpb.TLChannelEditAbout) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId)
	if err != nil {
		return nil, err
	}
	if !m.CanChangeInfo(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	if m.About() == in.About {
		return nil, mtproto.ErrChatNotModified
	}

	now := unixNow()
	var pts int32
	err = c.execTx(c.channelCacheKeys(in.ChannelId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateAbout(c.ctx, in.About, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		pts = c.bumpPtsTx(tx, in.ChannelId)
	})
	if err != nil {
		return nil, err
	}

	if m.ChannelFull != nil {
		m.ChannelFull.About = in.About
		m.ChannelFull.Pts = pts
	}
	c.touchChannel(m, now)
	_ = c.svcCtx.Dao.PutMutableChannel(c.ctx, m)
	return m, nil
}
