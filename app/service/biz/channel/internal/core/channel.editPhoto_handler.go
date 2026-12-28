package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditPhoto(in *channelpb.TLChannelEditPhoto) (*channelpb.MutableChannel, error) {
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

	photo := in.Photo
	if photo == nil {
		photo = mtproto.MakeTLPhotoEmpty(nil).To_Photo()
	}
	now := unixNow()
	err = c.execTx(c.channelCacheKeys(in.ChannelId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdatePhotoIdTx(tx, photo.GetId(), now, in.ChannelId); err2 != nil {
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
