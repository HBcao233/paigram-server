// Copyright (c) 2026-present, Teamgram Authors.
// All rights reserved.
//
// Author: teamgramio (teamgram.io@gmail.com)

package channelmsg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	"github.com/zeromicro/go-zero/core/jsonx"
)

type MessageDO struct {
	ChannelId    int64  `db:"channel_id" json:"channel_id"`
	Id           int32  `db:"id" json:"id"`
	Pts          int32  `db:"pts" json:"pts"`
	SenderUserId int64  `db:"sender_user_id" json:"sender_user_id"`
	MessageData  string `db:"message_data" json:"message_data"`
	Mentioned    bool   `db:"mentioned" json:"mentioned"`
	Pinned       bool   `db:"pinned" json:"pinned"`
	Replies      string `db:"replies" json:"replies"`
	Reactions    string `db:"reactions" json:"reactions"`
	Date2        int64  `db:"date2" json:"date2"`
	TtlPeriod    int32  `db:"ttl_period" json:"ttl_period"`
	Deleted      bool   `db:"deleted" json:"deleted"`
}

const messageFields = "channel_id, id, pts, sender_user_id, ifnull(message_data, '') as message_data, mentioned, pinned, replies, reactions, date2, ttl_period, deleted"

const messageFieldsM = "m.channel_id, m.id, m.pts, m.sender_user_id, ifnull(m.message_data, '') as message_data, m.mentioned, m.pinned, m.replies, m.reactions, m.date2, m.ttl_period, m.deleted"

type Store struct {
	db *sqlx.DB
}

func NewStore(db *sqlx.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *sqlx.DB {
	return s.db
}

func (s *Store) SelectAvailableMinID(ctx context.Context, channelId, userId int64) (int32, error) {
	type row struct {
		AvailableMinId int32 `db:"available_min_id"`
	}
	r := &row{}
	err := s.db.QueryRowPartial(ctx, r,
		"select available_min_id from channel_participants where channel_id = ? and user_id = ? and state = 0",
		channelId, userId)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return 0, nil
		}
		return 0, err
	}
	return r.AvailableMinId, nil
}

func (s *Store) SelectParticipantIDs(ctx context.Context, channelId int64) ([]int64, error) {
	var ids []int64
	err := s.db.QueryRowsPartial(ctx, &ids,
		"select user_id from channel_participants where channel_id = ? and state = 0 order by user_id asc",
		channelId)
	if err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return ids, nil
}

func (s *Store) SelectPts(ctx context.Context, channelId int64) (int32, error) {
	type row struct {
		Pts int32 `db:"pts"`
	}
	r := &row{}
	err := s.db.QueryRowPartial(ctx, r, "select pts from channel_pts where channel_id = ?", channelId)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return 0, nil
		}
		return 0, err
	}
	return r.Pts, nil
}

// SelectActiveChannelPts 在一次查询中同时返回频道当前 pts 与用户是否仍为有效成员。
func (s *Store) SelectActiveChannelPts(ctx context.Context, channelId, userId int64) (int32, bool, error) {
	type row struct {
		Pts    int32 `db:"pts"`
		Active int32 `db:"active"`
	}
	r := &row{}
	query := "select ifnull(cp.pts, 0) as pts, case when exists(select 1 from channel_participants p where p.channel_id = c.id and p.user_id = ? and p.state = 0) then 1 else 0 end as active from channels c left join channel_pts cp on cp.channel_id = c.id where c.id = ? and c.deactivated = 0"
	if err := s.db.QueryRowPartial(ctx, r, query, userId, channelId); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return r.Pts, r.Active > 0, nil
}

func (s *Store) SelectPtsTx(tx *sqlx.Tx, channelId int64) (int32, error) {
	type row struct {
		Pts int32 `db:"pts"`
	}
	r := &row{}
	err := tx.QueryRowPartial(r, "select pts from channel_pts where channel_id = ?", channelId)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return 0, nil
		}
		return 0, err
	}
	return r.Pts, nil
}

func (s *Store) LockPtsTx(tx *sqlx.Tx, channelId int64) (int32, error) {
	if _, err := tx.Exec("insert ignore into channel_pts(channel_id, pts, qts, seq) values (?, 1, 0, 0)", channelId); err != nil {
		return 0, err
	}
	type row struct {
		Pts int32 `db:"pts"`
	}
	r := &row{}
	if err := tx.QueryRowPartial(r, "select pts from channel_pts where channel_id = ? for update", channelId); err != nil {
		return 0, err
	}
	return r.Pts, nil
}

// LockPtsIfExistsTx 只锁定已存在的 channel_pts 行，不创建新行。
func (s *Store) LockPtsIfExistsTx(tx *sqlx.Tx, channelId int64) (int32, bool, error) {
	type row struct {
		Pts int32 `db:"pts"`
	}
	r := &row{}
	if err := tx.QueryRowPartial(r, "select pts from channel_pts where channel_id = ? for update", channelId); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return r.Pts, true, nil
}

func (s *Store) IncrementPtsTx(tx *sqlx.Tx, channelId int64) (int32, error) {
	return s.IncrementPtsByTx(tx, channelId, 1)
}

