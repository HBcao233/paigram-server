package core

import (
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelGetFullChannel(in *channelpb.TLChannelGetFullChannel) (*channelpb.MutableChannel, error) {
	return c.loadMutableChannel(in.ChannelId)
}
