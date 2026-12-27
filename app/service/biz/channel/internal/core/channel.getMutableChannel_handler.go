package core

import (
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelGetMutableChannel(in *channelpb.TLChannelGetMutableChannel) (*channelpb.MutableChannel, error) {
	return c.loadMutableChannel(in.ChannelId, in.Id...)
}
