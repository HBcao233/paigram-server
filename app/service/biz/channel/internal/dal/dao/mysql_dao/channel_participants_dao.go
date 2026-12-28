package mysql_dao

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/zeromicro/go-zero/core/logx"
)

type ChannelParticipantsDAO struct {
	db *sqlx.DB
}

func NewChannelParticipantsDAO(db *sqlx.DB) *ChannelParticipantsDAO {
	return &ChannelParticipantsDAO{db: db}
}

const channelParticipantFields = "id, channel_id, user_id, participant_type, admin_rights, banned_rights, joined_at, available_min_id, left_at, kicked_at, inviter_user_id, is_bot, `rank`, state, date2"

func (dao *ChannelParticipantsDAO) Insert(ctx context.Context, do *dataobject.ChannelParticipantsDO) (lastInsertId, rowsAffected int64, err error) {
	query := "insert into channel_participants(channel_id, user_id, participant_type, admin_rights, banned_rights, joined_at, available_min_id, left_at, kicked_at, inviter_user_id, is_bot, `rank`, state, date2) values (:channel_id, :user_id, :participant_type, :admin_rights, :banned_rights, :joined_at, :available_min_id, :left_at, :kicked_at, :inviter_user_id, :is_bot, :rank, :state, :date2)"
	r, err := dao.db.NamedExec(ctx, query, do)
	if err != nil {
		logx.WithContext(ctx).Errorf("namedExec in ChannelParticipantsDAO.Insert(%v), error: %v", do, err)
		return
	}
	lastInsertId, _ = r.LastInsertId()
	rowsAffected, _ = r.RowsAffected()
	return
}

func (dao *ChannelParticipantsDAO) InsertTx(tx *sqlx.Tx, do *dataobject.ChannelParticipantsDO) (lastInsertId, rowsAffected int64, err error) {
	query := "insert into channel_participants(channel_id, user_id, participant_type, admin_rights, banned_rights, joined_at, available_min_id, left_at, kicked_at, inviter_user_id, is_bot, `rank`, state, date2) values (:channel_id, :user_id, :participant_type, :admin_rights, :banned_rights, :joined_at, :available_min_id, :left_at, :kicked_at, :inviter_user_id, :is_bot, :rank, :state, :date2)"
	r, err := tx.NamedExec(query, do)
	if err != nil {
		logx.WithContext(tx.Context()).Errorf("namedExec in ChannelParticipantsDAO.InsertTx(%v), error: %v", do, err)
		return
	}
	lastInsertId, _ = r.LastInsertId()
	rowsAffected, _ = r.RowsAffected()
	return
}

