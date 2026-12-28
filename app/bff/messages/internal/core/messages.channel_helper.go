package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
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

func (c *MessagesCore) fetchChannelMessageBoxesByIds(channelId int64, ids []int32) []*mtproto.MessageBox {
	wanted := make([]int32, 0, len(ids))
	seen := make(map[int32]struct{}, len(ids))
	minId, maxId := int32(0), int32(0)
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		wanted = append(wanted, id)
		if minId == 0 || id < minId {
			minId = id
		}
		if id > maxId {
			maxId = id
		}
	}
	if len(wanted) == 0 {
		return []*mtproto.MessageBox{}
	}

	// 小范围 ID 合并为一次 history 查询，避免逐个 ID 的 N+1 RPC。
	if maxId < 1<<31-1 && maxId-minId+1 <= 100 {
		boxList, err := c.svcCtx.Dao.MessageClient.MessageGetHistoryMessages(c.ctx, &message.TLMessageGetHistoryMessages{
			UserId:    c.MD.UserId,
			PeerType:  mtproto.PEER_CHANNEL,
			PeerId:    channelId,
			OffsetId:  maxId + 1,
			MinId:     minId - 1,
			Limit:     maxId - minId + 1,
		})
		if err == nil && boxList != nil {
			byId := make(map[int32]*mtproto.MessageBox, len(boxList.GetDatas()))
			for _, box := range boxList.GetDatas() {
				if box != nil {
					byId[box.MessageId] = box
				}
			}
			boxes := make([]*mtproto.MessageBox, 0, len(wanted))
			for _, id := range wanted {
				if box, ok := byId[id]; ok {
					boxes = append(boxes, box)
				}
			}
			return boxes
		}
	}

	boxes := make([]*mtproto.MessageBox, 0, len(wanted))
	for _, id := range wanted {
		box, err := c.getChannelMessageBoxById(channelId, id)
		if err != nil {
			continue
		}
		boxes = append(boxes, box)
	}
	return boxes
}

func (c *MessagesCore) getChannelMessageBoxesByIds(channelId int64, ids []int32) ([]*mtproto.MessageBox, error) {
	if _, err := c.loadParticipantChannel(channelId); err != nil {
		return nil, err
	}
	return c.fetchChannelMessageBoxesByIds(channelId, ids), nil
}

func (c *MessagesCore) getUserChannelIDs() []int64 {
	res, err := c.svcCtx.Dao.DialogClient.DialogGetDialogs(c.ctx, &dialog.TLDialogGetDialogs{
		UserId: c.MD.UserId,
	})
	if err != nil || res == nil {
		return nil
	}
	ids := make([]int64, 0)
	seen := make(map[int64]struct{})
	for _, ex := range res.Datas {
		if ex == nil || ex.GetDialog() == nil {
			continue
		}
		peer := mtproto.FromPeer(ex.GetDialog().GetPeer())
		if !peer.IsChannel() || peer.PeerId <= 0 {
			continue
		}
		if _, ok := seen[peer.PeerId]; ok {
			continue
		}
		seen[peer.PeerId] = struct{}{}
		ids = append(ids, peer.PeerId)
	}
	return ids
}

func (c *MessagesCore) resolveChannelMessageBoxes(ids []int32) map[int64][]*mtproto.MessageBox {
	if len(ids) == 0 {
		return nil
	}
	remaining := make(map[int32]struct{}, len(ids))
	for _, id := range ids {
		if id > 0 {
			remaining[id] = struct{}{}
		}
	}
	if len(remaining) == 0 {
		return nil
	}
	res := make(map[int64][]*mtproto.MessageBox)
	for _, channelId := range c.getUserChannelIDs() {
		if _, err := c.loadParticipantChannel(channelId); err != nil {
			continue
		}
		remainingIds := make([]int32, 0, len(remaining))
		for id := range remaining {
			remainingIds = append(remainingIds, id)
		}
		for _, box := range c.fetchChannelMessageBoxesByIds(channelId, remainingIds) {
			if box == nil {
				continue
			}
			if _, ok := remaining[box.MessageId]; !ok {
				continue
			}
			res[channelId] = append(res[channelId], box)
			delete(remaining, box.MessageId)
		}
		if len(remaining) == 0 {
			break
		}
	}
	return res
}

func (c *MessagesCore) getChannelMessagesByIDs(ids []int32) []*mtproto.MessageBox {
	groups := c.resolveChannelMessageBoxes(ids)
	if len(groups) == 0 {
		return nil
	}
	boxes := make([]*mtproto.MessageBox, 0, len(ids))
	for _, list := range groups {
		boxes = append(boxes, list...)
	}
	return boxes
}

