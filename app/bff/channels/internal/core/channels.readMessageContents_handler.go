package core

import (
	"github.com/teamgram/proto/mtproto"
	msgpb "github.com/teamgram/teamgram-server/app/messenger/msg/msg/msg"
)

// ChannelsReadMessageContents
// channels.readMessageContents#96a5cd81 channel:InputChannel id:Vector<int> = Bool;
func (c *ChannelsCore) ChannelsReadMessageContents(in *mtproto.TLChannelsReadMessageContents) (*mtproto.Bool, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}
	if _, err = c.loadAndValidateChannel(channelId, accessHash, selfId, true); err != nil {
		return nil, err
	}
	contents := make([]*msgpb.ContentMessage, 0, len(in.Id))
	for _, id := range in.Id {
		contents = append(contents, &msgpb.ContentMessage{Id: id})
	}
	if _, err = c.svcCtx.Dao.MsgClient.MsgReadMessageContents(c.ctx, &msgpb.TLMsgReadMessageContents{
		UserId:    selfId,
		AuthKeyId: c.MD.PermAuthKeyId,
		PeerType:  mtproto.PEER_CHANNEL,
		PeerId:    channelId,
		Id:        contents,
	}); err != nil {
		return nil, err
	}
	return mtproto.BoolTrue, nil
}
