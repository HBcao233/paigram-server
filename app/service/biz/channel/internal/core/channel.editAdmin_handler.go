package core

import (
	"unicode/utf8"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelEditAdmin(in *channelpb.TLChannelEditAdmin) (*channelpb.MutableChannel, error) {
	if in.OperatorId <= 0 || in.UserId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	if utf8.RuneCountInString(in.Rank) > 64 {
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
	if in.OperatorId == in.UserId {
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
	rank := in.Rank
	if participantType != mtproto.ChatMemberAdmin {
		rank = ""
	}

	// 非 creator 只能新增普通管理员，不能修改已有管理员，也不能授予自己没有的权限。
	if !m.IsCreator(in.OperatorId) {
		if target.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin {
			return nil, mtproto.ErrChatAdminRequired
		}
		operator, ok2 := m.GetChannelParticipant(in.OperatorId)
		if !ok2 || operator == nil {
			return nil, mtproto.ErrChatAdminRequired
		}
		operatorRights := int64(mtproto.MakeChatAdminRightsHelper(operator.GetAdminRights()))
		if adminRights&^operatorRights != 0 {
			return nil, mtproto.ErrChatAdminRequired
		}
	}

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
		if existing == nil || existing.State != mtproto.ChatMemberStateNormal || existing.ParticipantType == mtproto.ChatMemberBanned {
			result.Err = mtproto.ErrUserNotParticipant
			return
		}
		if existing.ParticipantType == mtproto.ChatMemberCreator ||
			(!m.IsCreator(in.OperatorId) && existing.ParticipantType == mtproto.ChatMemberAdmin) {
			result.Err = mtproto.ErrChatAdminRequired
			return
		}
		if _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.UpdateParticipantTx(
			tx,
			participantType,
			adminRights,
			0,
			mtproto.ChatMemberStateNormal,
			0,
			0,
			rank,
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
		pts, err2 := c.bumpPtsTx(tx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if err2 = c.appendChannelUpdateTx(tx, in.ChannelId, pts, in.OperatorId, in.UserId); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId, in.OperatorId, in.UserId)
}
