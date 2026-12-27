package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func (c *ChannelCore) ChannelInviteToChannel(in *channelpb.TLChannelInviteToChannel) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId)
	if err != nil {
		return nil, err
	}
	if !m.CanInvite(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	userIds := make([]int64, 0, len(in.UserIdList))
	seen := make(map[int64]struct{}, len(in.UserIdList))
	for _, userId := range in.UserIdList {
		if userId == 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		userIds = append(userIds, userId)
	}
	if len(userIds) == 0 {
		return m, nil
	}

	var added int32
	err = c.execTx(c.channelCacheKeys(in.ChannelId, userIds...), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		doList, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectListByChannel(c.ctx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		existing := make(map[int64]*dataobject.ChannelParticipantsDO, len(doList))
		for i := range doList {
			existing[doList[i].UserId] = &doList[i]
		}
		for _, userId := range userIds {
			if p := existing[userId]; p != nil && p.State == mtproto.ChatMemberStateNormal && p.ParticipantType != mtproto.ChatMemberBanned {
				continue
			}
			do := c.makeParticipantDO(in.ChannelId, userId, mtproto.ChatMemberNormal, in.OperatorId, false, 0, now)
			if _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.InsertOrUpdateTx(tx, do); err2 != nil {
				result.Err = err2
				return
			}
			added++
		}
		if added > 0 {
			if _, err2 = c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountTx(tx, m.Channel.GetParticipantsCount_INT32()+added, now, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
		}
		c.bumpPtsTx(tx, in.ChannelId)
	})
	if err != nil {
		return nil, err
	}

	return c.loadMutableChannel(in.ChannelId)
}
