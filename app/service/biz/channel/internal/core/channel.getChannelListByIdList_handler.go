package core

import (
	"errors"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
)

func (c *ChannelCore) ChannelGetChannelListByIdList(in *channelpb.TLChannelGetChannelListByIdList) (*channelpb.Vector_MutableChannel, error) {
	rValue := &channelpb.Vector_MutableChannel{
		Datas: make([]*channelpb.MutableChannel, 0, len(in.IdList)),
	}
	for _, id := range in.IdList {
		mChannel, err := c.svcCtx.Dao.GetMutableChannel(c.ctx, id, in.SelfUserId)
		if err != nil {
			if errors.Is(err, mtproto.ErrChannelInvalid) {
				continue
			}
			c.Logger.Errorf("channel.getChannelListByIdList - load %d error: %v", id, err)
			return nil, err
		}
		if mChannel != nil {
			rValue.Datas = append(rValue.Datas, mChannel)
		}
	}
	return rValue, nil
}
