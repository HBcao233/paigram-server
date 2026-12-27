package core

import (
	"math/rand"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func (c *ChannelCore) ChannelMigrateFromChat(in *channelpb.TLChannelMigrateFromChat) (*channelpb.MutableChannel, error) {
	if in.Chat == nil {
		return nil, mtproto.ErrChatIdInvalid
	}

	chatId := in.ChatId
	if chatId == 0 {
		chatId = in.Chat.Id()
	}

	if existed, err := c.svcCtx.Dao.ChannelsDAO.SelectByMigratedFromChatId(c.ctx, chatId); err != nil {
		c.Logger.Errorf("channel.migrateFromChat - error: %v", err)
		return nil, err
	} else if existed != nil {
		return c.loadMutableChannel(existed.Id)
	}

	now := unixNow()
	chatInfo := in.Chat.GetChat()
	creatorId := in.CreatorId
	if creatorId == 0 {
		creatorId = in.Chat.Creator()
	}

	var (
		title      = in.Chat.Title()
		about      = in.Chat.About()
		photoId    int64
		ttlPeriod  int32
		noforwards bool
		rights     = defaultBannedRightsValue(nil)
	)
	if chatInfo != nil {
		if chatInfo.GetPhoto() != nil {
			photoId = chatInfo.GetPhoto().GetId()
		}
		ttlPeriod = chatInfo.GetTtlPeriod()
		noforwards = chatInfo.GetNoforwards()
		if chatInfo.GetDefaultBannedRights() != nil {
			rights = defaultBannedRightsValue(chatInfo.GetDefaultBannedRights())
		}
	}

	channelDO := &dataobject.ChannelsDO{
		CreatorUserId:       creatorId,
		AccessHash:          rand.Int63(),
		Title:               title,
		About:               about,
		PhotoId:             photoId,
		Megagroup:           true,
		HiddenPrehistory:    in.HiddenPrehistory,
		DefaultBannedRights: rights,
		MigratedFromChatId:  chatId,
		MigratedFromMaxId:   in.MigratedFromMaxId,
		TtlPeriod:           ttlPeriod,
		Noforwards:          noforwards,
		Version:             1,
		Date:                now,
	}

	participantDOList := make([]*dataobject.ChannelParticipantsDO, 0, len(in.Chat.ChatParticipants))
	seen := make(map[int64]struct{}, len(in.Chat.ChatParticipants))
	for _, p := range in.Chat.ChatParticipants {
		if p == nil || p.UserId == 0 {
			continue
		}
		if _, ok := seen[p.UserId]; ok {
			continue
		}
		seen[p.UserId] = struct{}{}
		participantType := p.ParticipantType
		if p.UserId == creatorId {
			participantType = mtproto.ChatMemberCreator
		}
		var adminRights int64
		if p.AdminRights != nil {
			adminRights = int64(mtproto.MakeChatAdminRightsHelper(p.AdminRights))
		}
		if participantType == mtproto.ChatMemberCreator && adminRights == 0 {
			adminRights = defaultAdminRightsValue()
		}
		joinedAt := p.InvitedAt
		if joinedAt == 0 {
			joinedAt = now
		}
		participantDOList = append(participantDOList, &dataobject.ChannelParticipantsDO{
			ChannelId:       0,
			UserId:          p.UserId,
			ParticipantType: participantType,
			AdminRights:     adminRights,
			JoinedAt:        joinedAt,
			InviterUserId:   p.InviterUserId,
			IsBot:           p.IsBot,
			Rank:            p.Rank,
			State:           p.State,
			Date2:           now,
		})
	}
	if creatorId != 0 {
		if _, ok := seen[creatorId]; !ok {
			seen[creatorId] = struct{}{}
			participantDOList = append(participantDOList, c.makeParticipantDO(0, creatorId, mtproto.ChatMemberCreator, 0, false, defaultAdminRightsValue(), now))
		}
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
			AdminId:   creatorId,
			Link:      channelpb.GenChannelInviteHash(),
			Permanent: true,
			Date2:     now,
		})
		result.Err = err2
	})
	if err != nil {
		c.Logger.Errorf("channel.migrateFromChat - error: %v", err)
		return nil, err
	}

	return c.loadMutableChannel(channelDO.Id)
}
