package core

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

// ensureMigratedChatInvites 补齐旧 chat 迁移到超级群时尚未复制过来的邀请链接。
// 早期迁移逻辑只创建了新的频道永久邀请，没有复制 chat_invites，导致旧链接无法使用、列表也看不到。
func (c *ChannelCore) ensureMigratedChatInvites(channelId, chatId int64) error {
	if channelId <= 0 || chatId <= 0 {
		return nil
	}
	invites, err := c.svcCtx.Dao.ChannelMigrationDAO.SelectChatInvites(c.ctx, chatId)
	if err != nil {
		return err
	}
	if len(invites) == 0 {
		return nil
	}
	return c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		for i := range invites {
			inviteDO := invites[i]
			inviteDO.Id = 0
			inviteDO.ChannelId = channelId
			inviteDO.MigratedToId = 0
			if err2 := c.svcCtx.Dao.ChannelMigrationDAO.InsertChannelInviteIgnoreTx(tx, &inviteDO); err2 != nil {
				result.Err = err2
				return
			}
		}
		if err2 := c.svcCtx.Dao.ChannelMigrationDAO.UpdateChatInvitesMigratedToTx(tx, chatId, channelId); err2 != nil {
			result.Err = err2
		}
	})
}

func (c *ChannelCore) selectChannelInviteByLink(hash string) (*dataobject.ChannelInvitesDO, error) {
	invite, err := c.svcCtx.Dao.ChannelInvitesDAO.SelectByLink(c.ctx, hash)
	if err != nil || invite != nil {
		return invite, err
	}

	chatId, channelId, err := c.svcCtx.Dao.ChannelMigrationDAO.SelectChatInviteChannelByLink(c.ctx, hash)
	if err != nil {
		return nil, err
	}
	if channelId <= 0 {
		return nil, nil
	}
	if err = c.ensureMigratedChatInvites(channelId, chatId); err != nil {
		c.Logger.Errorf("channel - ensureMigratedChatInvites(%d, %d) error: %v", channelId, chatId, err)
		return nil, err
	}
	return c.svcCtx.Dao.ChannelInvitesDAO.SelectByLink(c.ctx, hash)
}
