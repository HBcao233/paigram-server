package core

import (
	"github.com/teamgram/proto/mtproto"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
)

// ChannelGetExportedChatInvites
// channel.getExportedChatInvites channel_id:long admin_id:long revoked:bool offset_date:int offset_link:string limit:int = Vector<ExportedChatInvite>;
func (c *ChannelCore) ChannelGetExportedChatInvites(in *chatpb.TLChatGetExportedChatInvites) (*chatpb.Vector_ExportedChatInvite, error) {
	var (
		rInvites []*mtproto.ExportedChatInvite
		limit    = in.Limit
	)

	if limit == 0 {
		limit = 50
	}

	m, err := c.loadMutableChannel(in.ChatId, in.AdminId)
	if err != nil {
		c.Logger.Errorf("channel.getExportedChatInvites - loadMutableChannel error: %v", err)
		return nil, mtproto.ErrPeerIdInvalid
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.CanInvite(in.AdminId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	if err = c.ensureMigratedChatInvites(in.ChatId, m.MigratedFromChatId()); err != nil {
		c.Logger.Errorf("channel.getExportedChatInvites - ensureMigratedChatInvites error: %v", err)
	}

	doList, err := c.svcCtx.Dao.ChannelInvitesDAO.SelectListByAdminId(c.ctx, in.ChatId, in.AdminId)
	if err != nil {
		c.Logger.Errorf("channel.getExportedChatInvites - SelectListByAdminId error: %v", err)
		return nil, err
	}
	for i := range doList {
		v := &doList[i]
		if in.Revoked {
			if v.Revoked {
				rInvites = append(rInvites, c.svcCtx.Dao.MakeChannelInviteExported(v))
			}
		} else {
			if !v.Revoked {
				rInvites = append(rInvites, c.svcCtx.Dao.MakeChannelInviteExported(v))
			}
		}
	}
	if rInvites == nil {
		rInvites = []*mtproto.ExportedChatInvite{}
	}

	offset := -1
	if in.OffsetLink.GetValue() != "" && in.OffsetDate.GetValue() != 0 {
		for i, v := range rInvites {
			if in.OffsetLink.GetValue() == v.Link && in.OffsetDate.GetValue() == v.Date {
				offset = i
				break
			}
		}
	} else {
		offset = 0
	}

	if offset == -1 {
		rInvites = rInvites[0:0]
	} else if len(rInvites) > offset+int(limit) {
		rInvites = rInvites[offset : offset+int(limit)]
	} else {
		rInvites = rInvites[offset:]
	}

	return &chatpb.Vector_ExportedChatInvite{
		Datas: rInvites,
	}, nil
}