func (s *Store) IncrementPtsByTx(tx *sqlx.Tx, channelId int64, ptsCount int32) (int32, error) {
	pts, err := s.LockPtsTx(tx, channelId)
	if err != nil {
		return 0, err
	}
	return s.AddLockedPtsTx(tx, channelId, pts, ptsCount)
}

// AddLockedPtsTx 在调用方已锁定 channel_pts 行后原子推进 pts。
func (s *Store) AddLockedPtsTx(tx *sqlx.Tx, channelId int64, pts, ptsCount int32) (int32, error) {
	if ptsCount <= 0 {
		ptsCount = 1
	}
	pts += ptsCount
	if _, err := tx.Exec("update channel_pts set pts = ? where channel_id = ?", pts, channelId); err != nil {
		return 0, err
	}
	return pts, nil
}

type PtsUpdateDO struct {
	Id         int64  `db:"id" json:"id"`
	ChannelId  int64  `db:"channel_id" json:"channel_id"`
	Pts        int32  `db:"pts" json:"pts"`
	PtsCount   int32  `db:"pts_count" json:"pts_count"`
	UpdateType int32  `db:"update_type" json:"update_type"`
	UpdateData string `db:"update_data" json:"update_data"`
	Date2      int64  `db:"date2" json:"date2"`
}

// PtsUpdatesRetentionSeconds bounds the persistent channel difference log.
// Older rows are pruned opportunistically when new updates are appended; a
// client whose pts is older than the retained log receives channelDifferenceTooLong.
const PtsUpdatesRetentionSeconds int64 = 7 * 24 * 3600

// AppendPtsUpdatesTx 在当前事务中追加一条或多条频道更新日志。
// 同一次变更产生的多个 Update 共享同一个 pts，只有第一条带 pts_count。
func (s *Store) AppendPtsUpdatesTx(tx *sqlx.Tx, channelId int64, pts, ptsCount int32, updates ...*mtproto.Update) error {
	if len(updates) == 0 {
		return nil
	}
	date2 := time.Now().Unix()
	first := true
	for _, update := range updates {
		if update == nil {
			continue
		}
		updateData, err := jsonx.MarshalToString(update)
		if err != nil {
			return err
		}
		count := int32(0)
		if first {
			count = ptsCount
			first = false
		}
		if _, err = tx.Exec(
			"insert into channel_pts_updates(channel_id, pts, pts_count, update_type, update_data, date2) values (?, ?, ?, ?, ?, ?)",
			channelId, pts, count, mtproto.GetUpdateType(update), updateData, date2); err != nil {
			return err
		}
	}
	_, err := tx.Exec(
		"delete from channel_pts_updates where channel_id = ? and date2 < ?",
		channelId, date2-PtsUpdatesRetentionSeconds)
	return err
}

func (s *Store) SelectPtsUpdatesByGtPts(ctx context.Context, channelId int64, pts int32, limit int32) ([]PtsUpdateDO, error) {
	if limit <= 0 || limit > 5000 {
		limit = 5000
	}
	var rows []PtsUpdateDO
	query := "select id, channel_id, pts, pts_count, update_type, update_data, date2 from channel_pts_updates where channel_id = ? and pts > ? order by pts asc, id asc limit ?"
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, pts, limit); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []PtsUpdateDO{}
	}
	return rows, nil
}

func (s *Store) SelectPtsUpdatesByPtsRange(ctx context.Context, channelId int64, gtPts, ltePts, limit int32) ([]PtsUpdateDO, error) {
	if limit <= 0 || limit > 5001 {
		limit = 5001
	}
	var rows []PtsUpdateDO
	query := "select id, channel_id, pts, pts_count, update_type, update_data, date2 from channel_pts_updates where channel_id = ? and pts > ? and pts <= ? order by pts asc, id asc limit ?"
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, gtPts, ltePts, limit); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []PtsUpdateDO{}
	}
	return rows, nil
}

func (s *Store) SelectFirstPtsUpdate(ctx context.Context, channelId int64) (*PtsUpdateDO, error) {
	do := &PtsUpdateDO{}
	query := "select id, channel_id, pts, pts_count, update_type, update_data, date2 from channel_pts_updates where channel_id = ? order by pts asc, id asc limit 1"
	if err := s.db.QueryRowPartial(ctx, do, query, channelId); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return do, nil
}

func (s *Store) NextMessageIDTx(tx *sqlx.Tx, channelId int64) (int32, error) {
	type row struct {
		MaxId int32 `db:"max_id"`
	}
	r := &row{}
	if err := tx.QueryRowPartial(r, "select ifnull(max(id), 0) as max_id from channel_messages where channel_id = ?", channelId); err != nil {
		return 0, err
	}
	return r.MaxId + 1, nil
}

func (s *Store) InsertTx(tx *sqlx.Tx, do *MessageDO) error {
	query := "insert into channel_messages(channel_id, id, pts, sender_user_id, message_data, mentioned, pinned, replies, reactions, date2, ttl_period, deleted) values (:channel_id, :id, :pts, :sender_user_id, nullif(:message_data, ''), :mentioned, :pinned, :replies, :reactions, :date2, :ttl_period, :deleted)"
	_, err := tx.NamedExec(query, do)
	return err
}