func channelSearchMediaType(filterType mtproto.MessagesFilterType) int32 {
	switch filterType {
	case mtproto.FilterPhotos:
		return mtproto.MEDIA_PHOTOS_ONLY
	case mtproto.FilterVideo:
		return mtproto.MEDIA_VIDEOS_ONLY
	case mtproto.FilterPhotoVideo:
		return mtproto.MEDIA_PHOTOVIDEO
	case mtproto.FilterDocument:
		return mtproto.MEDIA_FILE
	case mtproto.FilterUrl:
		return mtproto.MEDIA_URL
	case mtproto.FilterGif:
		return mtproto.MEDIA_GIF
	case mtproto.FilterMusic:
		return mtproto.MEDIA_MUSIC
	case mtproto.FilterRoundVoice:
		return mtproto.MEDIA_AUDIO
	case mtproto.FilterChatPhotos:
		return mtproto.MEDIA_CHAT_PHOTO
	default:
		return mtproto.MEDIA_EMPTY
	}
}

func (c *MessagesCore) getChannelSearchBoxes(channelId int64, filter *mtproto.MessagesFilter, offsetId, limit int32) []*mtproto.MessageBox {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	filterType := mtproto.FromMessagesFilter(filter)
	if filterType == mtproto.FilterPinned {
		res, err := c.svcCtx.Dao.MessageClient.MessageSearchByPinned(c.ctx, &message.TLMessageSearchByPinned{
			UserId:   c.MD.UserId,
			PeerType: mtproto.PEER_CHANNEL,
			PeerId:   channelId,
		})
		if err != nil || res == nil {
			return nil
		}
		boxes := make([]*mtproto.MessageBox, 0, limit)
		for _, box := range res.BoxList {
			if box == nil || box.Message == nil {
				continue
			}
			if offsetId > 0 && box.MessageId >= offsetId {
				continue
			}
			boxes = append(boxes, box)
			if len(boxes) >= int(limit) {
				break
			}
		}
		return boxes
	}
	if mediaType := channelSearchMediaType(filterType); mediaType >= 0 {
		res, err := c.svcCtx.Dao.MessageClient.MessageSearchByMediaType(c.ctx, &message.TLMessageSearchByMediaType{
			UserId:    c.MD.UserId,
			PeerType:  mtproto.PEER_CHANNEL,
			PeerId:    channelId,
			MediaType: mediaType,
			Offset:    offsetId,
			Limit:     limit,
		})
		if err == nil && res != nil {
			return res.BoxList
		}
		return nil
	}
	res, err := c.svcCtx.Dao.MessageClient.MessageGetHistoryMessages(c.ctx, &message.TLMessageGetHistoryMessages{
		UserId:   c.MD.UserId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   channelId,
		OffsetId: offsetId,
		Limit:    limit,
	})
	if err == nil && res != nil {
		return res.GetDatas()
	}
	return nil
}

func (c *MessagesCore) getChannelSearchCount(channelId int64, filter *mtproto.MessagesFilter) int32 {
	filterType := mtproto.FromMessagesFilter(filter)
	if filterType == mtproto.FilterPinned {
		res, err := c.svcCtx.Dao.MessageClient.MessageSearchByPinned(c.ctx, &message.TLMessageSearchByPinned{
			UserId:   c.MD.UserId,
			PeerType: mtproto.PEER_CHANNEL,
			PeerId:   channelId,
		})
		if err == nil && res != nil {
			return int32(len(res.BoxList))
		}
		return 0
	}
	if mediaType := channelSearchMediaType(filterType); mediaType >= 0 {
		cnt, err := c.svcCtx.Dao.MessageClient.MessageGetSearchCounter(c.ctx, &message.TLMessageGetSearchCounter{
			UserId:    c.MD.UserId,
			PeerType:  mtproto.PEER_CHANNEL,
			PeerId:    channelId,
			MediaType: mediaType,
		})
		if err == nil && cnt != nil {
			return cnt.V
		}
		return 0
	}
	cnt, err := c.svcCtx.Dao.MessageClient.MessageGetHistoryMessagesCount(c.ctx, &message.TLMessageGetHistoryMessagesCount{
		UserId:   c.MD.UserId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   channelId,
	})
	if err == nil && cnt != nil {
		return cnt.V
	}
	return 0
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
