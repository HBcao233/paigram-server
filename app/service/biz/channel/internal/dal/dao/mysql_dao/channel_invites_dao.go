package mysql_dao

import (
	"context"
	"database/sql"
	"errors"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/zeromicro/go-zero/core/logx"
)

type ChannelInvitesDAO struct {
	db *sqlx.DB
}

func NewChannelInvitesDAO(db *sqlx.DB) *ChannelInvitesDAO {
	return &ChannelInvitesDAO{db: db}
}

const channelInviteFields = "id, channel_id, admin_id, migrated_to_id, link, permanent, revoked, request_needed, start_date, expire_date, usage_limit, usage2, requested, title, date2, state"

func (dao *ChannelInvitesDAO) Insert(ctx context.Context, do *dataobject.ChannelInvitesDO) (lastInsertId, rowsAffected int64, err error) {
	query := "insert into channel_invites(channel_id, admin_id, link, permanent, revoked, request_needed, start_date, expire_date, usage_limit, usage2, requested, title, date2) values (:channel_id, :admin_id, :link, :permanent, :revoked, :request_needed, :start_date, :expire_date, :usage_limit, :usage2, :requested, :title, :date2)"
	r, err := dao.db.NamedExec(ctx, query, do)
	if err != nil {
		logx.WithContext(ctx).Errorf("namedExec in ChannelInvitesDAO.Insert(%v), error: %v", do, err)
		return
	}
	lastInsertId, _ = r.LastInsertId()
	rowsAffected, _ = r.RowsAffected()
	return
}

func (dao *ChannelInvitesDAO) InsertTx(tx *sqlx.Tx, do *dataobject.ChannelInvitesDO) (lastInsertId, rowsAffected int64, err error) {
	query := "insert into channel_invites(channel_id, admin_id, link, permanent, revoked, request_needed, start_date, expire_date, usage_limit, usage2, requested, title, date2) values (:channel_id, :admin_id, :link, :permanent, :revoked, :request_needed, :start_date, :expire_date, :usage_limit, :usage2, :requested, :title, :date2)"
	r, err := tx.NamedExec(query, do)
	if err != nil {
		logx.WithContext(tx.Context()).Errorf("namedExec in ChannelInvitesDAO.InsertTx(%v), error: %v", do, err)
		return
	}
	lastInsertId, _ = r.LastInsertId()
	rowsAffected, _ = r.RowsAffected()
	return
}

func (dao *ChannelInvitesDAO) SelectByLink(ctx context.Context, link string) (*dataobject.ChannelInvitesDO, error) {
	do := &dataobject.ChannelInvitesDO{}
	query := "select " + channelInviteFields + " from channel_invites where link = ?"
	err := dao.db.QueryRowPartial(ctx, do, query, link)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return do, nil
}

func (dao *ChannelInvitesDAO) SelectListByChannel(ctx context.Context, channelId int64) (rList []dataobject.ChannelInvitesDO, err error) {
	query := "select " + channelInviteFields + " from channel_invites where channel_id = ?"
	if err := dao.db.QueryRowsPartial(ctx, &rList, query, channelId); err != nil {
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelInvitesDAO) SelectListByAdminId(ctx context.Context, channelId, adminId int64) (rList []dataobject.ChannelInvitesDO, err error) {
	query := "select " + channelInviteFields + " from channel_invites where channel_id = ? and admin_id = ?"
	if err := dao.db.QueryRowsPartial(ctx, &rList, query, channelId, adminId); err != nil {
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelInvitesDAO) IncrementUsage2Tx(tx *sqlx.Tx, link string, now int64) (rowsAffected int64, err error) {
	query := "update channel_invites set usage2 = usage2 + 1 where link = ? and revoked = 0 and (start_date = 0 or start_date <= ?) and (expire_date = 0 or expire_date >= ?) and (usage_limit = 0 or usage2 < usage_limit)"
	r, err := tx.Exec(query, link, now, now)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelInvitesDAO) IncrementRequestedTx(tx *sqlx.Tx, id int64) (rowsAffected int64, err error) {
	query := "update channel_invites set requested = requested + 1 where id = ? and request_needed = 1"
	r, err := tx.Exec(query, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelInvitesDAO) RevokePermanentTx(tx *sqlx.Tx, channelId int64) (rowsAffected int64, err error) {
	query := "update channel_invites set revoked = 1 where channel_id = ? and permanent = 1 and revoked = 0"
	r, err := tx.Exec(query, channelId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

var _ = sql.ErrNoRows