func (s *Store) SelectByID(ctx context.Context, channelId int64, id int32) (*MessageDO, error) {
	do := &MessageDO{}
	query := "select " + messageFields + " from channel_messages where channel_id = ? and id = ? and deleted = 0"
	err := s.db.QueryRowPartial(ctx, do, query, channelId, id)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return do, nil
}

func (s *Store) SelectByIDs(ctx context.Context, channelId int64, ids []int32) ([]MessageDO, error) {
	if len(ids) == 0 {
		return []MessageDO{}, nil
	}
	query := fmt.Sprintf("select %s from channel_messages where channel_id = ? and deleted = 0 and id in (%s) order by id asc",
		messageFields, sqlx.InInt32List(ids))
	var rows []MessageDO
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []MessageDO{}
	}
	return rows, nil
}

func (s *Store) rangeWhere(alias, order string, date bool) string {
	if alias != "" {
		alias += "."
	}
	base := alias + "channel_id = ? and " + alias + "deleted = 0"
	if date {
		// 按日期游标分页时，游标只作用于 date2，不能当作消息 ID 使用。
		if order == "backward" {
			base += " and " + alias + "date2 < ?"
		} else {
			base += " and " + alias + "date2 >= ?"
		}
	} else {
		if order == "backward" {
			base += " and " + alias + "id < ?"
		} else {
			base += " and " + alias + "id >= ?"
		}
	}
	base += " and " + alias + "id > ?"
	base += " and (? = 0 or " + alias + "id <= ?)"
	if order == "backward" {
		base += " order by " + alias + "id desc"
	} else {
		base += " order by " + alias + "id asc"
	}
	base += " limit ?"
	return base
}

func (s *Store) selectRange(ctx context.Context, channelId int64, order string, date bool, cursor int32, minId, maxId, limit int32) ([]MessageDO, error) {
	if limit <= 0 {
		return []MessageDO{}, nil
	}
	if minId < 0 {
		minId = 0
	}
	where := s.rangeWhere("", order, date)
	query := "select " + messageFields + " from channel_messages where " + where
	args := []interface{}{channelId, cursor}
	args = append(args, minId, maxId, maxId, limit)
	var rows []MessageDO
	if err := s.db.QueryRowsPartial(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []MessageDO{}
	}
	return rows, nil
}

func (s *Store) BackwardByOffsetID(ctx context.Context, channelId int64, offsetId, minId, maxId, limit int32) ([]MessageDO, error) {
	return s.selectRange(ctx, channelId, "backward", false, offsetId, minId, maxId, limit)
}

func (s *Store) ForwardByOffsetID(ctx context.Context, channelId int64, offsetId, minId, maxId, limit int32) ([]MessageDO, error) {
	return s.selectRange(ctx, channelId, "forward", false, offsetId, minId, maxId, limit)
}

func (s *Store) BackwardByOffsetDate(ctx context.Context, channelId int64, offsetDate, minId, maxId, limit int32) ([]MessageDO, error) {
	return s.selectRange(ctx, channelId, "backward", true, offsetDate, minId, maxId, limit)
}

func (s *Store) ForwardByOffsetDate(ctx context.Context, channelId int64, offsetDate, minId, maxId, limit int32) ([]MessageDO, error) {
	return s.selectRange(ctx, channelId, "forward", true, offsetDate, minId, maxId, limit)
}

func (s *Store) SelectPinned(ctx context.Context, channelId int64, minId int32) ([]MessageDO, error) {
	query := "select " + messageFields + " from channel_messages where channel_id = ? and deleted = 0 and pinned = 1 and id > ? order by id desc"
	var rows []MessageDO
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, minId); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []MessageDO{}
	}
	return rows, nil
}

func (s *Store) SelectPinnedIDs(ctx context.Context, channelId int64, minId int32) ([]int32, error) {
	var ids []int32
	query := "select id from channel_messages where channel_id = ? and deleted = 0 and pinned = 1 and id > ? order by id desc"
	if err := s.db.QueryRowsPartial(ctx, &ids, query, channelId, minId); err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []int32{}
	}
	return ids, nil
}

func (s *Store) HasPinnedMessagesTx(tx *sqlx.Tx, channelId int64) (bool, error) {
	type row struct {
		Id int32 `db:"id"`
	}
	r := &row{}
	if err := tx.QueryRowPartial(r, "select id from channel_messages where channel_id = ? and deleted = 0 and pinned = 1 limit 1", channelId); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *Store) SelectPinnedIDsForUpdateTx(tx *sqlx.Tx, channelId int64) ([]int32, error) {
	var ids []int32
	query := "select id from channel_messages where channel_id = ? and deleted = 0 and pinned = 1 order by id desc for update"
	if err := tx.QueryRowsPartial(&ids, query, channelId); err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []int32{}
	}
	return ids, nil
}

func (s *Store) SelectLastTwoPinnedIDs(ctx context.Context, channelId int64) ([]int32, error) {
	var ids []int32
	query := "select id from channel_messages where channel_id = ? and deleted = 0 and pinned = 1 order by id desc limit 2"
	if err := s.db.QueryRowsPartial(ctx, &ids, query, channelId); err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []int32{}
	}
	return ids, nil
}

