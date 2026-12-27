package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditAdmin(in *channelpb.TLChannelEditAdmin) (*channelpb.MutableChannel, error) {
	if in.OperatorId <= 0 || in.UserId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId, in.UserId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.CanAddAdmins(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	target, ok := m.GetChannelParticipant(in.UserId)
	if !ok || !m.IsParticipant(in.UserId) {
		return nil, mtproto.ErrUserNotParticipant
	}
	if target.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	participantType := int32(mtproto.ChatMemberNormal)
	var adminRights int64
	if in.AdminRights != nil {
		adminRights = int64(mtproto.MakeChatAdminRightsHelper(in.AdminRights))
	}
	if adminRights != 0 {
		participantType = mtproto.ChatMemberAdmin
	}

	err = c.execTx(c.channelCacheKeys(in.ChannelId, in.UserId), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if _, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.UpdateParticipantTx(
			tx,
			participantType,
			adminRights,
			0,
			mtproto.ChatMemberStateNormal,
			0,
			0,
			"",
			in.ChannelId,
			in.UserId,
		); err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 := c.svcCtx.Dao.ChannelsDAO.TouchTx(tx, now, in.ChannelId); err2 != nil {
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

	return c.loadMutableChannel(in.ChannelId, in.OperatorId, in.UserId)
}
