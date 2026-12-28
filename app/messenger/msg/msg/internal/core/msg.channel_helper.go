package core

import (
	gosync "sync"
	"time"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/messenger/sync/sync"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/dialog/dialog"
	userpb "github.com/teamgram/teamgram-server/app/service/biz/user/user"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (c *MsgCore) loadChannelAll(channelId int64) (*channelpb.MutableChannel, error) {
	m, err := c.svcCtx.Dao.ChannelClient.ChannelGetMutableChannel(c.ctx, &channelpb.TLChannelGetMutableChannel{
		ChannelId: channelId,
	})
	if err != nil {
		return nil, mtproto.ErrChannelInvalid
	}
	if m == nil || m.Channel == nil || m.Deactivated() {
		return nil, mtproto.ErrChannelInvalid
	}
	return m, nil
}

func (c *MsgCore) checkChannelSendPermission(m *channelpb.MutableChannel, userId int64) error {
	if m == nil || m.Channel == nil || m.Deactivated() {
		return mtproto.ErrChannelInvalid
	}
	p, ok := m.GetChannelParticipant(userId)
	if !ok || !m.IsParticipant(userId) {
		return mtproto.ErrChannelPrivate
	}
	now := int32(time.Now().Unix())
	if p.GetBannedRights() != nil && p.GetBannedRights().GetSendMessages() && now < p.GetBannedRights().GetUntilDate() {
		return mtproto.ErrChatWriteForbidden
	}
	if p.GetPredicateName() != mtproto.Predicate_channelParticipantCreator &&
		p.GetPredicateName() != mtproto.Predicate_channelParticipantAdmin {
		if rights := m.DefaultBannedRights(); rights != nil && rights.GetSendMessages() && now < rights.GetUntilDate() {
			return mtproto.ErrChatWriteForbidden
		}
	}
	if !m.Megagroup() && !m.IsAdmin(userId) {
		return mtproto.ErrChatWriteForbidden
	}
	return nil
}

func (c *MsgCore) channelRecipientIDs(m *channelpb.MutableChannel) []int64 {
	ids := make([]int64, 0, len(m.ChannelParticipants))
	seen := make(map[int64]struct{}, len(m.ChannelParticipants))
	for _, p := range m.ChannelParticipants {
		userId := channelpb.ChannelParticipantUserId(p)
		if userId <= 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		if m.IsParticipant(userId) {
			ids = append(ids, userId)
		}
	}
	return ids
}

func (c *MsgCore) channelUsers(selfId int64, msg *mtproto.Message) []*mtproto.User {
	idHelper := mtproto.NewIDListHelper(selfId)
	idHelper.PickByMessage(msg)
	users, err := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
		Id: idHelper.UserIdList,
		To: []int64{selfId},
	})
	if err != nil || users == nil {
		return []*mtproto.User{}
	}
	return users.GetUserListByIdList(selfId, idHelper.UserIdList...)
}

var channelDialogLocks [256]gosync.Mutex

func channelDialogLock(userId, channelId int64) *gosync.Mutex {
	idx := (uint64(userId)*1099511628211 ^ uint64(channelId)) % uint64(len(channelDialogLocks))
	return &channelDialogLocks[idx]
}

func (c *MsgCore) updateChannelDialog(
	userId, channelId int64,
	topMessage int32,
	date2 int64,
	unreadDelta int32,
	mentionDelta int32,
	markRead bool,
) {
	lock := channelDialogLock(userId, channelId)
	lock.Lock()
	defer lock.Unlock()

	existing, err := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
		UserId:   userId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   channelId,
	})
	var unread int32
	var mentions int32
	var reactions int32
	if err == nil && existing != nil && existing.Dialog != nil {
		unread = existing.Dialog.GetUnreadCount()
		mentions = existing.Dialog.GetUnreadMentionsCount()
		reactions = existing.Dialog.GetUnreadReactionsCount()
	}
	if markRead {
		unread = 0
		mentions = 0
	} else {
		unread += unreadDelta
		mentions += mentionDelta
	}
	if unread < 0 {
		unread = 0
	}
	if mentions < 0 {
		mentions = 0
	}

	update := &dialog.TLDialogInsertOrUpdateDialog{
		UserId:          userId,
		PeerType:        mtproto.PEER_CHANNEL,
		PeerId:          channelId,
		TopMessage:      wrapperspb.Int32(topMessage),
		Date2:           wrapperspb.Int64(date2),
		UnreadCount:     wrapperspb.Int32(unread),
		UnreadMark:      false,
		PinnedMsgId:     nil,
		ReadOutboxMaxId: nil,
		ReadInboxMaxId:  nil,
	}
	if markRead {
		update.ReadInboxMaxId = wrapperspb.Int32(topMessage)
	}
	_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, update)
	_, _ = c.svcCtx.Dao.DialogClient.DialogUpdateUnreadCount(c.ctx, &dialog.TLDialogUpdateUnreadCount{
		UserId:               userId,
		PeerType:             mtproto.PEER_CHANNEL,
		PeerId:               channelId,
		UnreadCount:          wrapperspb.Int32(unread),
		UnreadMentionsCount:  wrapperspb.Int32(mentions),
		UnreadReactionsCount: wrapperspb.Int32(reactions),
	})
}

