package core

import (
	"unicode/utf8"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditTitle(in *channelpb.TLChannelEditTitle) (*channelpb.MutableChannel, error) {
	if in.Title == "" {
		return nil, mtproto.ErrChatTitleEmpty
	}
	if utf8.RuneCountInString(in.Title) > 255 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.CanChangeInfo(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	if m.Title() == in.Title {
		return nil, mtproto.ErrChatNotModified
	}

	now := unixNow()
	err = c.execTx(c.channelCacheKeys(in.ChannelId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateTitleTx(tx, in.Title, now, in.ChannelId); err2 != nil {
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
