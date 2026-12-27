package dataobject

type ChannelsDO struct {
	Id                  int64  `db:"id" json:"id"`
	CreatorUserId       int64  `db:"creator_user_id" json:"creator_user_id"`
	AccessHash          int64  `db:"access_hash" json:"access_hash"`
	Title               string `db:"title" json:"title"`
	About               string `db:"about" json:"about"`
	PhotoId             int64  `db:"photo_id" json:"photo_id"`
	Megagroup           bool   `db:"megagroup" json:"megagroup"`
	Broadcast           bool   `db:"broadcast" json:"broadcast"`
	Username            string `db:"username" json:"username"`
	Usernames           string `db:"usernames" json:"usernames"`
	HiddenPrehistory    bool   `db:"hidden_prehistory" json:"hidden_prehistory"`
	DefaultBannedRights int64  `db:"default_banned_rights" json:"default_banned_rights"`
	SlowmodeSeconds     int32  `db:"slowmode_seconds" json:"slowmode_seconds"`
	JoinRequest         bool   `db:"join_request" json:"join_request"`
	JoinToSend          bool   `db:"join_to_send" json:"join_to_send"`
	Signatures          bool   `db:"signatures" json:"signatures"`
	ParticipantsHidden  bool   `db:"participants_hidden" json:"participants_hidden"`
	MigratedFromChatId  int64  `db:"migrated_from_chat_id" json:"migrated_from_chat_id"`
	MigratedFromMaxId   int32  `db:"migrated_from_max_id" json:"migrated_from_max_id"`
	AvailableMinId      int32  `db:"available_min_id" json:"available_min_id"`
	TtlPeriod           int32  `db:"ttl_period" json:"ttl_period"`
	Noforwards          bool   `db:"noforwards" json:"noforwards"`
	Deactivated         bool   `db:"deactivated" json:"deactivated"`
	ParticipantCount    int32  `db:"participant_count" json:"participant_count"`
	Version             int32  `db:"version" json:"version"`
	Date                int64  `db:"date" json:"date"`
}
