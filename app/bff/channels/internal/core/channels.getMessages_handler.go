package core

import (
	"github.com/teamgram/proto/mtproto"
)

// ChannelsGetMessages
// channels.getMessages#ad8c9a23 channel:InputChannel id:Vector<InputMessage> = messages.Messages;
func (c *ChannelsCore) ChannelsGetMessages(in *mtproto.TLChannelsGetMessages) (*mtproto.Messages_Messages, error) {
	selfId := c.selfId()
	if selfId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	channelId, accessHash, err := parseInputChannel(in.GetChannel())
	if err != nil {
		return nil, err
	}
	m, err := c.loadAndValidateChannel(channelId, accessHash, selfId, true)
	if err != nil {
		return nil, err
	}

	ids := make([]int32, 0, len(in.GetId_VECTORINPUTMESSAGE())+len(in.GetId_VECTORINT32()))
	for _, v := range in.GetId_VECTORINPUTMESSAGE() {
		switch v.GetPredicateName() {
		case mtproto.Predicate_inputMessageID, mtproto.Predicate_inputMessageReplyTo:
			ids = append(ids, v.GetId())
		default:
			return nil, mtproto.ErrInputConstructorInvalid
		}
	}
	ids = append(ids, in.GetId_VECTORINT32()...)

	boxes := c.getChannelMessageBoxesByIds(channelId, ids)
	messages := make([]*mtproto.Message, 0, len(boxes))
	userIds := []int64{selfId}
	for _, box := range boxes {
		messages = append(messages, box.ToMessage(selfId))
		if box.SenderUserId != 0 {
			userIds = append(userIds, box.SenderUserId)
		}
	}

	chats := []*mtproto.Chat{}
	if chat := m.ToUnsafeChannel(selfId); chat != nil {
		chats = append(chats, chat)
	}

	return mtproto.MakeTLMessagesChannelMessages(&mtproto.Messages_Messages{
		Inexact:  false,
		Pts:      m.Pts(),
		Count:    int32(len(messages)),
		Messages: messages,
		Chats:    chats,
		Users:    c.getUsers(selfId, userIds...),
	}).To_Messages_Messages(), nil
}
