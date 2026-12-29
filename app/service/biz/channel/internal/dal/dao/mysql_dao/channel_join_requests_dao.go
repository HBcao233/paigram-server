package mysql_dao

import (
	"context"
	"errors"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/zeromicro/go-zero/core/logx"
)

type ChannelJoinRequestsDAO struct {
	db *sqlx.DB
}

func NewChannelJoinRequestsDAO(db *sqlx.DB) *ChannelJoinRequestsDAO {
	return &ChannelJoinRequestsDAO{db: db}
}

func (dao *ChannelJoinRequestsDAO) InsertIgnorePendingTx(tx *sqlx.Tx, channelId, userId, inviteId, now int64) (rowsAffected int64, err error) {
	query := "insert ignore into channel_join_requests(channel_id, user_id, invite_id, state, date2) values (?, ?, ?, 0, ?)"
	r, err := tx.Exec(query, channelId, userId, inviteId, now)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelJoinRequestsDAO) SelectByChannelAndUserForUpdateTx(tx *sqlx.Tx, channelId, userId int64) (*dataobject.ChannelJoinRequestsDO, error) {
	do := &dataobject.ChannelJoinRequestsDO{}
	query := "select id, channel_id, user_id, invite_id, state, date2 from channel_join_requests where channel_id = ? and user_id = ? for update"
	err := tx.QueryRowPartial(do, query, channelId, userId)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return do, nil
}

func (dao *ChannelJoinRequestsDAO) ResetPendingTx(tx *sqlx.Tx, id, inviteId, now int64) (rowsAffected int64, err error) {
	query := "update channel_join_requests set invite_id = ?, state = 0, date2 = ? where id = ?"
	r, err := tx.Exec(query, inviteId, now, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelJoinRequestsDAO) SelectPendingByChannel(ctx context.Context, channelId, inviteId int64) (rList []dataobject.ChannelJoinRequestsDO, err error) {
	query := "select id, channel_id, user_id, invite_id, state, date2 from channel_join_requests where channel_id = ? and state = 0"
	args := []interface{}{channelId}
	if inviteId > 0 {
		query += " and invite_id = ?"
		args = append(args, inviteId)
	}
	query += " order by date2 desc, id desc"
	if err = dao.db.QueryRowsPartial(ctx, &rList, query, args...); err != nil {
		logx.WithContext(ctx).Errorf("queryx in ChannelJoinRequestsDAO.SelectPendingByChannel(%d, %d), error: %v", channelId, inviteId, err)
		return nil, err
	}
	return rList, nil
}
