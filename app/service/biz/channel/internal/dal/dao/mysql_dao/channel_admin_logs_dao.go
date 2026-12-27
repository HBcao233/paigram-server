package mysql_dao

import (
	"context"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

type ChannelAdminLogsDAO struct {
	db *sqlx.DB
}

func NewChannelAdminLogsDAO(db *sqlx.DB) *ChannelAdminLogsDAO {
	return &ChannelAdminLogsDAO{db: db}
}

func (dao *ChannelAdminLogsDAO) Insert(ctx context.Context, do *dataobject.ChannelAdminLogsDO) (int64, error) {
	query := "insert into channel_admin_log(channel_id, user_id, action_type, action_data, message_id, date2) values (:channel_id, :user_id, :action_type, nullif(:action_data, ''), :message_id, :date2)"
	r, err := dao.db.NamedExec(ctx, query, do)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}
