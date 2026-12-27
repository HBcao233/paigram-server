package mysql_dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/zeromicro/go-zero/core/logx"
)

type ChannelsDAO struct {
	db *sqlx.DB
}

func NewChannelsDAO(db *sqlx.DB) *ChannelsDAO {
	return &ChannelsDAO{db: db}
}

const channelsFields = "id, creator_user_id, access_hash, title, about, photo_id, megagroup, broadcast, username, usernames, hidden_prehistory, default_banned_rights, slowmode_seconds, join_request, join_to_send, signatures, participants_hidden, migrated_from_chat_id, migrated_from_max_id, available_min_id, ttl_period, noforwards, deactivated, participant_count, version, date"

func (dao *ChannelsDAO) Insert(ctx context.Context, do *dataobject.ChannelsDO) (lastInsertId, rowsAffected int64, err error) {
	query := "insert into channels(creator_user_id, access_hash, title, about, photo_id, megagroup, broadcast, username, usernames, hidden_prehistory, default_banned_rights, slowmode_seconds, join_request, join_to_send, signatures, participants_hidden, migrated_from_chat_id, migrated_from_max_id, available_min_id, ttl_period, noforwards, deactivated, participant_count, version, date) values (:creator_user_id, :access_hash, :title, :about, :photo_id, :megagroup, :broadcast, :username, :usernames, :hidden_prehistory, :default_banned_rights, :slowmode_seconds, :join_request, :join_to_send, :signatures, :participants_hidden, :migrated_from_chat_id, :migrated_from_max_id, :available_min_id, :ttl_period, :noforwards, :deactivated, :participant_count, :version, :date)"
	r, err := dao.db.NamedExec(ctx, query, do)
	if err != nil {
		logx.WithContext(ctx).Errorf("namedExec in ChannelsDAO.Insert(%v), error: %v", do, err)
		return
	}
	lastInsertId, err = r.LastInsertId()
	rowsAffected, err = r.RowsAffected()
	return
}

func (dao *ChannelsDAO) InsertTx(tx *sqlx.Tx, do *dataobject.ChannelsDO) (lastInsertId, rowsAffected int64, err error) {
	query := "insert into channels(creator_user_id, access_hash, title, about, photo_id, megagroup, broadcast, username, usernames, hidden_prehistory, default_banned_rights, slowmode_seconds, join_request, join_to_send, signatures, participants_hidden, migrated_from_chat_id, migrated_from_max_id, available_min_id, ttl_period, noforwards, deactivated, participant_count, version, date) values (:creator_user_id, :access_hash, :title, :about, :photo_id, :megagroup, :broadcast, :username, :usernames, :hidden_prehistory, :default_banned_rights, :slowmode_seconds, :join_request, :join_to_send, :signatures, :participants_hidden, :migrated_from_chat_id, :migrated_from_max_id, :available_min_id, :ttl_period, :noforwards, :deactivated, :participant_count, :version, :date)"
	r, err := tx.NamedExec(query, do)
	if err != nil {
		logx.WithContext(tx.Context()).Errorf("namedExec in ChannelsDAO.InsertTx(%v), error: %v", do, err)
		return
	}
	lastInsertId, err = r.LastInsertId()
	rowsAffected, err = r.RowsAffected()
	return
}

func (dao *ChannelsDAO) Select(ctx context.Context, id int64) (rValue *dataobject.ChannelsDO, err error) {
	do := &dataobject.ChannelsDO{}
	query := "select " + channelsFields + " from channels where id = ?"
	err = dao.db.QueryRowPartial(ctx, do, query, id)
	if err != nil {
		if !errors.Is(err, sqlx.ErrNotFound) {
			logx.WithContext(ctx).Errorf("queryx in ChannelsDAO.Select(_), error: %v", err)
			return
		}
		return nil, nil
	}
	return do, nil
}

