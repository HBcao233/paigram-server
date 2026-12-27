package core

import (
	"unicode/utf8"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func (c *ChannelCore) ChannelCreateChannel(in *channelpb.TLChannelCreateChannel) (*channelpb.MutableChannel, error) {
	now := unixNow()
	if in.Title == "" {
		return nil, mtproto.ErrChatTitleEmpty
	}
	if utf8.RuneCountInString(in.Title) > 255 || utf8.RuneCountInString(in.About) > 255 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	if in.CreatorId <= 0 {
		return nil, mtproto.ErrInputUserDeactivated
	}
	if in.Megagroup && in.Broadcast {
		return nil, mtproto.ErrInputRequestInvalid
	}

	megagroup := in.Megagroup
	broadcast := in.Broadcast
	if !megagroup && !broadcast {
		megagroup = true
	}

	channelDO := &dataobject.ChannelsDO{
		CreatorUserId:       in.CreatorId,
		AccessHash:          genAccessHash(),
		Title:               in.Title,
		About:               in.About,
		PhotoId:             in.PhotoId,
		Megagroup:           megagroup,
		Broadcast:           broadcast,
		HiddenPrehistory:    in.HiddenPrehistory,
		DefaultBannedRights: defaultBannedRightsValue(in.DefaultBannedRights),
		TtlPeriod:           in.TtlPeriod,
		ParticipantCount:    1,
		Version:             1,
		Date:                now,
	}

	participantDOList := make([]*dataobject.ChannelParticipantsDO, 0, 1+len(in.UserIdList)+len(in.BotIdList))
	seen := make(map[int64]struct{}, 1+len(in.UserIdList)+len(in.BotIdList))
	creatorParticipant := c.makeParticipantDO(0, in.CreatorId, mtproto.ChatMemberCreator, 0, false, defaultAdminRightsValue(), now)
	participantDOList = append(participantDOList, creatorParticipant)
	seen[in.CreatorId] = struct{}{}

	for _, userId := range in.UserIdList {
		if userId <= 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		participantDOList = append(participantDOList, c.makeParticipantDO(0, userId, mtproto.ChatMemberNormal, in.CreatorId, false, 0, now))
	}
	for _, userId := range in.BotIdList {
		if userId <= 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		participantDOList = append(participantDOList, c.makeParticipantDO(0, userId, mtproto.ChatMemberNormal, in.CreatorId, true, 0, now))
	}
	channelDO.ParticipantCount = int32(len(participantDOList))

	err := c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		lastInsertId, _, err2 := c.svcCtx.Dao.ChannelsDAO.InsertTx(tx, channelDO)
		if err2 != nil {
			result.Err = err2
			return
		}
		channelDO.Id = lastInsertId

		for _, p := range participantDOList {
			p.ChannelId = channelDO.Id
			if _, _, err2 = c.svcCtx.Dao.ChannelParticipantsDAO.InsertTx(tx, p); err2 != nil {
				result.Err = err2
				return
			}
		}
		if err2 = c.svcCtx.Dao.ChannelPtsDAO.EnsureTx(tx, channelDO.Id); err2 != nil {
			result.Err = err2
			return
		}
		_, _, err2 = c.svcCtx.Dao.ChannelInvitesDAO.InsertTx(tx, &dataobject.ChannelInvitesDO{
			ChannelId: channelDO.Id,
			AdminId:   in.CreatorId,
			Link:      channelpb.GenChannelInviteHash(),
			Permanent: true,
			Date2:     now,
		})
		result.Err = err2
	})
	if err != nil {
		c.Logger.Errorf("channel.createChannel - error: %v", err)
		return nil, err
	}

	return c.loadMutableChannel(channelDO.Id)
}
