package dataobject

type ChannelJoinRequestsDO struct {
	Id        int64 `db:"id" json:"id"`
	ChannelId int64 `db:"channel_id" json:"channel_id"`
	UserId    int64 `db:"user_id" json:"user_id"`
	InviteId  int64 `db:"invite_id" json:"invite_id"`
	State     int32 `db:"state" json:"state"`
	Date2     int64 `db:"date2" json:"date2"`
}
