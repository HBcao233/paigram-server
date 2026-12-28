package core

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"time"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func (c *ChannelCore) channelCacheKeys(channelId int64, userIdList ...int64) []string {
	keys := []string{c.svcCtx.Dao.GetChannelCacheKey(channelId)}
	for _, userId := range userIdList {
		if userId != 0 {
			keys = append(keys, c.svcCtx.Dao.GetChannelParticipantCacheKey(channelId, userId))
		}
	}
	return keys
}

func (c *ChannelCore) loadMutableChannel(channelId int64, id ...int64) (*channelpb.MutableChannel, error) {
	m, err := c.svcCtx.Dao.GetMutableChannel(c.ctx, channelId, id...)
	if err != nil {
		c.Logger.Errorf("channel - loadMutableChannel(%d) error: %v", channelId, err)
		return nil, err
	}
	return m, nil
}

func (c *ChannelCore) bumpPtsTx(tx *sqlx.Tx, channelId int64) (int32, error) {
	pts, err := c.svcCtx.Dao.ChannelPtsDAO.IncrementTx(tx, channelId)
	if err != nil {
		c.Logger.Errorf("channel - bumpPtsTx(%d) error: %v", channelId, err)
		return 0, err
	}
	return pts, nil
}

func (c *ChannelCore) appendChannelUpdateTx(tx *sqlx.Tx, channelId int64, pts int32, actorId int64, userIds ...int64) error {
	updates := []*mtproto.Update{
		mtproto.MakeTLUpdateChannel(&mtproto.Update{ChannelId: channelId}).To_Update(),
	}
	seen := make(map[int64]struct{}, len(userIds))
	for _, userId := range userIds {
		if userId <= 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		update, err := c.makeChannelParticipantUpdateTx(tx, channelId, actorId, userId)
		if err != nil {
			return err
		}
		if update != nil {
			updates = append(updates, update)
		}
	}
	return c.svcCtx.Dao.ChannelStore.AppendPtsUpdatesTx(tx, channelId, pts, 1, updates...)
}

func (c *ChannelCore) makeChannelParticipantUpdateTx(tx *sqlx.Tx, channelId, actorId, userId int64) (*mtproto.Update, error) {
	do, err := c.svcCtx.Dao.ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(tx, channelId, userId)
	if err != nil {
		return nil, err
	}
	if do == nil {
		return nil, nil
	}
	return mtproto.MakeTLUpdateChannelParticipant(&mtproto.Update{
		ChannelId:                              channelId,
		Date_INT32:                             int32(unixNow()),
		ActorId:                                actorId,
		UserId:                                 userId,
		NewParticipant_FLAGCHANNELPARTICIPANT: c.svcCtx.Dao.MakeChannelParticipantByDO(do),
	}).To_Update(), nil
}

func (c *ChannelCore) execTx(keys []string, fn func(tx *sqlx.Tx, result *sqlx.StoreResult)) error {
	_, _, err := c.svcCtx.Dao.CachedConn.Exec(
		c.ctx,
		func(ctx context.Context, conn *sqlx.DB) (int64, int64, error) {
			result := sqlx.TxWrapper(c.ctx, c.svcCtx.Dao.DB, fn)
			return 0, 0, result.Err
		},
		keys...)
	return err
}

func (c *ChannelCore) lockActiveChannelTx(tx *sqlx.Tx, channelId int64) error {
	do, err := c.svcCtx.Dao.ChannelsDAO.SelectForUpdateTx(tx, channelId)
	if err != nil {
		return err
	}
	if do == nil || do.Deactivated {
		return mtproto.ErrChannelInvalid
	}
	return nil
}

func (c *ChannelCore) insertInviteTx(tx *sqlx.Tx, do *dataobject.ChannelInvitesDO) error {
	var err error
	for i := 0; i < 5; i++ {
		do.Link = channelpb.GenChannelInviteHash()
		_, _, err = c.svcCtx.Dao.ChannelInvitesDAO.InsertTx(tx, do)
		if err == nil {
			return nil
		}
		if !sqlx.IsDuplicate(err) {
			return err
		}
	}
	return err
}

func (c *ChannelCore) ensureJoinRequestPendingTx(tx *sqlx.Tx, channelId, userId, inviteId, now int64) (bool, error) {
	req, err := c.svcCtx.Dao.ChannelJoinRequestsDAO.SelectByChannelAndUserForUpdateTx(tx, channelId, userId)
	if err != nil {
		return false, err
	}
	if req == nil {
		rowsAffected, err2 := c.svcCtx.Dao.ChannelJoinRequestsDAO.InsertIgnorePendingTx(tx, channelId, userId, inviteId, now)
		return rowsAffected > 0, err2
	}
	if req.State == 0 {
		return false, nil
	}
	_, err = c.svcCtx.Dao.ChannelJoinRequestsDAO.ResetPendingTx(tx, req.Id, inviteId, now)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (c *ChannelCore) makeParticipantDO(channelId, userId int64, participantType int32, inviterId int64, isBot bool, adminRights int64, now int64) *dataobject.ChannelParticipantsDO {
	return &dataobject.ChannelParticipantsDO{
		ChannelId:       channelId,
		UserId:          userId,
		ParticipantType: participantType,
		AdminRights:     adminRights,
		JoinedAt:        now,
		InviterUserId:   inviterId,
		IsBot:           isBot,
		State:           mtproto.ChatMemberStateNormal,
		Date2:           now,
	}
}

func defaultBannedRightsValue(rights *mtproto.ChatBannedRights) int64 {
	if rights == nil {
		rights = mtproto.MakeDefaultBannedRights()
	}
	return int64(rights.ToBannedRights())
}

func defaultAdminRightsValue() int64 {
	return int64(mtproto.MakeChatAdminRightsHelper(mtproto.MakeDefaultChatAdminRights()))
}

func unixNow() int64 {
	return time.Now().Unix()
}

func genAccessHash() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 1
	}
	v := int64(binary.BigEndian.Uint64(b[:]) & 0x7fffffffffffffff)
	if v == 0 {
		return 1
	}
	return v
}

func ensureActiveChannel(m *channelpb.MutableChannel) error {
	if m == nil || m.Deactivated() {
		return mtproto.ErrChannelInvalid
	}
	return nil
}
