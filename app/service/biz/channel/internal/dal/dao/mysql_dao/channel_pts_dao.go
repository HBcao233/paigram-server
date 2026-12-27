package mysql_dao

import (
	"context"
	"errors"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

type ChannelPtsDAO struct {
	db *sqlx.DB
}

func NewChannelPtsDAO(db *sqlx.DB) *ChannelPtsDAO {
	return &ChannelPtsDAO{db: db}
}

func (dao *ChannelPtsDAO) EnsureTx(tx *sqlx.Tx, channelId int64) error {
	query := "insert ignore into channel_pts(channel_id, pts, qts, seq) values (?, 1, 0, 0)"
	_, err := tx.Exec(query, channelId)
	return err
}

func (dao *ChannelPtsDAO) SetAtLeastTx(tx *sqlx.Tx, pts int32, channelId int64) error {
	if pts < 1 {
		pts = 1
	}
	_, err := tx.Exec("insert into channel_pts(channel_id, pts, qts, seq) values (?, ?, 0, 0) on duplicate key update pts = greatest(pts, values(pts))", channelId, pts)
	return err
}

func (dao *ChannelPtsDAO) Select(ctx context.Context, channelId int64) (*dataobject.ChannelPtsDO, error) {
	do := &dataobject.ChannelPtsDO{}
	query := "select channel_id, pts, qts, seq from channel_pts where channel_id = ?"
	err := dao.db.QueryRowPartial(ctx, do, query, channelId)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return do, nil
}

func (dao *ChannelPtsDAO) IncrementTx(tx *sqlx.Tx, channelId int64) (int32, error) {
	if _, err := tx.Exec("update channel_pts set pts = pts + 1 where channel_id = ?", channelId); err != nil {
		return 0, err
	}
	do := &dataobject.ChannelPtsDO{}
	if err := tx.QueryRowPartial(do, "select channel_id, pts, qts, seq from channel_pts where channel_id = ?", channelId); err != nil {
		return 0, err
	}
	return do.Pts, nil
}
