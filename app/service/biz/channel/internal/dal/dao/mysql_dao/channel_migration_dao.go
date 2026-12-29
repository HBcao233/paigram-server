package mysql_dao

import (
	"context"
	"errors"
	"strconv"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
)

type ChannelMigrationDAO struct {
	db           *sqlx.DB
	shardingSize int
}

func NewChannelMigrationDAO(db *sqlx.DB, shardingSize int) *ChannelMigrationDAO {
	if shardingSize <= 1 {
		shardingSize = 0
	}
	return &ChannelMigrationDAO{
		db:           db,
		shardingSize: shardingSize,
	}
}

func (dao *ChannelMigrationDAO) CalcMessagesTableName(userId int64) string {
	if dao.shardingSize == 0 {
		return "messages"
	}
	return "messages_" + strconv.FormatInt(userId%int64(dao.shardingSize), 10)
}

func (dao *ChannelMigrationDAO) SelectChatMessages(ctx context.Context, userId, chatId int64) (rList []dataobject.ChatMigrationMessageDO, err error) {
	query := "select user_id, user_message_box_id, dialog_message_id, sender_user_id, ifnull(message_data, '') as message_data, mentioned, pinned, ifnull(reaction, '') as reaction, date2, ttl_period from " + dao.CalcMessagesTableName(userId) + " where user_id = ? and peer_type = ? and peer_id = ? and deleted = 0 order by user_message_box_id asc"
	if err = dao.db.QueryRowsPartial(ctx, &rList, query, userId, mtproto.PEER_CHAT, chatId); err != nil {
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelMigrationDAO) SelectChatDialogs(ctx context.Context, chatId int64) (rList []dataobject.ChatMigrationDialogDO, err error) {
	query := "select user_id, pinned, top_message, pinned_msg_id, read_inbox_max_id, read_outbox_max_id, unread_count, unread_mentions_count, unread_reactions_count, unread_mark, draft_type, draft_message_data, folder_id, folder_pinned, has_scheduled, ttl_period, theme_emoticon, wallpaper_id, wallpaper_overridden, date2 from dialogs where peer_type = ? and peer_id = ?"
	if err = dao.db.QueryRowsPartial(ctx, &rList, query, mtproto.PEER_CHAT, chatId); err != nil {
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelMigrationDAO) SelectChatInvites(ctx context.Context, chatId int64) (rList []dataobject.ChannelInvitesDO, err error) {
	query := "select id, chat_id as channel_id, admin_id, migrated_to_id, link, permanent, revoked, request_needed, start_date, expire_date, usage_limit, usage2, requested, title, date2, state from chat_invites where chat_id = ?"
	if err = dao.db.QueryRowsPartial(ctx, &rList, query, chatId); err != nil {
		return nil, err
	}
	return rList, nil
}

func (dao *ChannelMigrationDAO) SelectChatInviteChannelByLink(ctx context.Context, link string) (chatId, channelId int64, err error) {
	type row struct {
		ChatId    int64 `db:"chat_id"`
		ChannelId int64 `db:"channel_id"`
	}
	r := &row{}
	query := "select ci.chat_id, coalesce(nullif(ci.migrated_to_id, 0), c.id, 0) as channel_id from chat_invites ci left join channels c on c.migrated_from_chat_id = ci.chat_id where ci.link = ? limit 1"
	if err = dao.db.QueryRowPartial(ctx, r, query, link); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	return r.ChatId, r.ChannelId, nil
}

func (dao *ChannelMigrationDAO) InsertChannelInviteIgnoreTx(tx *sqlx.Tx, do *dataobject.ChannelInvitesDO) error {
	query := "insert ignore into channel_invites(channel_id, admin_id, migrated_to_id, link, permanent, revoked, request_needed, start_date, expire_date, usage_limit, usage2, requested, title, date2, state) values (:channel_id, :admin_id, :migrated_to_id, :link, :permanent, :revoked, :request_needed, :start_date, :expire_date, :usage_limit, :usage2, :requested, :title, :date2, :state)"
	_, err := tx.NamedExec(query, do)
	return err
}

func (dao *ChannelMigrationDAO) HasPermanentInviteTx(tx *sqlx.Tx, channelId int64) (bool, error) {
	type countResult struct {
		Count int32 `db:"count"`
	}
	row := &countResult{}
	err := tx.QueryRowPartial(row, "select count(*) as count from channel_invites where channel_id = ? and permanent = 1 and revoked = 0", channelId)
	if err != nil {
		return false, err
	}
	return row.Count > 0, nil
}

func (dao *ChannelMigrationDAO) UpdateChatInvitesMigratedToTx(tx *sqlx.Tx, chatId, channelId int64) error {
	_, err := tx.Exec("update chat_invites set migrated_to_id = ? where chat_id = ?", channelId, chatId)
	return err
}

func (dao *ChannelMigrationDAO) DeleteChatDialogTx(tx *sqlx.Tx, userId, chatId int64) error {
	_, err := tx.Exec("delete from dialogs where user_id = ? and peer_type = ? and peer_id = ?", userId, mtproto.PEER_CHAT, chatId)
	return err
}

func (dao *ChannelMigrationDAO) UpsertChannelDialogTx(tx *sqlx.Tx, userId, channelId int64, do *dataobject.ChatMigrationDialogDO) error {
	query := "insert into dialogs(user_id, peer_type, peer_id, peer_dialog_id, pinned, top_message, pinned_msg_id, read_inbox_max_id, read_outbox_max_id, unread_count, unread_mentions_count, unread_reactions_count, unread_mark, draft_type, draft_message_data, folder_id, folder_pinned, has_scheduled, ttl_period, theme_emoticon, wallpaper_id, wallpaper_overridden, date2, deleted) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0) on duplicate key update peer_type = values(peer_type), peer_id = values(peer_id), peer_dialog_id = values(peer_dialog_id), pinned = values(pinned), top_message = values(top_message), pinned_msg_id = values(pinned_msg_id), read_inbox_max_id = values(read_inbox_max_id), read_outbox_max_id = values(read_outbox_max_id), unread_count = values(unread_count), unread_mentions_count = values(unread_mentions_count), unread_reactions_count = values(unread_reactions_count), unread_mark = values(unread_mark), draft_type = values(draft_type), draft_message_data = values(draft_message_data), folder_id = values(folder_id), folder_pinned = values(folder_pinned), has_scheduled = values(has_scheduled), ttl_period = values(ttl_period), theme_emoticon = values(theme_emoticon), wallpaper_id = values(wallpaper_id), wallpaper_overridden = values(wallpaper_overridden), date2 = values(date2), deleted = 0"
	_, err := tx.Exec(query,
		userId,
		mtproto.PEER_CHANNEL,
		channelId,
		-channelId,
		do.Pinned,
		do.TopMessage,
		do.PinnedMsgId,
		do.ReadInboxMaxId,
		do.ReadOutboxMaxId,
		do.UnreadCount,
		do.UnreadMentionsCount,
		do.UnreadReactionsCount,
		do.UnreadMark,
		do.DraftType,
		do.DraftMessageData,
		do.FolderId,
		do.FolderPinned,
		do.HasScheduled,
		do.TtlPeriod,
		do.ThemeEmoticon,
		do.WallpaperId,
		do.WallpaperOverridden,
		do.Date2,
	)
	return err
}
