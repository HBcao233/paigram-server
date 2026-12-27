package core

import (
	"github.com/teamgram/proto/mtproto"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
)

func (c *MessagesCore) ensureChatPeerNotMigrated(peer *mtproto.PeerUtil) error {
	if peer == nil || peer.PeerType != mtproto.PEER_CHAT {
		return nil
	}
	return c.ensureChatNotMigrated(peer.PeerId)
}

func (c *MessagesCore) ensureChatNotMigrated(chatId int64) error {
	if chatId <= 0 {
		return mtproto.ErrChatIdInvalid
	}
	chat, err := c.svcCtx.Dao.ChatClient.Client().ChatGetMutableChat(c.ctx, &chatpb.TLChatGetMutableChat{
		ChatId: chatId,
	})
	if err != nil {
		return err
	}
	if migratedTo := chat.MigratedTo(); migratedTo != nil && migratedTo.GetChannelId() > 0 {
		return mtproto.ErrMigratedToChannel
	}
	return nil
}