func (s *Store) UpdatePinned(ctx context.Context, channelId int64, id int32, pinned bool) (int64, error) {
	r, err := s.db.Exec(ctx,
		"update channel_messages set pinned = ? where channel_id = ? and id = ? and deleted = 0",
		pinned, channelId, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) UpdateUnpinnedAll(ctx context.Context, channelId int64) (int64, error) {
	r, err := s.db.Exec(ctx,
		"update channel_messages set pinned = 0 where channel_id = ? and pinned = 1 and deleted = 0",
		channelId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) UpdateMessageData(ctx context.Context, channelId int64, id int32, messageData string) (int64, error) {
	r, err := s.db.Exec(ctx,
		"update channel_messages set message_data = nullif(?, '') where channel_id = ? and id = ? and deleted = 0",
		messageData, channelId, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) UpdateMessageDataTx(tx *sqlx.Tx, channelId int64, id int32, messageData string, mentioned bool) (int64, error) {
	r, err := tx.Exec(
		"update channel_messages set message_data = nullif(?, ''), mentioned = ? where channel_id = ? and id = ? and deleted = 0",
		messageData, mentioned, channelId, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) UpdatePinnedTx(tx *sqlx.Tx, channelId int64, id int32, pinned bool) (int64, error) {
	r, err := tx.Exec(
		"update channel_messages set pinned = ? where channel_id = ? and id = ? and deleted = 0",
		pinned, channelId, id)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) UpdateUnpinnedAllTx(tx *sqlx.Tx, channelId int64) (int64, error) {
	r, err := tx.Exec(
		"update channel_messages set pinned = 0 where channel_id = ? and pinned = 1 and deleted = 0",
		channelId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) SoftDeleteByIDsTx(tx *sqlx.Tx, channelId int64, ids []int32) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	query := fmt.Sprintf("update channel_messages set deleted = 1, pinned = 0 where channel_id = ? and id in (%s)", sqlx.InInt32List(ids))
	r, err := tx.Exec(query, channelId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) SoftDeleteByIDs(ctx context.Context, channelId int64, ids []int32) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	query := fmt.Sprintf("update channel_messages set deleted = 1, pinned = 0 where channel_id = ? and id in (%s)", sqlx.InInt32List(ids))
	r, err := s.db.Exec(ctx, query, channelId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) SoftDeleteAllTx(tx *sqlx.Tx, channelId int64, maxId int32) (int64, error) {
	if maxId <= 0 {
		r, err := tx.Exec("update channel_messages set deleted = 1, pinned = 0 where channel_id = ? and deleted = 0", channelId)
		if err != nil {
			return 0, err
		}
		return r.RowsAffected()
	}
	r, err := tx.Exec("update channel_messages set deleted = 1, pinned = 0 where channel_id = ? and id <= ? and deleted = 0", channelId, maxId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) SetParticipantAvailableMinIDTx(tx *sqlx.Tx, channelId, userId int64, minId int32) (int64, error) {
	r, err := tx.Exec(
		"update channel_participants set available_min_id = greatest(available_min_id, ?) where channel_id = ? and user_id = ?",
		minId, channelId, userId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) MaxMessageIDTx(tx *sqlx.Tx, channelId int64) (int32, error) {
	type row struct {
		MaxId int32 `db:"max_id"`
	}
	r := &row{}
	if err := tx.QueryRowPartial(r, "select ifnull(max(id), 0) as max_id from channel_messages where channel_id = ?", channelId); err != nil {
		return 0, err
	}
	return r.MaxId, nil
}

func (s *Store) SoftDeleteAll(ctx context.Context, channelId int64, maxId int32) (int64, error) {
	if maxId <= 0 {
		r, err := s.db.Exec(ctx, "update channel_messages set deleted = 1, pinned = 0 where channel_id = ? and deleted = 0", channelId)
		if err != nil {
			return 0, err
		}
		return r.RowsAffected()
	}
	r, err := s.db.Exec(ctx, "update channel_messages set deleted = 1, pinned = 0 where channel_id = ? and id <= ? and deleted = 0", channelId, maxId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) SetParticipantAvailableMinID(ctx context.Context, channelId, userId int64, minId int32) (int64, error) {
	r, err := s.db.Exec(ctx,
		"update channel_participants set available_min_id = greatest(available_min_id, ?) where channel_id = ? and user_id = ?",
		minId, channelId, userId)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s *Store) MaxMessageID(ctx context.Context, channelId int64) (int32, error) {
	type row struct {
		MaxId int32 `db:"max_id"`
	}
	r := &row{}
	if err := s.db.QueryRowPartial(ctx, r, "select ifnull(max(id), 0) as max_id from channel_messages where channel_id = ?", channelId); err != nil {
		return 0, err
	}
	return r.MaxId, nil
}

// MaxActiveMessageID 返回尚未软删除的最大消息 ID，用于删除消息后重算会话 top_message。
func (s *Store) MaxActiveMessageID(ctx context.Context, channelId int64) (int32, error) {
	type row struct {
		MaxId int32 `db:"max_id"`
	}
	r := &row{}
	if err := s.db.QueryRowPartial(ctx, r,
		"select ifnull(max(id), 0) as max_id from channel_messages where channel_id = ? and deleted = 0",
		channelId); err != nil {
		return 0, err
	}
	return r.MaxId, nil
}

// MarkContentsRead 记录某个用户在频道中已读某条消息的媒体/内容。
func (s *Store) MarkContentsRead(ctx context.Context, channelId, userId int64, ids []int32) error {
	return s.markReadIDs(ctx, "channel_read_contents", channelId, userId, ids)
}

// MarkMentionsRead 记录某个用户在频道中已读的提及消息。
func (s *Store) MarkMentionsRead(ctx context.Context, channelId, userId int64, ids []int32) error {
	return s.markReadIDs(ctx, "channel_read_mentions", channelId, userId, ids)
}

// MarkContentsAndMentionsRead 在同一事务中记录已读内容和已读提及，避免部分成功。
func (s *Store) MarkContentsAndMentionsRead(ctx context.Context, channelId, userId int64, contentIds, mentionIds []int32) error {
	contentIds, err := normalizeMessageIDs(contentIds)
	if err != nil {
		return err
	}
	mentionIds, err = normalizeMessageIDs(mentionIds)
	if err != nil {
		return err
	}
	if len(contentIds) == 0 && len(mentionIds) == 0 {
		return nil
	}
	tR := sqlx.TxWrapper(ctx, s.db, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		for _, item := range []struct {
			table string
			ids   []int32
		}{
			{"channel_read_contents", contentIds},
			{"channel_read_mentions", mentionIds},
		} {
			if err2 := insertReadIDsTx(tx, item.table, channelId, userId, item.ids); err2 != nil {
				result.Err = err2
				return
			}
		}
	})
	return tR.Err
}

func insertReadIDsTx(tx *sqlx.Tx, table string, channelId, userId int64, ids []int32) error {
	for start := 0; start < len(ids); start += readIDsInsertChunk {
		end := start + readIDsInsertChunk
		if end > len(ids) {
			end = len(ids)
		}
		chunk := ids[start:end]
		placeholders := strings.TrimSuffix(strings.Repeat("(?, ?, ?),", len(chunk)), ",")
		args := make([]interface{}, 0, len(chunk)*3)
		for _, id := range chunk {
			args = append(args, channelId, userId, id)
		}
		query := "insert ignore into " + table + "(channel_id, user_id, message_id) values " + placeholders
		if _, err := tx.Exec(query, args...); err != nil {
			return err
		}
	}
	return nil
}

const (
	maxReadIDsPerRequest = 1000
	readIDsInsertChunk   = 500
)

func normalizeMessageIDs(ids []int32) ([]int32, error) {
	seen := make(map[int32]struct{}, len(ids))
	res := make([]int32, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		res = append(res, id)
	}
	if len(res) > maxReadIDsPerRequest {
		return nil, fmt.Errorf("too many message ids: %d", len(res))
	}
	return res, nil
}

// SelectExistingIDs 过滤出当前频道中仍然存在的消息 ID，并跳过 available_min_id 之前的消息。
func (s *Store) SelectExistingIDs(ctx context.Context, channelId int64, minId int32, ids []int32) ([]int32, error) {
	ids, err := normalizeMessageIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []int32{}, nil
	}
	query := fmt.Sprintf("select id from channel_messages where channel_id = ? and deleted = 0 and id > ? and id in (%s) order by id asc", sqlx.InInt32List(ids))
	var rows []int32
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, minId); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []int32{}
	}
	return rows, nil
}

func (s *Store) markReadIDs(ctx context.Context, table string, channelId, userId int64, ids []int32) error {
	ids, err := normalizeMessageIDs(ids)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	tR := sqlx.TxWrapper(ctx, s.db, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		result.Err = insertReadIDsTx(tx, table, channelId, userId, ids)
	})
	return tR.Err
}

// MarkMentionsReadUpTo 把某个用户在指定消息 ID 范围内的提及标记为已读，
// 用于 readHistory 与 channel_read_mentions 状态保持一致。
func (s *Store) MarkMentionsReadUpTo(ctx context.Context, channelId, userId int64, minId, maxId int32) error {
	if maxId <= 0 {
		return nil
	}
	_, err := s.db.Exec(ctx,
		"insert ignore into channel_read_mentions(channel_id, user_id, message_id) select channel_id, ?, id from channel_messages where channel_id = ? and deleted = 0 and mentioned = 1 and id > ? and id <= ?",
		userId, channelId, minId, maxId)
	return err
}

// SelectReadContentIDs 查询某个用户在指定消息集合中已读的内容 ID。
func (s *Store) SelectReadContentIDs(ctx context.Context, channelId, userId int64, ids []int32) (map[int32]struct{}, error) {
	res := make(map[int32]struct{}, len(ids))
	if len(ids) == 0 {
		return res, nil
	}
	query := fmt.Sprintf("select message_id from channel_read_contents where channel_id = ? and user_id = ? and message_id in (%s)", sqlx.InInt32List(ids))
	var rows []int32
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, userId); err != nil {
		return nil, err
	}
	for _, id := range rows {
		res[id] = struct{}{}
	}
	return res, nil
}

func (s *Store) MentionedUnread(ctx context.Context, channelId, userId int64, minId, offsetId, maxId, limit int32, forward bool) ([]MessageDO, error) {
	if limit <= 0 {
		return []MessageDO{}, nil
	}
	order := "desc"
	op := "<"
	if forward {
		order = "asc"
		op = ">="
	}
	query := fmt.Sprintf("select %s from channel_messages m where m.channel_id = ? and m.deleted = 0 and m.mentioned = 1 and m.id %s ? and m.id > ? and (? = 0 or m.id <= ?) and not exists (select 1 from channel_read_mentions r where r.channel_id = m.channel_id and r.user_id = ? and r.message_id = m.id) order by m.id %s limit ?",
		messageFieldsM, op, order)
	var rows []MessageDO
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, offsetId, minId, maxId, maxId, userId, limit); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []MessageDO{}
	}
	return rows, nil
}

