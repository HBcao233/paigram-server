package channel_client

import (
	"context"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/zeromicro/go-zero/zrpc"
)

type ChannelClientHelper struct {
	cli ChannelClient
}

func NewChannelClientHelper(cli zrpc.Client) *ChannelClientHelper {
	return &ChannelClientHelper{cli: NewChannelClient(cli)}
}

func (m *ChannelClientHelper) Client() ChannelClient {
	return m.cli
}

func (m *ChannelClientHelper) GetChannelListByIdList(ctx context.Context, selfId int64, id ...int64) []*mtproto.Chat {
	channelList, _ := m.cli.ChannelGetChannelListByIdList(ctx, &channelpb.TLChannelGetChannelListByIdList{
		SelfUserId: selfId,
		IdList:     id,
	})
	if channelList == nil {
		return []*mtproto.Chat{}
	}
	chats := make([]*mtproto.Chat, 0, len(channelList.Datas))
	for _, v := range channelList.Datas {
		chats = append(chats, v.ToUnsafeChannel(selfId))
	}
	return chats
}
