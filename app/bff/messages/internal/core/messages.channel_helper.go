package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/message/message"
)

func (c *MessagesCore) loadMutableChannel(channelId int64) (*channelpb.MutableChannel, error) {
	m, err := c.svcCtx.Dao.ChannelClient.ChannelGetMutableChannel(c.ctx, &channelpb.TLChannelGetMutableChannel{
		ChannelId: channelId,
		Id:        []int64{c.MD.UserId},
	})
	if err != nil {
		return nil, mtproto.ErrChannelInvalid
	}
	if m == nil || m.Channel == nil || m.Deactivated() {
		return nil, mtproto.ErrChannelInvalid
	}
	return m, nil
}

func (c *MessagesCore) loadParticipantChannel(channelId int64) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(channelId)
	if err != nil {
		return nil, err
	}
	if !m.IsParticipant(c.MD.UserId) {
		return nil, mtproto.ErrChannelPrivate
	}
	return m, nil
}

func (c *MessagesCore) getChannelMessageBoxById(channelId int64, id int32) (*mtproto.MessageBox, error) {
	if id <= 0 {
		return nil, mtproto.ErrMessageIdInvalid
	}
	boxList, err := c.svcCtx.Dao.MessageClient.MessageGetHistoryMessages(c.ctx, &message.TLMessageGetHistoryMessages{
		UserId:     c.MD.UserId,
		PeerType:   mtproto.PEER_CHANNEL,
		PeerId:     channelId,
		OffsetId:   id + 1,
		OffsetDate: 0,
		AddOffset:  0,
		Limit:      1,
		MaxId:      0,
		MinId:      0,
		Hash:       0,
	})
	if err != nil {
		return nil, err
	}
	if boxList == nil || len(boxList.GetDatas()) != 1 || boxList.GetDatas()[0].GetMessageId() != id {
		return nil, mtproto.ErrMessageIdInvalid
	}
	return boxList.GetDatas()[0], nil
}

func (c *MessagesCore) getChannelMessageBoxesByIds(channelId int64, ids []int32) ([]*mtproto.MessageBox, error) {
	boxes := make([]*mtproto.MessageBox, 0, len(ids))
	seen := make(map[int32]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		box, err := c.getChannelMessageBoxById(channelId, id)
		if err != nil {
			continue
		}
		boxes = append(boxes, box)
	}
	return boxes, nil
}

func (c *MessagesCore) getChannelChatsByIds(ids ...int64) []*mtproto.Chat {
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