func escapeLike(s string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_")
	return replacer.Replace(s)
}

func (s *Store) SearchText(ctx context.Context, channelId int64, minId int32, offsetId int32, q string, limit int32) ([]MessageDO, error) {
	if limit <= 0 {
		return []MessageDO{}, nil
	}
	if offsetId <= 0 {
		offsetId = 1<<31 - 1
	}
	query := "select " + messageFields + ` from channel_messages where channel_id = ? and deleted = 0 and id < ? and id > ? and json_unquote(json_extract(message_data, '$.message')) like ? escape '\\' order by id desc limit ?`
	var rows []MessageDO
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, offsetId, minId, "%"+escapeLike(q)+"%", limit); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []MessageDO{}
	}
	return rows, nil
}

// IsSupportedMediaType 判断频道媒体筛选是否支持该 MEDIA_* 类型。
func IsSupportedMediaType(mediaType int32) bool {
	_, ok := mediaTypeCondition(mediaType)
	return ok
}

func mediaTypeCondition(mediaType int32) (string, bool) {
	media := "json_unquote(json_extract(message_data, '$.media.predicate_name'))"
	mime := "json_unquote(json_extract(message_data, '$.media.document.mime_type'))"
	attrs := "json_extract(message_data, '$.media.document.attributes')"
	attr := func(predicate string) string {
		return "ifnull(json_contains(" + attrs + ", json_object('predicate_name', '" + predicate + "')), 0) = 1"
	}
	attrWithBool := func(predicate, field string) string {
		return "ifnull(json_contains(" + attrs + ", json_object('predicate_name', '" + predicate + "', '" + field + "', true)), 0) = 1"
	}
	isDoc := media + " = 'messageMediaDocument'"
	isPhoto := media + " = 'messageMediaPhoto'"
	audioAny := attr("documentAttributeAudio")
	audioVoice := attrWithBool("documentAttributeAudio", "voice")
	musicAny := "(" + audioAny + " and not " + audioVoice + ")"
	videoAny := attr("documentAttributeVideo")
	videoRound := attrWithBool("documentAttributeVideo", "round_message")
	videoNormal := "(" + videoAny + " and not " + videoRound + ")"
	animated := attr("documentAttributeAnimated")
	sticker := attr("documentAttributeSticker")

	switch mediaType {
	case mtproto.MEDIA_PHOTOS_ONLY:
		return isPhoto, true
	case mtproto.MEDIA_VIDEOS_ONLY:
		return isDoc + " and " + videoNormal + " and not " + animated, true
	case mtproto.MEDIA_PHOTOVIDEO:
		return "(" + isPhoto + " or (" + isDoc + " and " + videoNormal + " and not " + animated + "))", true
	case mtproto.MEDIA_FILE:
		return isDoc + " and not (" + audioAny + " or " + videoAny + " or " + sticker + " or " + animated + ")", true
	case mtproto.MEDIA_AUDIO:
		return isDoc + " and (" + audioVoice + " or " + videoRound + ")", true
	case mtproto.MEDIA_VOICE_FILE:
		return isDoc + " and " + audioVoice, true
	case mtproto.MEDIA_ROUND_FILE:
		return isDoc + " and " + videoRound, true
	case mtproto.MEDIA_MUSIC:
		return isDoc + " and (" + musicAny + " or (" + mime + " like 'audio/%' and not " + audioVoice + "))", true
	case mtproto.MEDIA_GIF:
		return isDoc + " and (" + animated + " or " + mime + " = 'image/gif')", true
	case mtproto.MEDIA_STICKER:
		return isDoc + " and " + sticker, true
	case mtproto.MEDIA_URL:
		entities := "json_extract(message_data, '$.entities')"
		entity := func(predicate string) string {
			return "ifnull(json_contains(" + entities + ", json_object('predicate_name', '" + predicate + "')), 0) = 1"
		}
		return "(" + media + " = 'messageMediaWebPage' or " + entity("messageEntityUrl") + " or " + entity("messageEntityTextUrl") + " or " + entity("messageEntityEmail") + ")", true
	case mtproto.MEDIA_CHAT_PHOTO:
		return "json_unquote(json_extract(message_data, '$.action.predicate_name')) = 'messageActionChatEditPhoto'", true
	case mtproto.MEDIA_PHONE_CALL:
		return "json_unquote(json_extract(message_data, '$.action.predicate_name')) = 'messageActionPhoneCall'", true
	default:
		return "", false
	}
}

