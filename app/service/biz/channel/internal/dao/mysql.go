package dao

import (
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dao/mysql_dao"
)

type Mysql struct {
	*sqlx.DB
	*mysql_dao.ChannelAdminLogsDAO
	*mysql_dao.ChannelMigrationDAO
	*mysql_dao.ChannelInvitesDAO
	*mysql_dao.ChannelJoinRequestsDAO
	*mysql_dao.ChannelMessagesDAO
	*mysql_dao.ChannelParticipantsDAO
	*mysql_dao.ChannelPtsDAO
	*mysql_dao.ChannelsDAO
	*sqlx.CommonDAO
}

func newMysqlDao(db *sqlx.DB, messageSharding int) *Mysql {
	return &Mysql{
		DB:                     db,
		ChannelAdminLogsDAO:    mysql_dao.NewChannelAdminLogsDAO(db),
		ChannelMigrationDAO:    mysql_dao.NewChannelMigrationDAO(db, messageSharding),
		ChannelInvitesDAO:      mysql_dao.NewChannelInvitesDAO(db),
		ChannelJoinRequestsDAO: mysql_dao.NewChannelJoinRequestsDAO(db),
		ChannelMessagesDAO:     mysql_dao.NewChannelMessagesDAO(db),
		ChannelParticipantsDAO: mysql_dao.NewChannelParticipantsDAO(db),
		ChannelPtsDAO:          mysql_dao.NewChannelPtsDAO(db),
		ChannelsDAO:            mysql_dao.NewChannelsDAO(db),
		CommonDAO:              sqlx.NewCommonDAO(db),
	}
}
