package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelGetParticipants(in *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.SelfUserId)
	if err != nil {
		return nil, err
	}
	if m.ParticipantsHidden() && !m.IsAdmin(in.SelfUserId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	offset := int(in.Offset)
	if offset < 0 {
		offset = 0
	}
	limit := int(in.Limit)
	if limit <= 0 {
		limit = 200
	}
	if limit > 200 {
		limit = 200
	}
	switch in.ParticipantType {
	case 0, mtproto.ChatMemberCreator, mtproto.ChatMemberAdmin, mtproto.ChatMemberBanned,
		channelpb.ChannelParticipantFilterLeft, channelpb.ChannelParticipantFilterAdmins, channelpb.ChannelParticipantFilterBots:
	default:
		return nil, mtproto.ErrInputRequestInvalid
	}

	rows, total, err := c.svcCtx.Dao.ChannelParticipantsDAO.SelectPageByChannel(c.ctx, in.ChannelId, in.ParticipantType, in.Q, offset, limit)
	if err != nil {
		return nil, err
	}

	participants := make([]*mtproto.ChannelParticipant, 0, len(rows))
	for i := range rows {
		participants = append(participants, c.svcCtx.Dao.MakeChannelParticipantByDO(&rows[i]))
	}

	return &channelpb.ChannelParticipants{
		PredicateName: "channelParticipants",
		Count:         total,
		Participants:  participants,
	}, nil
}
