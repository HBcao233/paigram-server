package dataobject

type ChannelAdminLogsDO struct {
	Id         int64  `db:"id" json:"id"`
	ChannelId  int64  `db:"channel_id" json:"channel_id"`
	UserId     int64  `db:"user_id" json:"user_id"`
	ActionType int32  `db:"action_type" json:"action_type"`
	ActionData string `db:"action_data" json:"action_data"`
	MessageId  int32  `db:"message_id" json:"message_id"`
	Date2      int64  `db:"date2" json:"date2"`
}
