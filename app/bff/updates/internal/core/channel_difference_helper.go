package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
	"github.com/teamgram/teamgram-server/app/service/biz/updates/updates"
	userpb "github.com/teamgram/teamgram-server/app/service/biz/user/user"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (c *UpdatesCore) selfId() int64 {
	if c.MD == nil {
		return 0
	}
	return c.MD.UserId
}

func parseInputChannel(in *mtproto.InputChannel) (channelId, accessHash int64, err error) {
	if in == nil || in.GetPredicateName() == mtproto.Predicate_inputChannelEmpty || in.GetChannelId() <= 0 {
		return 0, 0, mtproto.ErrChannelInvalid
	}
	return in.GetChannelId(), in.GetAccessHash(), nil
}

func (c *UpdatesCore) loadMutableChannel(channelId, selfId int64) (*channelpb.MutableChannel, error) {
	return c.svcCtx.Dao.ChannelClient.ChannelGetMutableChannel(c.ctx, &channelpb.TLChannelGetMutableChannel{
		ChannelId: channelId,
		Id:        []int64{selfId},
	})
}

func validateChannelAccess(
	m *channelpb.MutableChannel,
	channelId, accessHash, selfId int64,
	requireParticipant bool) error {
	if m == nil || m.Channel == nil || m.Id() != channelId {
		return mtproto.ErrChannelInvalid
	}
	if m.Deactivated() {
		return mtproto.ErrChannelInvalid
	}
	channelHash := m.Channel.GetAccessHash_FLAGINT64().GetValue()
	if channelHash == 0 || accessHash != channelHash {
		return mtproto.ErrChannelInvalid
	}
	if requireParticipant && !m.IsParticipant(selfId) {
		return mtproto.ErrChannelPrivate
	}
	return nil
}

func applyChannelDifferenceFilter(filter *mtproto.ChannelMessagesFilter, messages []*mtproto.Message) []*mtproto.Message {
	if filter == nil || filter.GetPredicateName() == mtproto.Predicate_channelMessagesFilterEmpty {
		return messages
	}
	if filter.GetExcludeNewMessages() {
		return []*mtproto.Message{}
	}
	ranges := filter.GetRanges()
	if len(ranges) == 0 {
		return messages
	}
	filtered := make([]*mtproto.Message, 0, len(messages))
	for _, msg := range messages {
		if msg == nil {
			continue
		}
		for _, r := range ranges {
			if r != nil && msg.GetId() >= r.GetMinId() && msg.GetId() <= r.GetMaxId() {
				filtered = append(filtered, msg)
				break
			}
		}
	}
	return filtered
}

func fixChannelMessageOut(messages []*mtproto.Message, selfId int64) {
	for _, msg := range messages {
		if msg == nil {
			continue
		}
		fromId := msg.GetFromId()
		if fromId != nil && fromId.GetPredicateName() == mtproto.Predicate_peerUser {
			msg.Out = fromId.GetUserId() == selfId
		}
	}
}

func (c *UpdatesCore) getUsers(selfId int64, ids ...int64) []*mtproto.User {
	idList := make([]int64, 0, len(ids)+1)
	seen := make(map[int64]struct{}, len(ids)+1)
	addId := func(id int64) {
		if id <= 0 {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		idList = append(idList, id)
	}
	addId(selfId)
	for _, id := range ids {
		addId(id)
	}
	if len(idList) == 0 {
		return []*mtproto.User{}
	}
	users, err := c.svcCtx.Dao.UserClient.UserGetMutableUsers(c.ctx, &userpb.TLUserGetMutableUsers{
		Id: idList,
	})
	if err != nil || users == nil {
		c.Logger.Errorf("updates - getUsers(%v) error: %v", idList, err)
		return []*mtproto.User{}
	}
	return users.GetUserListByIdList(selfId, idList...)
}

func (c *UpdatesCore) getChats(selfId int64, chatIds, channelIds []int64) []*mtproto.Chat {
	chats := make([]*mtproto.Chat, 0)
	seen := make(map[int64]struct{})
	if len(chatIds) > 0 {
		chatList, err := c.svcCtx.Dao.ChatClient.ChatGetChatListByIdList(c.ctx, &chatpb.TLChatGetChatListByIdList{
			IdList: chatIds,
		})
		if err == nil && chatList != nil {
			for _, chat := range chatList.GetChatListByIdList(selfId, chatIds...) {
				if chat != nil {
					chats = append(chats, chat)
				}
			}
		}
	}
	if len(channelIds) > 0 {
		channelList, err := c.svcCtx.Dao.ChannelClient.ChannelGetChannelListByIdList(c.ctx, &channelpb.TLChannelGetChannelListByIdList{
			SelfUserId: selfId,
			IdList:     channelIds,
		})
		if err == nil && channelList != nil {
			for _, item := range channelList.Datas {
				if item == nil || item.Channel == nil {
					continue
				}
				if _, ok := seen[item.Id()]; ok {
					continue
				}
				seen[item.Id()] = struct{}{}
				if chat := item.ToUnsafeChannel(selfId); chat != nil {
					chats = append(chats, chat)
				}
			}
		}
	}
	return chats
}

func buildChannelDifferenceResponse(
	diff *updates.ChannelDifference,
	channelChat *mtproto.Chat,
	users []*mtproto.User,
	chats []*mtproto.Chat) *mtproto.Updates_ChannelDifference {
	if diff.GetPredicateName() == updates.Predicate_channelDifferenceEmpty {
		return mtproto.MakeTLUpdatesChannelDifferenceEmpty(&mtproto.Updates_ChannelDifference{
			Final: true,
			Pts:   diff.GetPts(),
		}).To_Updates_ChannelDifference()
	}
	if diff.GetPredicateName() == updates.Predicate_channelDifferenceTooLong {
		dialog := mtproto.MakeTLDialog(&mtproto.Dialog{
			Peer:           mtproto.MakePeerChannel(channelChat.GetId()),
			NotifySettings: mtproto.MakeTLPeerNotifySettings(&mtproto.PeerNotifySettings{}).To_PeerNotifySettings(),
			Pts:            wrapperspb.Int32(diff.GetPts()),
		}).To_Dialog()
		return mtproto.MakeTLUpdatesChannelDifferenceTooLong(&mtproto.Updates_ChannelDifference{
			Final:    true,
			Dialog:   dialog,
			Messages: []*mtproto.Message{},
			Chats:    chats,
			Users:    users,
		}).To_Updates_ChannelDifference()
	}
	// Layer 230 only defines updates.channelDifference with the final flag; a
	// non-final difference carries the same incremental semantics as the
	// legacy updates.channelDifferenceSlice constructor.
	return mtproto.MakeTLUpdatesChannelDifference(&mtproto.Updates_ChannelDifference{
		Final:        diff.GetFinal(),
		Pts:          diff.GetPts(),
		NewMessages:  diff.GetNewMessages(),
		OtherUpdates: diff.GetOtherUpdates(),
		Chats:        chats,
		Users:        users,
	}).To_Updates_ChannelDifference()
}
