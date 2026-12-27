package core

import (
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func (c *ChannelCore) ChannelExportChatInvite(in *channelpb.TLChannelExportChatInvite) (*mtproto.ExportedChatInvite, error) {
	m, err := c.loadMutableChannel(in.ChannelId, in.AdminId)
	if err != nil {
		return nil, err
	}
	if in.AdminId != 0 && !m.IsAdmin(in.AdminId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	do := &dataobject.ChannelInvitesDO{
		ChannelId:     in.ChannelId,
		AdminId:       in.AdminId,
		Link:          channelpb.GenChannelInviteHash(),
		Permanent:     false,
		Revoked:       false,
		RequestNeeded: in.RequestNeeded,
		ExpireDate:    int64(in.ExpireDate),
		UsageLimit:    in.UsageLimit,
		Title:         in.Title,
		Date2:         unixNow(),
	}
	if _, _, err = c.svcCtx.Dao.ChannelInvitesDAO.Insert(c.ctx, do); err != nil {
		return nil, err
	}
	return c.svcCtx.Dao.MakeChannelInviteExported(do), nil
}
