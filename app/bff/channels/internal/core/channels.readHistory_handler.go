package core

import (
	"github.com/teamgram/proto/mtproto"
	msgpb "github.com/teamgram/teamgram-server/app/messenger/msg/msg/msg"
)

// ChannelsReadHistory
// channels.readHistory#cc104937 channel:InputChannel max_id:int = Bool;
func (c *ChannelsCore) ChannelsReadHistory(in *mtproto.TLChannelsReadHistory) (*mtproto.Bool, error) {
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
	if _, err = c.svcCtx.Dao.MsgClient.MsgReadHistoryV2(c.ctx, &msgpb.TLMsgReadHistoryV2{
		UserId:    selfId,
		AuthKeyId: c.MD.PermAuthKeyId,
		PeerType:  mtproto.PEER_CHANNEL,
		PeerId:    channelId,
		MaxId:     in.MaxId,
	}); err != nil {
		return nil, err
	}
	return mtproto.BoolTrue, nil
}