func (dao *ChannelsDAO) SelectByMigratedFromChatId(ctx context.Context, chatId int64) (rValue *dataobject.ChannelsDO, err error) {
	do := &dataobject.ChannelsDO{}
	query := "select " + channelsFields + " from channels where migrated_from_chat_id = ? limit 1"
	err = dao.db.QueryRowPartial(ctx, do, query, chatId)
	if err != nil {
		if !errors.Is(err, sqlx.ErrNotFound) {
			logx.WithContext(ctx).Errorf("queryx in ChannelsDAO.SelectByMigratedFromChatId(_), error: %v", err)
			return
		}
		return nil, nil
	}
	return do, nil
}

func (dao *ChannelsDAO) SelectByMigratedFromChatIdForUpdateTx(tx *sqlx.Tx, chatId int64) (rValue *dataobject.ChannelsDO, err error) {
	do := &dataobject.ChannelsDO{}
	query := "select " + channelsFields + " from channels where migrated_from_chat_id = ? limit 1 for update"
	err = tx.QueryRowPartial(do, query, chatId)
	if err != nil {
		if !errors.Is(err, sqlx.ErrNotFound) {
			logx.WithContext(tx.Context()).Errorf("queryx in ChannelsDAO.SelectByMigratedFromChatIdForUpdateTx(_), error: %v", err)
			return nil, err
		}
		return nil, nil
	}
	return do, nil
}

func (dao *ChannelsDAO) SelectByIdList(ctx context.Context, idList []int64) (rList []dataobject.ChannelsDO, err error) {
	if len(idList) == 0 {
		return []dataobject.ChannelsDO{}, nil
	}
	query := fmt.Sprintf("select %s from channels where id in (%s)", channelsFields, sqlx.InInt64List(idList))
	if err := dao.db.QueryRowsPartial(ctx, &rList, query); err != nil {
		logx.WithContext(ctx).Errorf("queryx in ChannelsDAO.SelectByIdList(_), error: %v", err)
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelsDAO) UpdateTitle(ctx context.Context, title string, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set title = ?, version = version + 1, date = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, title, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateTitleTx(tx *sqlx.Tx, title string, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set title = ?, version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, title, date, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateAbout(ctx context.Context, about string, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set about = ?, version = version + 1, date = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, about, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateAboutTx(tx *sqlx.Tx, about string, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set about = ?, version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, about, date, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdatePhotoId(ctx context.Context, photoId int64, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set photo_id = ?, version = version + 1, date = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, photoId, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdatePhotoIdTx(tx *sqlx.Tx, photoId int64, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set photo_id = ?, version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, photoId, date, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateHiddenPrehistory(ctx context.Context, hidden bool, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set hidden_prehistory = ?, version = version + 1, date = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, hidden, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateHiddenPrehistoryTx(tx *sqlx.Tx, hidden bool, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set hidden_prehistory = ?, version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, hidden, date, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) TouchTx(tx *sqlx.Tx, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, date, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateParticipantCountDeltaTx(tx *sqlx.Tx, delta int32, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set participant_count = greatest(participant_count + ?, 0), version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, delta, date, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateDefaultBannedRights(ctx context.Context, rights int64, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set default_banned_rights = ?, version = version + 1, date = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, rights, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateParticipantCount(ctx context.Context, count int32, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set participant_count = ?, version = version + 1, date = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, count, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateParticipantCountTx(tx *sqlx.Tx, count int32, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set participant_count = ?, version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, count, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateDeactivated(ctx context.Context, deactivated bool, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set deactivated = ?, version = version + 1, date = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, deactivated, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateDeactivatedTx(tx *sqlx.Tx, deactivated bool, date int64, id int64) (rowsAffected int64, err error) {
	query := "update channels set deactivated = ?, version = version + 1, date = ? where id = ?"
	r, err := tx.Exec(query, deactivated, date, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelsDAO) UpdateAvailableMinId(ctx context.Context, availableMinId int32, id int64) (rowsAffected int64, err error) {
	query := "update channels set available_min_id = ? where id = ?"
	r, err := dao.db.Exec(ctx, query, availableMinId, id)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

var _ = sql.ErrNoRows