func (s *Store) SearchByMediaType(ctx context.Context, channelId int64, minId int32, offsetId int32, mediaType int32, limit int32) ([]MessageDO, error) {
	if limit <= 0 {
		return []MessageDO{}, nil
	}
	cond, ok := mediaTypeCondition(mediaType)
	if !ok {
		return []MessageDO{}, nil
	}
	if offsetId <= 0 {
		offsetId = 1<<31 - 1
	}
	query := "select " + messageFields + " from channel_messages where channel_id = ? and deleted = 0 and id < ? and id > ? and (" + cond + ") order by id desc limit ?"
	var rows []MessageDO
	if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, offsetId, minId, limit); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []MessageDO{}
	}
	return rows, nil
}

func (s *Store) SearchBySender(ctx context.Context, channelId int64, minId, offsetId int32, senderId int64, q string, minDate, maxDate int32, limit int32) ([]MessageDO, error) {
	if limit <= 0 {
		return []MessageDO{}, nil
	}
	if offsetId <= 0 {
		offsetId = 1<<31 - 1
	}
	query := "select " + messageFields + " from channel_messages where channel_id = ? and deleted = 0 and id < ? and id > ? and sender_user_id = ?"
	args := []interface{}{channelId, offsetId, minId, senderId}
	if q != "" {
		query += " and json_unquote(json_extract(message_data, '$.message')) like ? escape '\\'"
		args = append(args, "%"+escapeLike(q)+"%")
	}
	if minDate > 0 {
		query += " and date2 >= ?"
		args = append(args, int64(minDate))
	}
	if maxDate > 0 {
		query += " and date2 <= ?"
		args = append(args, int64(maxDate))
	}
	query += " order by id desc limit ?"
	args = append(args, limit)
	var rows []MessageDO
	if err := s.db.QueryRowsPartial(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []MessageDO{}
	}
	return rows, nil
}

