package core

import (
	"sort"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/message/message"
)

func (c *ChannelsCore) getChannelMessageBoxById(channelId int64, id int32) (*mtproto.MessageBox, error) {
	if id <= 0 {
		return nil, mtproto.ErrMessageIdInvalid
	}
	boxList, err := c.svcCtx.Dao.MessageClient.MessageGetHistoryMessages(c.ctx, &message.TLMessageGetHistoryMessages{
		UserId:     c.selfId(),
		PeerType:   mtproto.PEER_CHANNEL,
		PeerId:     channelId,
		OffsetId:   id + 1,
		AddOffset:  0,
		Limit:      1,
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

func (c *ChannelsCore) getChannelMessageBoxesByIds(channelId int64, ids []int32) []*mtproto.MessageBox {
	boxes := make([]*mtproto.MessageBox, 0, len(ids))
	seen := make(map[int32]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		if box, err := c.getChannelMessageBoxById(channelId, id); err == nil {
			boxes = append(boxes, box)
		}
	}
	sort.Slice(boxes, func(i, j int) bool {
		return boxes[i].MessageId < boxes[j].MessageId
	})
	return boxes
}
