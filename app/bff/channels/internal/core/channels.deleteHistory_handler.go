package core

import (
	"github.com/teamgram/proto/mtproto"
	msgpb "github.com/teamgram/teamgram-server/app/messenger/msg/msg/msg"
)

// ChannelsDeleteHistory9BAA9647
// channels.deleteHistory#9baa9647 flags:# for_everyone:flags.0?true channel:InputChannel max_id:int = Updates;
func (c *ChannelsCore) ChannelsDeleteHistory9BAA9647(in *mtproto.TLChannelsDeleteHistory9BAA9647) (*mtproto.Updates, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}
	m, err := c.loadAndValidateChannel(channelId, accessHash, selfId, true)
	if err != nil {
		return nil, err
	}
	if _, err = c.svcCtx.Dao.MsgClient.MsgDeleteHistory(c.ctx, &msgpb.TLMsgDeleteHistory{
		UserId:    selfId,
		AuthKeyId: c.MD.PermAuthKeyId,
		PeerType:  mtproto.PEER_CHANNEL,
		PeerId:    channelId,
		JustClear: !in.ForEveryone,
		Revoke:    in.ForEveryone,
		MaxId:     in.MaxId,
	}); err != nil {
		return nil, err
	}
	return c.buildChannelUpdates(m, selfId, selfId, nil), nil
}

// ChannelsDeleteHistoryAF369D42
// channels.deleteHistory#af369d42 channel:InputChannel max_id:int = Bool;
func (c *ChannelsCore) ChannelsDeleteHistoryAF369D42(in *mtproto.TLChannelsDeleteHistoryAF369D42) (*mtproto.Bool, error) {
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
	if _, err = c.svcCtx.Dao.MsgClient.MsgDeleteHistory(c.ctx, &msgpb.TLMsgDeleteHistory{
		UserId:    selfId,
		AuthKeyId: c.MD.PermAuthKeyId,
		PeerType:  mtproto.PEER_CHANNEL,
		PeerId:    channelId,
		JustClear: true,
		Revoke:    false,
		MaxId:     in.MaxId,
	}); err != nil {
		return nil, err
	}
	return mtproto.BoolTrue, nil
}