func (s *Store) CountBySender(ctx context.Context, channelId int64, minId int32, senderId int64, q string, minDate, maxDate int32) (int32, error) {
	type row struct {
		Count int32 `db:"count"`
	}
	r := &row{}
	query := "select count(*) as count from channel_messages where channel_id = ? and deleted = 0 and id > ? and sender_user_id = ?"
	args := []interface{}{channelId, minId, senderId}
	if q != "" {
		query += " and json_unquote(json_extract(message_data, '$.message')) like ? escape '\\'"
		args = append(args, "%"+escapeLike(q)+"%")
	}
	if minDate > 0 {
		query += " and date2 >= ?"
		args = append(args, int64(minDate))
	}
	if maxDate > 0 {
		query += " and date2 <= ?"
		args = append(args, int64(maxDate))
	}
	if err := s.db.QueryRowPartial(ctx, r, query, args...); err != nil {
		return 0, err
	}
	return r.Count, nil
}

func (s *Store) CountMessages(ctx context.Context, channelId int64, minId int32) (int32, error) {
	type row struct {
		Count int32 `db:"count"`
	}
	r := &row{}
	query := "select count(*) as count from channel_messages where channel_id = ? and deleted = 0 and id > ?"
	if err := s.db.QueryRowPartial(ctx, r, query, channelId, minId); err != nil {
		return 0, err
	}
	return r.Count, nil
}

func (s *Store) CountMessagesByMediaType(ctx context.Context, channelId int64, minId int32, mediaType int32) (int32, error) {
	cond, ok := mediaTypeCondition(mediaType)
	if !ok {
		return 0, nil
	}
	type row struct {
		Count int32 `db:"count"`
	}
	r := &row{}
	query := "select count(*) as count from channel_messages where channel_id = ? and deleted = 0 and id > ? and (" + cond + ")"
	if err := s.db.QueryRowPartial(ctx, r, query, channelId, minId); err != nil {
		return 0, err
	}
	return r.Count, nil
}

type mentionCandidateDO struct {
	Id          int32  `db:"id"`
	MessageData string `db:"message_data"`
}

func (s *Store) countMentionsForUser(ctx context.Context, channelId, userId int64, minId, afterId int32) (int32, error) {
	floor := minId
	if afterId > floor {
		floor = afterId
	}
	const batchSize = 500
	var count int32
	query := "select m.id, ifnull(m.message_data, '') as message_data from channel_messages m where m.channel_id = ? and m.deleted = 0 and m.mentioned = 1 and m.id > ? and not exists (select 1 from channel_read_mentions r where r.channel_id = m.channel_id and r.user_id = ? and r.message_id = m.id) order by m.id asc limit ?"
	for {
		var rows []mentionCandidateDO
		if err := s.db.QueryRowsPartial(ctx, &rows, query, channelId, floor, userId, batchSize); err != nil {
			return 0, err
		}
		if len(rows) == 0 {
			return count, nil
		}
		for i := range rows {
			if MessageMentionsUser(UnmarshalMessage(rows[i].MessageData), userId) {
				count++
			}
			floor = rows[i].Id
		}
		if len(rows) < batchSize {
			return count, nil
		}
	}
}

