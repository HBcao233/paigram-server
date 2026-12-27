package dataobject

type ChatMigrationMessageDO struct {
	UserId           int64  `db:"user_id" json:"user_id"`
	UserMessageBoxId int32  `db:"user_message_box_id" json:"user_message_box_id"`
	DialogMessageId  int64  `db:"dialog_message_id" json:"dialog_message_id"`
	SenderUserId     int64  `db:"sender_user_id" json:"sender_user_id"`
	MessageData      string `db:"message_data" json:"message_data"`
	Mentioned        bool   `db:"mentioned" json:"mentioned"`
	Pinned           bool   `db:"pinned" json:"pinned"`
	Reaction         string `db:"reaction" json:"reaction"`
	Date2            int64  `db:"date2" json:"date2"`
	TtlPeriod        int32  `db:"ttl_period" json:"ttl_period"`
}

type ChatMigrationDialogDO struct {
	UserId               int64  `db:"user_id" json:"user_id"`
	Pinned               int64  `db:"pinned" json:"pinned"`
	TopMessage           int32  `db:"top_message" json:"top_message"`
	PinnedMsgId          int32  `db:"pinned_msg_id" json:"pinned_msg_id"`
	ReadInboxMaxId       int32  `db:"read_inbox_max_id" json:"read_inbox_max_id"`
	ReadOutboxMaxId      int32  `db:"read_outbox_max_id" json:"read_outbox_max_id"`
	UnreadCount          int32  `db:"unread_count" json:"unread_count"`
	UnreadMentionsCount  int32  `db:"unread_mentions_count" json:"unread_mentions_count"`
	UnreadReactionsCount int32  `db:"unread_reactions_count" json:"unread_reactions_count"`
	UnreadMark           bool   `db:"unread_mark" json:"unread_mark"`
	DraftType            int32  `db:"draft_type" json:"draft_type"`
	DraftMessageData     string `db:"draft_message_data" json:"draft_message_data"`
	FolderId             int32  `db:"folder_id" json:"folder_id"`
	FolderPinned         int64  `db:"folder_pinned" json:"folder_pinned"`
	HasScheduled         bool   `db:"has_scheduled" json:"has_scheduled"`
	TtlPeriod            int32  `db:"ttl_period" json:"ttl_period"`
	ThemeEmoticon        string `db:"theme_emoticon" json:"theme_emoticon"`
	WallpaperId          int64  `db:"wallpaper_id" json:"wallpaper_id"`
	WallpaperOverridden  bool   `db:"wallpaper_overridden" json:"wallpaper_overridden"`
	Date2                int64  `db:"date2" json:"date2"`
}
