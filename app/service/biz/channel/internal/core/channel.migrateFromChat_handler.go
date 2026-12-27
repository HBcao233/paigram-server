package core

import (
	"unicode/utf8"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
)

func (c *ChannelCore) markChatMigrated(chat *mtproto.MutableChat, m *channelpb.MutableChannel) error {
	if chat == nil || m == nil || m.Channel == nil {
		return mtproto.ErrChatIdInvalid
	}
	_, err := c.svcCtx.Dao.ChatClient.ChatMigratedToChannel(c.ctx, &chatpb.TLChatMigratedToChannel{
		Chat:       chat,
		Id:         m.Channel.GetId(),
		AccessHash: m.Channel.GetAccessHash_FLAGINT64().GetValue(),
	})
	if err != nil {
		c.Logger.Errorf("channel.migrateFromChat - chat.migratedToChannel(%d, %d) error: %v",
			chat.Id(), m.Channel.GetId(), err)
		return err
	}
	return nil
}

func (c *ChannelCore) ChannelMigrateFromChat(in *channelpb.TLChannelMigrateFromChat) (*channelpb.MutableChannel, error) {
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
	// 迁移必须由旧 chat 的创建者发起，避免内部调用方伪造 creator_id 迁移任意 chat。
	if c.MD == nil || c.MD.GetUserId() != creatorId {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	userIds := c.collectChatParticipantIds(in.Chat)
	bundle, err := c.loadChatMigrationBundle(chatId, userIds)
	if err != nil {
		c.Logger.Errorf("channel.migrateFromChat - load migration data error: %v", err)
		return nil, err
	}

	migratedFromMaxId := bundle.maxMessageId
	if migratedFromMaxId == 0 {
		migratedFromMaxId = in.MigratedFromMaxId
	}
	availableMinId := migrationAvailableMinId(in.HiddenPrehistory, migratedFromMaxId)

	if existed, err := c.svcCtx.Dao.ChannelsDAO.SelectByMigratedFromChatId(c.ctx, chatId); err != nil {
		c.Logger.Errorf("channel.migrateFromChat - error: %v", err)
		return nil, err
	} else if existed != nil {
		if existed.CreatorUserId != creatorId {
			return nil, mtproto.ErrChatAdminRequired
		}
		if err = c.migrateExistingChannelData(chatId, existed.Id, creatorId, now, bundle, existed.HiddenPrehistory, migratedFromMaxId); err != nil {
			return nil, err
		}
		m, err := c.loadMutableChannel(existed.Id)
		if err != nil {
			return nil, err
		}
		if err = c.markChatMigrated(in.Chat, m); err != nil {
			return nil, err
		}
		return m, nil
	}

	var (
		title      = in.Chat.Title()
		about      = in.Chat.About()
		photoId    int64
		ttlPeriod  int32
		noforwards bool
		rights     = defaultBannedRightsValue(nil)
	)
	if title == "" {
		return nil, mtproto.ErrChatTitleEmpty
	}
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
		MigratedFromMaxId:   migratedFromMaxId,
		AvailableMinId:      availableMinId,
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
		if participantType == mtproto.ChatMemberAdmin && adminRights == 0 {
			participantType = mtproto.ChatMemberNormal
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
			AvailableMinId:  availableMinId,
			InviterUserId:   p.InviterUserId,
			IsBot:           p.IsBot,
			Rank:            p.Rank,
			State:           mtproto.ChatMemberStateNormal,
			Date2:           now,
		})
	}
	if _, ok := seen[creatorId]; !ok {
		seen[creatorId] = struct{}{}
		creatorParticipant := c.makeParticipantDO(0, creatorId, mtproto.ChatMemberCreator, 0, false, defaultAdminRightsValue(), now)
		creatorParticipant.AvailableMinId = availableMinId
		participantDOList = append(participantDOList, creatorParticipant)
	}
	channelDO.ParticipantCount = int32(len(participantDOList))

	var existingId int64
	err = c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		existed, err2 := c.svcCtx.Dao.ChannelsDAO.SelectByMigratedFromChatIdForUpdateTx(tx, chatId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if existed != nil {
			if existed.CreatorUserId != creatorId {
				result.Err = mtproto.ErrChatAdminRequired
				return
			}
			existingId = existed.Id
			return
		}
		lastInsertId, _, err2 := c.svcCtx.Dao.ChannelsDAO.InsertTx(tx, channelDO)
		if err2 != nil {
			// uk_migrated_from_chat_id 兜底并发迁移：若已存在则读取已有 channel。
			if existed, selErr := c.svcCtx.Dao.ChannelsDAO.SelectByMigratedFromChatIdForUpdateTx(tx, chatId); selErr == nil && existed != nil {
				if existed.CreatorUserId != creatorId {
					result.Err = mtproto.ErrChatAdminRequired
					return
				}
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
		result.Err = c.migrateChannelDataTx(tx, chatId, channelDO.Id, creatorId, now, bundle, in.HiddenPrehistory, migratedFromMaxId)
	})
	if err != nil {
		c.Logger.Errorf("channel.migrateFromChat - error: %v", err)
		return nil, err
	}
	channelId := channelDO.Id
	if existingId != 0 {
		channelId = existingId
		if err = c.migrateExistingChannelData(chatId, channelId, creatorId, now, bundle, in.HiddenPrehistory, migratedFromMaxId); err != nil {
			return nil, err
		}
	} else {
		_ = c.svcCtx.Dao.CachedConn.DelCache(c.ctx, c.migrationCacheKeys(chatId, channelId, bundle)...)
	}

	m, err := c.loadMutableChannel(channelId)
	if err != nil {
		return nil, err
	}
	if err = c.markChatMigrated(in.Chat, m); err != nil {
		return nil, err
	}
	return m, nil
}
