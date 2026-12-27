package mysql_dao

import (
	"context"
	"errors"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

type ChannelMessagesDAO struct {
	db *sqlx.DB
}

func NewChannelMessagesDAO(db *sqlx.DB) *ChannelMessagesDAO {
	return &ChannelMessagesDAO{db: db}
}

func (dao *ChannelMessagesDAO) InsertTx(tx *sqlx.Tx, do *dataobject.ChannelMessagesDO) error {
	query := "insert into channel_messages(channel_id, id, pts, sender_user_id, message_data, mentioned, pinned, replies, reactions, date2, ttl_period, deleted) values (:channel_id, :id, :pts, :sender_user_id, nullif(:message_data, ''), :mentioned, :pinned, :replies, :reactions, :date2, :ttl_period, :deleted)"
	_, err := tx.NamedExec(query, do)
	return err
}

func (dao *ChannelMessagesDAO) InsertIgnoreTx(tx *sqlx.Tx, do *dataobject.ChannelMessagesDO) error {
	query := "insert ignore into channel_messages(channel_id, id, pts, sender_user_id, message_data, mentioned, pinned, replies, reactions, date2, ttl_period, deleted) values (:channel_id, :id, :pts, :sender_user_id, nullif(:message_data, ''), :mentioned, :pinned, :replies, :reactions, :date2, :ttl_period, :deleted)"
	_, err := tx.NamedExec(query, do)
	return err
}

func (dao *ChannelMessagesDAO) SelectById(ctx context.Context, channelId int64, id int32) (*dataobject.ChannelMessagesDO, error) {
	do := &dataobject.ChannelMessagesDO{}
	query := "select channel_id, id, pts, sender_user_id, message_data, mentioned, pinned, replies, reactions, date2, ttl_period, deleted from channel_messages where channel_id = ? and id = ?"
	err := dao.db.QueryRowPartial(ctx, do, query, channelId, id)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return do, nil
}
