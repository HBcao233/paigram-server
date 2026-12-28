package core

import (
	"sort"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelInviteToChannel(in *channelpb.TLChannelInviteToChannel) (*channelpb.MutableChannel, error) {
	if in.OperatorId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	m, err := c.loadMutableChannel(in.ChannelId, in.OperatorId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.CanInvite(in.OperatorId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	userIds := make([]int64, 0, len(in.UserIdList))
	seen := make(map[int64]struct{}, len(in.UserIdList))
	for _, userId := range in.UserIdList {
		if userId <= 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		userIds = append(userIds, userId)
	}
	if len(userIds) == 0 {
		return c.loadMutableChannel(in.ChannelId, in.OperatorId)
	}
	sort.Slice(userIds, func(i, j int) bool { return userIds[i] < userIds[j] })

	// 开启入群审批时，普通成员的邀请需要进入待审批队列，不能直接插入成员。
	if !m.IsAdmin(in.OperatorId) && m.JoinRequest() {
		var hasPending bool
		err = c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
			if err2 := c.lockActiveChannelTx(tx, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
			for _, userId := range userIds {
				existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, in.ChannelId, userId)
				if err2 != nil {
					result.Err = err2
					return
				}
				if existing != nil {
					if (existing.ParticipantType == mtproto.ChatMemberBanned && existing.State != mtproto.ChatMemberStateNormal) ||
						existing.State == mtproto.ChatMemberStateKicked {
						result.Err = mtproto.ErrChatWriteForbidden
						return
					}
					if existing.State == mtproto.ChatMemberStateNormal {
						continue
					}
				}
				hasPending = true
				if _, err2 = c.ensureJoinRequestPendingTx(tx, in.ChannelId, userId, 0, now); err2 != nil {
					result.Err = err2
					return
				}
			}
		})
		if err != nil {
			return nil, err
		}
		if hasPending {
			return nil, mtproto.ErrInviteRequestSent
		}
		ids := make([]int64, 0, 1+len(userIds))
		ids = append(ids, in.OperatorId)
		ids = append(ids, userIds...)
		return c.loadMutableChannel(in.ChannelId, ids...)
	}

	var (
		added    int32
		addedIds []int64
	)
	err = c.execTx(c.channelCacheKeys(in.ChannelId, userIds...), func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if err2 := c.lockActiveChannelTx(tx, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		for _, userId := range userIds {
			existing, err2 := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, in.ChannelId, userId)
			if err2 != nil {
				result.Err = err2
				return
			}
			if existing != nil {
				if (existing.ParticipantType == mtproto.ChatMemberBanned && existing.State != mtproto.ChatMemberStateNormal) ||
					existing.State == mtproto.ChatMemberStateKicked {
					result.Err = mtproto.ErrChatWriteForbidden
					return
				}
				if existing.State == mtproto.ChatMemberStateNormal {
					continue
				}
			}
			do := c.makeParticipantDO(in.ChannelId, userId, mtproto.ChatMemberNormal, in.OperatorId, false, 0, now)
			if _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.InsertOrUpdateTx(tx, do); err2 != nil {
				result.Err = err2
				return
			}
			added++
			addedIds = append(addedIds, userId)
		}
		if added > 0 {
			if _, err2 := c.svcCtx.Dao.ChannelsDAO.UpdateParticipantCountDeltaTx(tx, added, now, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
		} else {
			if _, err2 := c.svcCtx.Dao.ChannelsDAO.TouchTx(tx, now, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
			return
		}
		pts, err2 := c.bumpPtsTx(tx, in.ChannelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if err2 = c.appendChannelUpdateTx(tx, in.ChannelId, pts, in.OperatorId, addedIds...); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, 1+len(userIds))
	ids = append(ids, in.OperatorId)
	ids = append(ids, userIds...)
	return c.loadMutableChannel(in.ChannelId, ids...)
}
