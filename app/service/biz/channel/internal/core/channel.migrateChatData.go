package core

import (
	"sort"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	"github.com/zeromicro/go-zero/core/jsonx"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type chatMigrationMessage struct {
	do           dataobject.ChannelMessagesDO
	oldId        int32
	userId       int64
	sourceUserId int64
	newId        int32
	pinned       bool
	mention      bool
	reaction     string
}

type chatMigrationBundle struct {
	invites          []dataobject.ChannelInvitesDO
	dialogs          []dataobject.ChatMigrationDialogDO
	messages         []*chatMigrationMessage
	userMessageIdMap map[int64]map[int32]int32
	userSortedOldIds map[int64][]int32
	maxMessageId     int32
}

func (c *ChannelCore) collectChatParticipantIds(in *mtproto.MutableChat) []int64 {
	seen := make(map[int64]struct{})
	ids := make([]int64, 0, len(in.ChatParticipants)+1)
	add := func(userId int64) {
		if userId <= 0 {
			return
		}
		if _, ok := seen[userId]; ok {
			return
		}
		seen[userId] = struct{}{}
		ids = append(ids, userId)
	}
	add(in.Creator())
	for _, p := range in.ChatParticipants {
		if p != nil {
			add(p.UserId)
		}
	}
	return ids
}

func (c *ChannelCore) loadChatMigrationBundle(chatId int64, userIds []int64) (*chatMigrationBundle, error) {
	invites, err := c.svcCtx.Dao.ChannelMigrationDAO.SelectChatInvites(c.ctx, chatId)
	if err != nil {
		return nil, err
	}
	dialogs, err := c.svcCtx.Dao.ChannelMigrationDAO.SelectChatDialogs(c.ctx, chatId)
	if err != nil {
		return nil, err
	}
	rowsByUser := make(map[int64][]dataobject.ChatMigrationMessageDO, len(userIds))
	for _, userId := range userIds {
		rows, err2 := c.svcCtx.Dao.ChannelMigrationDAO.SelectChatMessages(c.ctx, userId, chatId)
		if err2 != nil {
			c.Logger.Errorf("channel.migrateFromChat - select messages for user %d error: %v", userId, err2)
			return nil, err2
		}
		rowsByUser[userId] = rows
	}
	return buildChatMigrationBundle(invites, dialogs, userIds, rowsByUser), nil
}

type canonicalMigrationMessage struct {
	row          dataobject.ChatMigrationMessageDO
	sourceUserId int64
	pinned       bool
	mention      bool
	reaction     string
}

func buildChatMigrationBundle(
	invites []dataobject.ChannelInvitesDO,
	dialogs []dataobject.ChatMigrationDialogDO,
	userIds []int64,
	rowsByUser map[int64][]dataobject.ChatMigrationMessageDO) *chatMigrationBundle {
	bundle := &chatMigrationBundle{
		invites:          invites,
		dialogs:          dialogs,
		userMessageIdMap: make(map[int64]map[int32]int32),
		userSortedOldIds: make(map[int64][]int32),
	}

	sortedUserIds := append([]int64(nil), userIds...)
	sort.Slice(sortedUserIds, func(i, j int) bool { return sortedUserIds[i] < sortedUserIds[j] })

	canonical := make(map[int64]*canonicalMigrationMessage)
	for _, userId := range sortedUserIds {
		for _, row := range rowsByUser[userId] {
			if row.DialogMessageId == 0 {
				continue
			}
			item, ok := canonical[row.DialogMessageId]
			if !ok {
				item = &canonicalMigrationMessage{row: row, sourceUserId: userId}
				canonical[row.DialogMessageId] = item
			}
			if item.row.MessageData == "" && row.MessageData != "" {
				item.row.MessageData = row.MessageData
				item.sourceUserId = userId
			}
			if item.row.SenderUserId == 0 && row.SenderUserId != 0 {
				item.row.SenderUserId = row.SenderUserId
			}
			if item.row.Date2 == 0 && row.Date2 != 0 {
				item.row.Date2 = row.Date2
			}
			if item.row.TtlPeriod == 0 && row.TtlPeriod != 0 {
				item.row.TtlPeriod = row.TtlPeriod
			}
			item.pinned = item.pinned || row.Pinned
			item.mention = item.mention || row.Mentioned
			if item.reaction == "" && row.Reaction != "" {
				item.reaction = row.Reaction
			}
		}
	}

	dialogMessageIds := make([]int64, 0, len(canonical))
	for dialogMessageId := range canonical {
		dialogMessageIds = append(dialogMessageIds, dialogMessageId)
	}
	sort.Slice(dialogMessageIds, func(i, j int) bool {
		return dialogMessageIds[i] < dialogMessageIds[j]
	})

	dialogMessageIdToNewId := make(map[int64]int32, len(dialogMessageIds))
	bundle.messages = make([]*chatMigrationMessage, 0, len(dialogMessageIds))
	for i, dialogMessageId := range dialogMessageIds {
		newId := int32(i + 1)
		dialogMessageIdToNewId[dialogMessageId] = newId
		item := canonical[dialogMessageId]
		bundle.messages = append(bundle.messages, &chatMigrationMessage{
			sourceUserId: item.sourceUserId,
			do: dataobject.ChannelMessagesDO{
				Id:           newId,
				Pts:          newId,
				SenderUserId: item.row.SenderUserId,
				MessageData:  item.row.MessageData,
				Mentioned:    item.mention,
				Pinned:       item.pinned,
				Reactions:    item.reaction,
				Date2:        item.row.Date2,
				TtlPeriod:    item.row.TtlPeriod,
				Deleted:      false,
			},
		})
	}
	bundle.maxMessageId = int32(len(dialogMessageIds))

	// 先构建每个用户的旧消息 ID 映射，再重写 message_data 内部的 id 和回复引用。
	for _, userId := range sortedUserIds {
		m := make(map[int32]int32)
		oldSet := make(map[int32]struct{})
		for _, row := range rowsByUser[userId] {
			if row.DialogMessageId == 0 {
				continue
			}
			if newId, ok := dialogMessageIdToNewId[row.DialogMessageId]; ok {
				m[row.UserMessageBoxId] = newId
				oldSet[row.UserMessageBoxId] = struct{}{}
			}
		}
		bundle.userMessageIdMap[userId] = m
		oldIds := make([]int32, 0, len(oldSet))
		for oldId := range oldSet {
			oldIds = append(oldIds, oldId)
		}
		sort.Slice(oldIds, func(i, j int) bool { return oldIds[i] < oldIds[j] })
		bundle.userSortedOldIds[userId] = oldIds
	}
	for _, msg := range bundle.messages {
		msg.do.MessageData = rewriteMigrationMessageData(msg.do.MessageData, msg.do.Id, msg.sourceUserId, bundle)
	}
	return bundle
}

func mapMigrationUserMessageID(bundle *chatMigrationBundle, userId int64, oldId int32) int32 {
	if oldId <= 0 || bundle == nil {
		return 0
	}
	if m := bundle.userMessageIdMap[userId]; m != nil {
		if newId, ok := m[oldId]; ok {
			return newId
		}
	}
	return 0
}

func migrationAvailableMinId(hiddenPrehistory bool, migratedFromMaxId int32) int32 {
	if !hiddenPrehistory || migratedFromMaxId <= 0 {
		return 0
	}
	return migratedFromMaxId
}

func rewriteMigrationMessagePeer(raw string, chatId, channelId int64) string {
	if raw == "" || channelId <= 0 {
		return raw
	}

	var msg mtproto.Message
	if err := jsonx.UnmarshalFromString(raw, &msg); err != nil {
		return raw
	}

	// 迁移后的消息属于新的超级群，而不是旧的普通群。
	msg.PeerId = mtproto.MakePeerChannel(channelId)
	if msg.ReplyTo != nil && msg.ReplyTo.ReplyToPeerId != nil {
		peer := mtproto.FromPeer(msg.ReplyTo.ReplyToPeerId)
		if peer.PeerType == mtproto.PEER_CHAT && (chatId == 0 || peer.PeerId == chatId) {
			msg.ReplyTo.ReplyToPeerId = mtproto.MakePeerChannel(channelId)
		}
	}
	if msg.SavedPeerId != nil {
		peer := mtproto.FromPeer(msg.SavedPeerId)
		if peer.PeerType == mtproto.PEER_CHAT && (chatId == 0 || peer.PeerId == chatId) {
			msg.SavedPeerId = mtproto.MakePeerChannel(channelId)
		}
	}

	data, err := jsonx.MarshalToString(&msg)
	if err != nil {
		return raw
	}
	return data
}

func rewriteMigrationMessageData(raw string, newId int32, sourceUserId int64, bundle *chatMigrationBundle) string {
	if raw == "" {
		return raw
	}
	var msg mtproto.Message
	if err := jsonx.UnmarshalFromString(raw, &msg); err != nil {
		return raw
	}
	msg.Id = newId
	if msg.ReplyTo != nil {
		reply := msg.ReplyTo
		hadID := reply.ReplyToMsgId > 0 || reply.ReplyToMsgId_INT32 > 0 ||
			(reply.ReplyToMsgId_FLAGINT32 != nil && reply.ReplyToMsgId_FLAGINT32.GetValue() > 0) ||
			(reply.ReplyToTopId != nil && reply.ReplyToTopId.GetValue() > 0)
		if reply.ReplyToMsgId > 0 {
			reply.ReplyToMsgId = mapMigrationUserMessageID(bundle, sourceUserId, reply.ReplyToMsgId)
		}
		if reply.ReplyToMsgId_INT32 > 0 {
			reply.ReplyToMsgId_INT32 = mapMigrationUserMessageID(bundle, sourceUserId, reply.ReplyToMsgId_INT32)
		}
		if reply.ReplyToMsgId_FLAGINT32 != nil && reply.ReplyToMsgId_FLAGINT32.GetValue() > 0 {
			if mapped := mapMigrationUserMessageID(bundle, sourceUserId, reply.ReplyToMsgId_FLAGINT32.GetValue()); mapped > 0 {
				reply.ReplyToMsgId_FLAGINT32 = wrapperspb.Int32(mapped)
			} else {
				reply.ReplyToMsgId_FLAGINT32 = nil
			}
		}
		if reply.ReplyToTopId != nil && reply.ReplyToTopId.GetValue() > 0 {
			if mapped := mapMigrationUserMessageID(bundle, sourceUserId, reply.ReplyToTopId.GetValue()); mapped > 0 {
				reply.ReplyToTopId = wrapperspb.Int32(mapped)
			} else {
				reply.ReplyToTopId = nil
			}
		}
		if hadID && reply.ReplyToMsgId == 0 && reply.ReplyToMsgId_INT32 == 0 &&
			reply.ReplyToMsgId_FLAGINT32 == nil && reply.ReplyToTopId == nil {
			msg.ReplyTo = nil
		}
	}
	data, err := jsonx.MarshalToString(&msg)
	if err != nil {
		return raw
	}
	return data
}

func mapMigrationMessageId(userId int64, oldId int32, bundle *chatMigrationBundle, fallbackMax bool) int32 {
	if oldId <= 0 || bundle == nil {
		return 0
	}
	m := bundle.userMessageIdMap[userId]
	if m != nil {
		if newId, ok := m[oldId]; ok {
			return newId
		}
	}
	oldIds := bundle.userSortedOldIds[userId]
	if len(oldIds) == 0 {
		if fallbackMax {
			return bundle.maxMessageId
		}
		return 0
	}
	// Find the largest old message id <= oldId.
	idx := sort.Search(len(oldIds), func(i int) bool { return oldIds[i] > oldId }) - 1
	if idx >= 0 {
		if newId, ok := m[oldIds[idx]]; ok {
			return newId
		}
	}
	if fallbackMax {
		return bundle.maxMessageId
	}
	return 0
}

func (c *ChannelCore) migrationCacheKeys(chatId, channelId int64, bundle *chatMigrationBundle) []string {
	keys := []string{
		c.svcCtx.Dao.GetChannelCacheKey(channelId),
	}
	seen := make(map[int64]struct{})
	if bundle != nil {
		for _, dlg := range bundle.dialogs {
			seen[dlg.UserId] = struct{}{}
		}
	}
	for userId := range seen {
		keys = append(keys,
			dialog.GetDialogCacheKeyByPeer(userId, mtproto.PEER_CHAT, chatId),
			dialog.GetDialogCacheKeyByPeer(userId, mtproto.PEER_CHANNEL, channelId),
			dialog.GetCacheKeyByPeerType(userId, mtproto.PEER_CHAT),
			dialog.GetCacheKeyByPeerType(userId, mtproto.PEER_CHANNEL),
			dialog.GetPinnedDialogIdListCacheKey(userId),
			dialog.GetNotPinnedDialogIdListCacheKey(userId),
			dialog.GetFolderPinnedDialogIdListCacheKey(userId),
			dialog.GetFolderNotPinnedDialogIdListCacheKey(userId),
			dialog.GetConversationsCacheKey(userId),
			dialog.GetChatsCacheKey(userId),
			dialog.GetChannelsCacheKey(userId),
			dialog.GetAllDraftIdListCacheKey(userId),
			dialog.GetDraftCacheKey(userId, mtproto.MakePeerDialogId(mtproto.PEER_CHAT, chatId)),
			dialog.GetDraftCacheKey(userId, mtproto.MakePeerDialogId(mtproto.PEER_CHANNEL, channelId)),
		)
	}
	return keys
}

func (c *ChannelCore) migrateChannelDataTx(
	tx *sqlx.Tx,
	chatId, channelId, creatorId int64,
	now int64,
	bundle *chatMigrationBundle,
	hiddenPrehistory bool,
	migratedFromMaxId int32) error {
	if bundle == nil {
		bundle = &chatMigrationBundle{
			userMessageIdMap: make(map[int64]map[int32]int32),
			userSortedOldIds: make(map[int64][]int32),
		}
	}

	availableMinId := migrationAvailableMinId(hiddenPrehistory, migratedFromMaxId)
	if _, err := c.svcCtx.Dao.ChannelsDAO.UpdateMigrationFieldsTx(tx, migratedFromMaxId, availableMinId, channelId); err != nil {
		return err
	}
	if hiddenPrehistory && availableMinId > 0 {
		if _, err := c.svcCtx.Dao.ChannelParticipantsDAO.UpdateAvailableMinIdByChannelTx(tx, availableMinId, channelId); err != nil {
			return err
		}
	}

	for _, invite := range bundle.invites {
		inviteDO := invite
		inviteDO.Id = 0
		inviteDO.ChannelId = channelId
		inviteDO.MigratedToId = 0
		if err := c.svcCtx.Dao.ChannelMigrationDAO.InsertChannelInviteIgnoreTx(tx, &inviteDO); err != nil {
			return err
		}
	}
	if err := c.svcCtx.Dao.ChannelMigrationDAO.UpdateChatInvitesMigratedToTx(tx, chatId, channelId); err != nil {
		return err
	}
	hasPermanent, err := c.svcCtx.Dao.ChannelMigrationDAO.HasPermanentInviteTx(tx, channelId)
	if err != nil {
		return err
	}
	if !hasPermanent {
		if err = c.insertInviteTx(tx, &dataobject.ChannelInvitesDO{
			ChannelId: channelId,
			AdminId:   creatorId,
			Permanent: true,
			Date2:     now,
		}); err != nil {
			return err
		}
	}

	for _, msg := range bundle.messages {
		do := msg.do
		do.ChannelId = channelId
		do.MessageData = rewriteMigrationMessagePeer(do.MessageData, chatId, channelId)
		if err = c.svcCtx.Dao.ChannelMessagesDAO.InsertIgnoreTx(tx, &do); err != nil {
			return err
		}
	}
	pts := bundle.maxMessageId
	if pts < 1 {
		pts = 1
	}
	if err = c.svcCtx.Dao.ChannelPtsDAO.SetAtLeastTx(tx, pts, channelId); err != nil {
		return err
	}

	for _, dlg := range bundle.dialogs {
		userId := dlg.UserId
		mapped := dlg
		mapped.TopMessage = mapMigrationMessageId(userId, dlg.TopMessage, bundle, true)
		mapped.PinnedMsgId = mapMigrationMessageId(userId, dlg.PinnedMsgId, bundle, false)
		mapped.ReadInboxMaxId = mapMigrationMessageId(userId, dlg.ReadInboxMaxId, bundle, false)
		mapped.ReadOutboxMaxId = mapMigrationMessageId(userId, dlg.ReadOutboxMaxId, bundle, false)
		if mapped.TopMessage == 0 && bundle.maxMessageId > 0 {
			mapped.TopMessage = bundle.maxMessageId
		}
		if err = c.svcCtx.Dao.ChannelMigrationDAO.DeleteChatDialogTx(tx, userId, chatId); err != nil {
			return err
		}
		if err = c.svcCtx.Dao.ChannelMigrationDAO.UpsertChannelDialogTx(tx, userId, channelId, &mapped); err != nil {
			return err
		}
	}

	return nil
}

func (c *ChannelCore) migrateExistingChannelData(
	chatId, channelId, creatorId int64,
	now int64,
	bundle *chatMigrationBundle,
	hiddenPrehistory bool,
	migratedFromMaxId int32) error {
	keys := c.migrationCacheKeys(chatId, channelId, bundle)
	return c.execTx(keys, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		result.Err = c.migrateChannelDataTx(tx, chatId, channelId, creatorId, now, bundle, hiddenPrehistory, migratedFromMaxId)
	})
}
