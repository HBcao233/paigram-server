package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	"github.com/teamgram/teamgram-server/app/service/biz/message/message"
)

func (c *DialogsCore) getChannelChatsByIds(ids ...int64) []*mtproto.Chat {
	if len(ids) == 0 {
		return []*mtproto.Chat{}
	}
	channels, err := c.svcCtx.Dao.ChannelClient.ChannelGetChannelListByIdList(c.ctx, &channelpb.TLChannelGetChannelListByIdList{
		SelfUserId: c.MD.UserId,
		IdList:     ids,
	})
	if err != nil || channels == nil {
		return []*mtproto.Chat{}
	}
	chats := make([]*mtproto.Chat, 0, len(channels.Datas))
	for _, item := range channels.Datas {
		if chat := item.ToUnsafeChannel(c.MD.UserId); chat != nil {
			chats = append(chats, chat)
		}
	}
	return chats
}

func (c *DialogsCore) getChannelTopMessages(items []dialog.TopMessageId) []*mtproto.Message {
	messages := make([]*mtproto.Message, 0, len(items))
	for _, item := range items {
		if item.Peer == nil || item.Peer.PeerId <= 0 || item.TopMessage <= 0 {
			continue
		}
		boxList, err := c.svcCtx.Dao.MessageClient.MessageGetHistoryMessages(c.ctx, &message.TLMessageGetHistoryMessages{
			UserId:     c.MD.UserId,
			PeerType:   mtproto.PEER_CHANNEL,
			PeerId:     item.Peer.PeerId,
			OffsetId:   item.TopMessage + 1,
			OffsetDate: 0,
			AddOffset:  0,
			Limit:      1,
			MaxId:      0,
			MinId:      0,
			Hash:       0,
		})
		if err != nil || boxList == nil || len(boxList.GetDatas()) != 1 {
			continue
		}
		box := boxList.GetDatas()[0]
		if box.GetMessageId() != item.TopMessage {
			continue
		}
		messages = append(messages, box.ToMessage(c.MD.UserId))
	}
	return messages
}
