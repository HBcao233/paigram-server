package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelGetParticipant(in *channelpb.TLChannelGetParticipant) (*mtproto.ChannelParticipant, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.UserId)
	if err != nil {
		return nil, err
	}
	p, ok := m.GetChannelParticipant(in.UserId)
	if !ok {
		return nil, mtproto.ErrUserNotParticipant
	}
	return p, nil
}
