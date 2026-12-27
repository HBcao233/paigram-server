package core

import (
	"unicode/utf8"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func (c *ChannelCore) ChannelMigrateFromChat(in *channelpb.TLChannelMigrateFromChat) (*channelpb.MutableChannel, error) {
	// 注意：本 RPC 没有 operator_id 字段，不包含调用者权限校验。
	// 上层必须校验调用者对所迁移 chat 的管理员权限，并在迁移成功后调用
	// chat.migratedToChannel 标记旧 chat 及其参与者。
	if in.Chat == nil {
		return nil, mtproto.ErrChatIdInvalid
	}

	chatObjId := in.Chat.Id()
	if in.ChatId != 0 && chatObjId != 0 && in.ChatId != chatObjId {
		return nil, mtproto.ErrChatIdInvalid
	}
	chatId := in.ChatId
	if chatId == 0 {
		chatId = chatObjId
	}
	if chatId <= 0 {
		return nil, mtproto.ErrChatIdInvalid
	}

	if existed, err := c.svcCtx.Dao.ChannelsDAO.SelectByMigratedFromChatId(c.ctx, chatId); err != nil {
		c.Logger.Errorf("channel.migrateFromChat - error: %v", err)
		return nil, err
	} else if existed != nil {
		return c.loadMutableChannel(existed.Id)
	}

	now := unixNow()
	chatInfo := in.Chat.GetChat()
	chatCreatorId := in.Chat.Creator()
	var participantCreatorId int64
	for _, p := range in.Chat.ChatParticipants {
		if p != nil && p.ParticipantType == mtproto.ChatMemberCreator && p.UserId > 0 {
			participantCreatorId = p.UserId
			break
		}
	}
	if chatCreatorId > 0 && participantCreatorId > 0 && chatCreatorId != participantCreatorId {
		return nil, mtproto.ErrChatAdminRequired
	}

	creatorId := in.CreatorId
	if creatorId > 0 {
		if (chatCreatorId > 0 && chatCreatorId != creatorId) ||
			(participantCreatorId > 0 && participantCreatorId != creatorId) {
			return nil, mtproto.ErrChatAdminRequired
		}
		if chatCreatorId == 0 && participantCreatorId == 0 {
			return nil, mtproto.ErrChatAdminRequired
		}
	} else if chatCreatorId > 0 {
		creatorId = chatCreatorId
	} else if participantCreatorId > 0 {
		creatorId = participantCreatorId
	}
	if creatorId <= 0 {
		return nil, mtproto.ErrInputUserDeactivated
	}

	var (
		title      = in.Chat.Title()
		about      = in.Chat.About()
		photoId    int64
		ttlPeriod  int32
		noforwards bool
		rights     = defaultBannedRightsValue(nil)
	)
	if utf8.RuneCountInString(title) > 255 || utf8.RuneCountInString(about) > 255 {
		return nil, mtproto.ErrInputRequestInvalid
	}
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
		AccessHash:          genAccessHash(),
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
		if p == nil || p.UserId <= 0 {
			continue
		}
		if _, ok := seen[p.UserId]; ok {
			continue
		}
		if p.State != mtproto.ChatMemberStateNormal && p.UserId != creatorId {
			continue
		}
		if p.ParticipantType == mtproto.ChatMemberBanned && p.UserId != creatorId {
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
			State:           mtproto.ChatMemberStateNormal,
			Date2:           now,
		})
	}
	if creatorId > 0 {
		if _, ok := seen[creatorId]; !ok {
			seen[creatorId] = struct{}{}
			participantDOList = append(participantDOList, c.makeParticipantDO(0, creatorId, mtproto.ChatMemberCreator, 0, false, defaultAdminRightsValue(), now))
		}
	}
	channelDO.ParticipantCount = int32(len(participantDOList))

	var existingId int64
	err := c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		existed, err2 := c.svcCtx.Dao.ChannelsDAO.SelectByMigratedFromChatIdForUpdateTx(tx, chatId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if existed != nil {
			existingId = existed.Id
			return
		}
		lastInsertId, _, err2 := c.svcCtx.Dao.ChannelsDAO.InsertTx(tx, channelDO)
		if err2 != nil {
			// uk_migrated_from_chat_id 兜底并发迁移：若已存在则读取已有 channel。
			if existed, selErr := c.svcCtx.Dao.ChannelsDAO.SelectByMigratedFromChatIdForUpdateTx(tx, chatId); selErr == nil && existed != nil {
				existingId = existed.Id
				return
			}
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
	if existingId != 0 {
		return c.loadMutableChannel(existingId)
	}

	return c.loadMutableChannel(channelDO.Id)
}
