package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelGetFullChannel(in *channelpb.TLChannelGetFullChannel) (*channelpb.MutableChannel, error) {
	m, err := c.loadMutableChannel(in.ChannelId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if m.ParticipantsHidden() && !m.IsAdmin(in.SelfUserId) {
		filtered := make([]*mtproto.ChannelParticipant, 0, 1)
		if p, ok := m.GetChannelParticipant(in.SelfUserId); ok {
			filtered = append(filtered, p)
		}
		m.ChannelParticipants = filtered
	}
	return m, nil
}
