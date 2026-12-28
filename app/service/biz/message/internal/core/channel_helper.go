package core

import (
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
)

func (c *MessageCore) channelMinId(userId, channelId int64, minId int32) int32 {
	availableMinId, err := c.svcCtx.Dao.ChannelStore.SelectAvailableMinID(c.ctx, channelId, userId)
	if err == nil && availableMinId > minId {
		return availableMinId
	}
	return minId
}

func (c *MessageCore) makeChannelMessageBoxList(userId int64, rows []channelmsg.MessageDO) []*mtproto.MessageBox {
	boxList := make([]*mtproto.MessageBox, 0, len(rows))
	if len(rows) == 0 {
		return boxList
	}
	ids := make([]int32, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].Id)
	}
	channelId := rows[0].ChannelId
	readSet, err := c.svcCtx.Dao.ChannelStore.SelectReadContentIDs(c.ctx, channelId, userId, ids)
	if err != nil {
		c.Logger.Errorf("message.makeChannelMessageBoxList - SelectReadContentIDs(%d) error: %v", channelId, err)
		readSet = nil
	}
	for i := range rows {
		box := channelmsg.MakeMessageBox(userId, &rows[i])
		if box != nil && box.Message != nil {
			if _, ok := readSet[rows[i].Id]; ok {
				box.Message.MediaUnread = false
				box.MediaUnread = false
			}
		}
		boxList = append(boxList, box)
	}
	return boxList
}

func channelMediaPredicates(mediaType int32) []string {
	switch mediaType {
	case mtproto.MEDIA_PHOTOS_ONLY:
		return []string{"messageMediaPhoto"}
	case mtproto.MEDIA_PHOTOVIDEO, mtproto.MEDIA_VIDEOS_ONLY:
		return []string{"messageMediaPhoto", "messageMediaDocument"}
	case mtproto.MEDIA_FILE:
		return []string{"messageMediaDocument"}
	case mtproto.MEDIA_AUDIO, mtproto.MEDIA_MUSIC, mtproto.MEDIA_VOICE_FILE, mtproto.MEDIA_ROUND_FILE, mtproto.MEDIA_STICKER:
		return []string{"messageMediaDocument"}
	case mtproto.MEDIA_GIF:
		return []string{"messageMediaDocument"}
	case mtproto.MEDIA_URL:
		return []string{"messageMediaWebPage"}
	case mtproto.MEDIA_CHAT_PHOTO:
		return []string{"messageMediaPhoto"}
	default:
		return nil
	}
}
