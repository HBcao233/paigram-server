package dataobject

type ChannelMessagesDO struct {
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
