package dataobject

type ChannelParticipantsDO struct {
	Id              int64  `db:"id" json:"id"`
	ChannelId       int64  `db:"channel_id" json:"channel_id"`
	UserId          int64  `db:"user_id" json:"user_id"`
	ParticipantType int32  `db:"participant_type" json:"participant_type"`
	AdminRights     int64  `db:"admin_rights" json:"admin_rights"`
	BannedRights    int64  `db:"banned_rights" json:"banned_rights"`
	JoinedAt        int64  `db:"joined_at" json:"joined_at"`
	AvailableMinId  int32  `db:"available_min_id" json:"available_min_id"`
	LeftAt          int64  `db:"left_at" json:"left_at"`
	KickedAt        int64  `db:"kicked_at" json:"kicked_at"`
	InviterUserId   int64  `db:"inviter_user_id" json:"inviter_user_id"`
	IsBot           bool   `db:"is_bot" json:"is_bot"`
	Rank            string `db:"rank" json:"rank"`
	State           int32  `db:"state" json:"state"`
	Date2           int64  `db:"date2" json:"date2"`
}
