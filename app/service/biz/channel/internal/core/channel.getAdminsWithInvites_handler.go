package core

import (
	"github.com/teamgram/marmota/pkg/container2"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
)

// ChannelGetAdminsWithInvites
// channel.getAdminsWithInvites self_id:long channel_id:long = Vector<ChatAdminWithInvites>;
func (c *ChannelCore) ChannelGetAdminsWithInvites(in *chatpb.TLChatGetAdminsWithInvites) (*chatpb.Vector_ChatAdminWithInvites, error) {
	var (
		rAdmins        []*mtproto.ChatAdminWithInvites
		canInviteUsers []int64
	)

	m, err := c.loadMutableChannel(in.ChatId)
	if err != nil {
		c.Logger.Errorf("channel.getAdminsWithInvites - loadMutableChannel error: %v", err)
		return nil, mtproto.ErrPeerIdInvalid
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.CanInvite(in.SelfId) {
		return nil, mtproto.ErrChatAdminRequired
	}
	if err = c.ensureMigratedChatInvites(in.ChatId, m.MigratedFromChatId()); err != nil {
		c.Logger.Errorf("channel.getAdminsWithInvites - ensureMigratedChatInvites error: %v", err)
	}

	for _, p := range m.ChannelParticipants {
		userId := channelpb.ChannelParticipantUserId(p)
		if userId != 0 && m.CanInvite(userId) {
			canInviteUsers = append(canInviteUsers, userId)
		}
	}

	doList, err := c.svcCtx.Dao.ChannelInvitesDAO.SelectListByChannel(c.ctx, in.ChatId)
	if err != nil {
		c.Logger.Errorf("channel.getAdminsWithInvites - SelectListByChannel error: %v", err)
		return nil, err
	}
	for i := range doList {
		v := &doList[i]
		if ok := container2.ContainsInt64(canInviteUsers, v.AdminId); !ok {
			continue
		}

		var admin *mtproto.ChatAdminWithInvites
		for _, a := range rAdmins {
			if a.AdminId == v.AdminId {
				admin = a
				break
			}
		}
		if admin == nil {
			admin = mtproto.MakeTLChatAdminWithInvites(&mtproto.ChatAdminWithInvites{
				AdminId:             v.AdminId,
				InvitesCount:        0,
				RevokedInvitesCount: 0,
			}).To_ChatAdminWithInvites()
			rAdmins = append(rAdmins, admin)
		}
		if v.Revoked {
			admin.RevokedInvitesCount++
		} else {
			admin.InvitesCount++
		}
	}

	return &chatpb.Vector_ChatAdminWithInvites{
		Datas: rAdmins,
	}, nil
}
