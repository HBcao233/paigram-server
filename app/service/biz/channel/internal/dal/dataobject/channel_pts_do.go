package dataobject

type ChannelPtsDO struct {
	ChannelId int64 `db:"channel_id" json:"channel_id"`
	Pts       int32 `db:"pts" json:"pts"`
	Qts       int32 `db:"qts" json:"qts"`
	Seq       int32 `db:"seq" json:"seq"`
}