func (dao *ChannelParticipantsDAO) InsertOrUpdateTx(tx *sqlx.Tx, do *dataobject.ChannelParticipantsDO) (rowsAffected int64, err error) {
	query := "insert into channel_participants(channel_id, user_id, participant_type, admin_rights, banned_rights, joined_at, available_min_id, left_at, kicked_at, inviter_user_id, is_bot, `rank`, state, date2) values (:channel_id, :user_id, :participant_type, :admin_rights, :banned_rights, :joined_at, :available_min_id, :left_at, :kicked_at, :inviter_user_id, :is_bot, :rank, :state, :date2) on duplicate key update participant_type = values(participant_type), admin_rights = values(admin_rights), banned_rights = values(banned_rights), joined_at = values(joined_at), available_min_id = values(available_min_id), left_at = values(left_at), kicked_at = values(kicked_at), inviter_user_id = values(inviter_user_id), is_bot = values(is_bot), `rank` = values(`rank`), state = values(state), date2 = values(date2)"
	r, err := tx.NamedExec(query, do)
	if err != nil {
		logx.WithContext(tx.Context()).Errorf("namedExec in ChannelParticipantsDAO.InsertOrUpdateTx(%v), error: %v", do, err)
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelParticipantsDAO) SelectByChannelAndUser(ctx context.Context, channelId, userId int64) (rValue *dataobject.ChannelParticipantsDO, err error) {
	do := &dataobject.ChannelParticipantsDO{}
	query := "select " + channelParticipantFields + " from channel_participants where channel_id = ? and user_id = ?"
	err = dao.db.QueryRowPartial(ctx, do, query, channelId, userId)
	if err != nil {
		if !errors.Is(err, sqlx.ErrNotFound) {
			logx.WithContext(ctx).Errorf("queryx in ChannelParticipantsDAO.SelectByChannelAndUser(_), error: %v", err)
			return
		}
		return nil, nil
	}
	return do, nil
}

func (dao *ChannelParticipantsDAO) SelectByChannelAndUserForUpdateTx(tx *sqlx.Tx, channelId, userId int64) (rValue *dataobject.ChannelParticipantsDO, err error) {
	do := &dataobject.ChannelParticipantsDO{}
	query := "select " + channelParticipantFields + " from channel_participants where channel_id = ? and user_id = ? for update"
	err = tx.QueryRowPartial(do, query, channelId, userId)
	if err != nil {
		if !errors.Is(err, sqlx.ErrNotFound) {
			logx.WithContext(tx.Context()).Errorf("queryx in ChannelParticipantsDAO.SelectByChannelAndUserForUpdateTx(_), error: %v", err)
			return nil, err
		}
		return nil, nil
	}
	return do, nil
}

func (dao *ChannelParticipantsDAO) SelectListByChannel(ctx context.Context, channelId int64) (rList []dataobject.ChannelParticipantsDO, err error) {
	query := "select " + channelParticipantFields + " from channel_participants where channel_id = ?"
	if err := dao.db.QueryRowsPartial(ctx, &rList, query, channelId); err != nil {
		logx.WithContext(ctx).Errorf("queryx in ChannelParticipantsDAO.SelectListByChannel(_), error: %v", err)
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelParticipantsDAO) SelectListByUserId(ctx context.Context, userId int64) (rList []dataobject.ChannelParticipantsDO, err error) {
	query := "select " + channelParticipantFields + " from channel_participants where user_id = ? and state = 0"
	if err := dao.db.QueryRowsPartial(ctx, &rList, query, userId); err != nil {
		logx.WithContext(ctx).Errorf("queryx in ChannelParticipantsDAO.SelectListByUserId(_), error: %v", err)
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelParticipantsDAO) UpdateParticipantTx(tx *sqlx.Tx, participantType int32, adminRights, bannedRights int64, state int32, leftAt, kickedAt int64, rank string, channelId, userId int64) (rowsAffected int64, err error) {
	query := "update channel_participants set participant_type = ?, admin_rights = ?, banned_rights = ?, state = ?, left_at = ?, kicked_at = ?, `rank` = ? where channel_id = ? and user_id = ?"
	r, err := tx.Exec(query, participantType, adminRights, bannedRights, state, leftAt, kickedAt, rank, channelId, userId)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelParticipantsDAO) UpdateStateByChannelTx(tx *sqlx.Tx, state int32, leftAt, kickedAt int64, channelId int64) (rowsAffected int64, err error) {
	query := "update channel_participants set state = ?, left_at = ?, kicked_at = ? where channel_id = ?"
	r, err := tx.Exec(query, state, leftAt, kickedAt, channelId)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

func (dao *ChannelParticipantsDAO) SelectPageByChannel(ctx context.Context, channelId int64, participantType int32, q string, offset, limit int) (rList []dataobject.ChannelParticipantsDO, total int32, err error) {
	where := []string{"channel_id = ?"}
	args := []interface{}{channelId}

	switch participantType {
	case 0:
		where = append(where, "participant_type <> ?", "state = ?")
		args = append(args, mtproto.ChatMemberBanned, mtproto.ChatMemberStateNormal)
	case mtproto.ChatMemberCreator:
		where = append(where, "participant_type = ?", "state = ?")
		args = append(args, mtproto.ChatMemberCreator, mtproto.ChatMemberStateNormal)
	case mtproto.ChatMemberAdmin:
		where = append(where, "participant_type = ?", "state = ?")
		args = append(args, mtproto.ChatMemberAdmin, mtproto.ChatMemberStateNormal)
	case mtproto.ChatMemberBanned:
		where = append(where, "participant_type = ?")
		args = append(args, mtproto.ChatMemberBanned)
	case channelpb.ChannelParticipantFilterLeft:
		where = append(where, "participant_type <> ?", "state in (?, ?)")
		args = append(args, mtproto.ChatMemberBanned, mtproto.ChatMemberStateLeft, mtproto.ChatMemberStateKicked)
	case channelpb.ChannelParticipantFilterAdmins:
		where = append(where, "participant_type in (?, ?)", "state = ?")
		args = append(args, mtproto.ChatMemberCreator, mtproto.ChatMemberAdmin, mtproto.ChatMemberStateNormal)
	case channelpb.ChannelParticipantFilterBots:
		where = append(where, "is_bot = ?", "state = ?")
		args = append(args, true, mtproto.ChatMemberStateNormal)
	default:
		return nil, 0, mtproto.ErrInputRequestInvalid
	}
	if q != "" {
		where = append(where, "cast(user_id as char) like ?")
		args = append(args, "%"+q+"%")
	}
	whereSQL := strings.Join(where, " and ")

	type countResult struct {
		Count int32 `db:"count"`
	}
	count := &countResult{}
	countQuery := "select count(*) as count from channel_participants where " + whereSQL
	if err = dao.db.QueryRowPartial(ctx, count, countQuery, args...); err != nil {
		logx.WithContext(ctx).Errorf("queryx in ChannelParticipantsDAO.SelectPageByChannel(_), error: %v", err)
		return nil, 0, err
	}
	total = count.Count
	if total == 0 || limit <= 0 {
		return []dataobject.ChannelParticipantsDO{}, total, nil
	}

	query := "select " + channelParticipantFields + " from channel_participants where " + whereSQL + " order by user_id asc limit ? offset ?"
	listArgs := append(append([]interface{}{}, args...), limit, offset)
	if err = dao.db.QueryRowsPartial(ctx, &rList, query, listArgs...); err != nil {
		logx.WithContext(ctx).Errorf("queryx in ChannelParticipantsDAO.SelectPageByChannel(_), error: %v", err)
		return nil, 0, err
	}
	return rList, total, nil
}

func (dao *ChannelParticipantsDAO) UpdateAvailableMinIdByChannelTx(tx *sqlx.Tx, availableMinId int32, channelId int64) (rowsAffected int64, err error) {
	query := "update channel_participants set available_min_id = ? where channel_id = ? and available_min_id = 0"
	r, err := tx.Exec(query, availableMinId, channelId)
	if err != nil {
		return
	}
	return r.RowsAffected()
}

var _ = sql.ErrNoRows
