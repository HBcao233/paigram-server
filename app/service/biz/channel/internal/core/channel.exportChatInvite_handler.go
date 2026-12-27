package core

import (
	"unicode/utf8"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

func (c *ChannelCore) ChannelExportChatInvite(in *channelpb.TLChannelExportChatInvite) (*mtproto.ExportedChatInvite, error) {
	if in.AdminId <= 0 {
		return nil, mtproto.ErrChatAdminRequired
	}
	if in.ExpireDate < 0 || in.UsageLimit < 0 || utf8.RuneCountInString(in.Title) > 64 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	m, err := c.loadMutableChannel(in.ChannelId, in.AdminId)
	if err != nil {
		return nil, err
	}
	if err = ensureActiveChannel(m); err != nil {
		return nil, err
	}
	if !m.IsAdmin(in.AdminId) || !m.CanInvite(in.AdminId) {
		return nil, mtproto.ErrChatAdminRequired
	}

	now := unixNow()
	if in.ExpireDate > 0 && int64(in.ExpireDate) <= now {
		return nil, mtproto.ErrInputRequestInvalid
	}
	do := &dataobject.ChannelInvitesDO{
		ChannelId:     in.ChannelId,
		AdminId:       in.AdminId,
		Permanent:     in.ExpireDate == 0 && in.UsageLimit == 0,
		Revoked:       false,
		RequestNeeded: in.RequestNeeded,
		ExpireDate:    int64(in.ExpireDate),
		UsageLimit:    in.UsageLimit,
		Title:         in.Title,
		Date2:         now,
	}
	err = c.execTx(nil, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		if err2 := c.lockActiveChannelTx(tx, in.ChannelId); err2 != nil {
			result.Err = err2
			return
		}
		if in.LegacyRevokePermanent {
			if _, err2 := c.svcCtx.Dao.ChannelInvitesDAO.RevokePermanentTx(tx, in.ChannelId); err2 != nil {
				result.Err = err2
				return
			}
		}
		if err2 := c.insertInviteTx(tx, do); err2 != nil {
			result.Err = err2
			return
		}
	})
	if err != nil {
		return nil, err
	}
	return c.svcCtx.Dao.MakeChannelInviteExported(do), nil
}