// recountChannelDialog 按当前频道数据库中仍存在的消息重新计算未读数/未读提及数，
// 用于删除消息、清空历史等会批量移除消息的场景。
func (c *MsgCore) recountChannelDialog(userId, channelId int64, topMessage int32, date2 int64, markRead bool) {
	lock := channelDialogLock(userId, channelId)
	lock.Lock()
	defer lock.Unlock()

	existing, err := c.svcCtx.Dao.DialogClient.DialogGetDialogById(c.ctx, &dialog.TLDialogGetDialogById{
		UserId:   userId,
		PeerType: mtproto.PEER_CHANNEL,
		PeerId:   channelId,
	})
	var reactions int32
	if err == nil && existing != nil && existing.Dialog != nil {
		reactions = existing.Dialog.GetUnreadReactionsCount()
	}
	minId, _ := c.svcCtx.Dao.ChannelStore.SelectAvailableMinID(c.ctx, channelId, userId)
	unread, _ := c.svcCtx.Dao.ChannelStore.CountUnreadAfter(c.ctx, channelId, userId, minId, 0)
	mentions, _ := c.svcCtx.Dao.ChannelStore.CountMentions(c.ctx, channelId, userId, minId)
	if markRead {
		unread = 0
		mentions = 0
	}

	update := &dialog.TLDialogInsertOrUpdateDialog{
		UserId:      userId,
		PeerType:    mtproto.PEER_CHANNEL,
		PeerId:      channelId,
		TopMessage:  wrapperspb.Int32(topMessage),
		Date2:       wrapperspb.Int64(date2),
		UnreadCount: wrapperspb.Int32(unread),
		UnreadMark:  false,
	}
	if markRead {
		update.ReadInboxMaxId = wrapperspb.Int32(topMessage)
	}
	_, _ = c.svcCtx.Dao.DialogClient.DialogInsertOrUpdateDialog(c.ctx, update)
	_, _ = c.svcCtx.Dao.DialogClient.DialogUpdateUnreadCount(c.ctx, &dialog.TLDialogUpdateUnreadCount{
		UserId:               userId,
		PeerType:             mtproto.PEER_CHANNEL,
		PeerId:               channelId,
		UnreadCount:          wrapperspb.Int32(unread),
		UnreadMentionsCount:  wrapperspb.Int32(mentions),
		UnreadReactionsCount: wrapperspb.Int32(reactions),
	})
}

func (c *MsgCore) pushChannelUpdate(
	m *channelpb.MutableChannel,
	fromUserId, fromAuthKeyId int64,
	update *mtproto.Update,
	users []*mtproto.User,
) {
	if m == nil || update == nil {
		return
	}
	ids := c.channelRecipientIDs(m)
	for _, userId := range ids {
		chats := []*mtproto.Chat{}
		if chat := m.ToUnsafeChannel(userId); chat != nil {
			chats = append(chats, chat)
		}
		updates := mtproto.MakeUpdatesByUpdatesUsersChats(users, chats, update)
		if userId == fromUserId {
			_, _ = c.svcCtx.Dao.SyncClient.SyncUpdatesNotMe(c.ctx, &sync.TLSyncUpdatesNotMe{
				UserId:        userId,
				PermAuthKeyId: fromAuthKeyId,
				Updates:       updates,
			})
		} else {
			_, _ = c.svcCtx.Dao.SyncClient.SyncPushUpdates(c.ctx, &sync.TLSyncPushUpdates{
				UserId:  userId,
				Updates: updates,
			})
		}
	}
}

func (c *MsgCore) makeChannelSendUpdates(
	m *channelpb.MutableChannel,
	fromUserId int64,
	update *mtproto.Update,
	users []*mtproto.User,
) *mtproto.Updates {
	return mtproto.MakeReplyUpdates(
		func(idList []int64) []*mtproto.User {
			return users
		},
		func(idList []int64) []*mtproto.Chat {
			return []*mtproto.Chat{}
		},
		func(idList []int64) []*mtproto.Chat {
			if chat := m.ToUnsafeChannel(fromUserId); chat != nil {
				return []*mtproto.Chat{chat}
			}
			return []*mtproto.Chat{}
		},
		update)
}

func (c *MsgCore) channelMessagePermissions(m *channelpb.MutableChannel, userId, senderId int64, needPin bool) error {
	if m == nil || m.Channel == nil || m.Deactivated() {
		return mtproto.ErrChannelInvalid
	}
	if !m.IsParticipant(userId) {
		return mtproto.ErrChannelPrivate
	}
	if m.IsCreator(userId) {
		return nil
	}
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return mtproto.ErrChannelPrivate
	}
	if needPin {
		if p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin &&
			p.GetAdminRights().GetPinMessages() {
			return nil
		}
		return mtproto.ErrChatAdminRequired
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin &&
		(senderId == userId || p.GetAdminRights().GetEditMessages()) {
		return nil
	}
	if senderId == userId {
		return nil
	}
	return mtproto.ErrChatAdminRequired
}

func (c *MsgCore) channelRecipientsUsers(m *channelpb.MutableChannel, fromId int64, msg *mtproto.Message) []*mtproto.User {
	_ = m
	return c.channelUsers(fromId, msg)
}