func (s *Store) CountMentions(ctx context.Context, channelId, userId int64, minId int32) (int32, error) {
	return s.countMentionsForUser(ctx, channelId, userId, minId, 0)
}

func (s *Store) CountUnreadAfter(ctx context.Context, channelId, userId int64, minId, maxId int32) (int32, error) {
	type row struct {
		Count int32 `db:"count"`
	}
	r := &row{}
	if err := s.db.QueryRowPartial(ctx, r,
		"select count(*) as count from channel_messages where channel_id = ? and deleted = 0 and sender_user_id <> ? and id > ? and id > ?",
		channelId, userId, minId, maxId); err != nil {
		return 0, err
	}
	return r.Count, nil
}

func (s *Store) CountMentionsAfter(ctx context.Context, channelId, userId int64, minId, readMaxId int32) (int32, error) {
	return s.countMentionsForUser(ctx, channelId, userId, minId, readMaxId)
}

func (s *Store) SelectActiveIDsUpTo(ctx context.Context, channelId int64, maxId int32) ([]int32, error) {
	var ids []int32
	query := "select id from channel_messages where channel_id = ? and deleted = 0"
	args := []interface{}{channelId}
	if maxId > 0 {
		query += " and id <= ?"
		args = append(args, maxId)
	}
	query += " order by id asc"
	if err := s.db.QueryRowsPartial(ctx, &ids, query, args...); err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []int32{}
	}
	return ids, nil
}

var _ = sql.ErrNoRows
var _ = jsonx.MarshalToString

func MakeMessageBox(selfUserId int64, do *MessageDO) *mtproto.MessageBox {
	if do == nil {
		return nil
	}
	var msg *mtproto.Message
	if do.MessageData != "" {
		_ = jsonx.UnmarshalFromString(do.MessageData, &msg)
	}
	if msg == nil {
		msg = mtproto.MakeTLMessageEmpty(&mtproto.Message{
			Id: do.Id,
		}).To_Message()
	}
	msg = msg.FixData()
	msg.Id = do.Id
	msg.PeerId = mtproto.MakePeerChannel(do.ChannelId)
	if msg.FromId == nil && do.SenderUserId != 0 {
		msg.FromId = mtproto.MakePeerUser(do.SenderUserId)
	}
	did := mtproto.MakeDialogId(selfUserId, mtproto.PEER_CHANNEL, do.ChannelId)
	return mtproto.MakeTLMessageBox(&mtproto.MessageBox{
		UserId:            selfUserId,
		MessageId:         do.Id,
		SenderUserId:      do.SenderUserId,
		PeerType:          mtproto.PEER_CHANNEL,
		PeerId:            do.ChannelId,
		DialogId1:         did.A,
		DialogId2:         did.B,
		MessageFilterType: mtproto.GetMediaType(msg),
		Message:           msg,
		Mentioned:         do.Mentioned,
		MediaUnread:       msg.GetMediaUnread(),
		Pinned:            do.Pinned,
		Reaction:          do.Reactions,
		Pts:               do.Pts,
		PtsCount:          1,
	}).To_MessageBox()
}

// NormalizeMessage prepares a message to be stored in channel_messages.
func NormalizeMessage(msg *mtproto.Message, channelId int64, senderId int64) *mtproto.Message {
	if msg == nil {
		return nil
	}
	msg.PeerId = mtproto.MakePeerChannel(channelId)
	if msg.GetFromId() == nil {
		msg.FromId = mtproto.MakePeerUser(senderId)
	}
	if msg.GetDate() == 0 {
		msg.Date = 0
	}
	msg = msg.FixData()
	return msg
}

func MarshalMessage(msg *mtproto.Message) string {
	if msg == nil {
		return ""
	}
	data, err := jsonx.MarshalToString(msg)
	if err != nil {
		return ""
	}
	return data
}

func UnmarshalMessage(raw string) *mtproto.Message {
	if raw == "" {
		return nil
	}
	var msg *mtproto.Message
	if err := jsonx.UnmarshalFromString(raw, &msg); err != nil {
		return nil
	}
	return msg
}

func HasAnyMention(msg *mtproto.Message) bool {
	if msg == nil {
		return false
	}
	for _, entity := range msg.GetEntities() {
		switch entity.GetPredicateName() {
		case "messageEntityMention", "messageEntityMentionName":
			return true
		}
	}
	return false
}

// MessageMentionsUser 判断消息是否显式提及指定用户。
// 注意：messageEntityMention 的 TL 定义没有 user_id 字段，RemakeMessage 会把解析出的
// 用户 ID 写入 UserId_INT64（复用字段），因此这里同时兼容两种 mention 实体。
func MessageMentionsUser(msg *mtproto.Message, userId int64) bool {
	if msg == nil || userId <= 0 {
		return false
	}
	for _, entity := range msg.GetEntities() {
		if (entity.GetPredicateName() == "messageEntityMention" || entity.GetPredicateName() == "messageEntityMentionName") &&
			entity.UserId_INT64 == userId {
			return true
		}
	}
	return false
}
