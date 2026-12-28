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
	if _, ok := m.GetChannelParticipant(in.UserId); !ok {
		return nil, mtproto.ErrUserNotParticipant
	}
	if m.IsCreator(in.UserId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	if m.IsBanned(in.UserId) {
		return nil, mtproto.ErrChatWriteForbidden
	}
	if !m.IsParticipant(in.UserId) {
		return c.loadMutableChannel(in.ChannelId, in.UserId)
	}

	now := unixNow()
	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if err2 := c.lockActiveChannelTx(tx, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, in.ChannelId, in.UserId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if existing == nil {
			result.Err = mtproto.ErrUserNotParticipant
			return
		}
		if existing.ParticipantType == mtproto.ChatMemberBanned && existing.State != mtproto.ChatMemberStateNormal {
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
		pts, err2 := c.bumpPtsTx(tx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if err2 = c.appendChannelUpdateTx(tx, in.ChannelId, pts, in.UserId, in.UserId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId, in.UserId)
}
