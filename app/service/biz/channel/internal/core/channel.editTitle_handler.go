package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditTitle(in *channelpb.TLChannelEditTitle) (*channelpb.MutableChannel, error) {
	if in.Title == "" {
		return nil, mtproto.ErrChatTitleEmpty
	}
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId)
	if err != nil {
		return nil, err
	}
	if !m.CanChangeInfo(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	if m.Title() == in.Title {
		return nil, mtproto.ErrChatNotModified
	}

	now := unixNow()
	var pts int32
	err = c.execTx(c.channelCacheKeys(in.ChannelId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateTitle(c.ctx, in.Title, now, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		pts = c.bumpPtsTx(tx, in.ChannelId)
	})
	if err != nil {
		return nil, err
	}

	m.Channel.Title = in.Title
	if m.ChannelFull != nil {
		m.ChannelFull.Pts = pts
	}
	c.touchChannel(m, now)
	_ = c.svcCtx.Dao.PutMutableChannel(c.ctx, m)
	return m, nil
}
