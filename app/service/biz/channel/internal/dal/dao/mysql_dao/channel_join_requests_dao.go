package mysql_dao

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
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
