package core

import (
	"strconv"
	"strings"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func channelParticipantType(p *mtproto.ChannelParticipant) int32 {
	if p == nil {
		return 0
	}
	switch p.GetPredicateName() {
	case mtproto.Predicate_channelParticipantCreator:
		return mtproto.ChatMemberCreator
	case mtproto.Predicate_channelParticipantAdmin:
		return mtproto.ChatMemberAdmin
	case mtproto.Predicate_channelParticipantBanned:
		return mtproto.ChatMemberBanned
	case mtproto.Predicate_channelParticipantLeft:
		return mtproto.ChatMemberStateLeft
	default:
		return mtproto.ChatMemberNormal
	}
}

func (c *ChannelCore) ChannelGetParticipants(in *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error) {
	m, err := c.loadMutableChannel(in.ChannelId)
	if err != nil {
		return nil, err
	}

	filtered := make([]*mtproto.ChannelParticipant, 0, len(m.ChannelParticipants))
	for _, p := range m.ChannelParticipants {
		if p == nil {
			continue
		}
		if in.ParticipantType != 0 && channelParticipantType(p) != in.ParticipantType {
			continue
		}
		if in.Q != "" {
			userIdStr := strconv.FormatInt(channelpb.ChannelParticipantUserId(p), 10)
			if !strings.Contains(userIdStr, in.Q) {
				continue
			}
		}
		filtered = append(filtered, p)
	}

	count := int32(len(filtered))
	offset := int(in.Offset)
	if offset < 0 {
		offset = 0
	}
	if offset > len(filtered) {
		offset = len(filtered)
	}
	limit := int(in.Limit)
	if limit <= 0 {
		limit = 200
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	return &channelpb.ChannelParticipants{
		PredicateName: "channelParticipants",
		Count:         count,
		Participants:  filtered[offset:end],
	}, nil
}
