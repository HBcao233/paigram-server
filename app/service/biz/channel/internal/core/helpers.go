package core

import (
	"context"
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

func (c *ChannelCore) bumpPtsTx(tx *sqlx.Tx, channelId int64) int32 {
	pts, err := c.svcCtx.Dao.ChannelPtsDAO.IncrementTx(tx, channelId)
	if err != nil {
		c.Logger.Errorf("channel - bumpPtsTx(%d) error: %v", channelId, err)
		return 0
	}
	return pts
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

func (c *ChannelCore) touchChannel(m *channelpb.MutableChannel, now int64) {
	if m == nil || m.Channel == nil {
		return
	}
	m.Channel.Version++
	m.Channel.Date = int32(now)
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
