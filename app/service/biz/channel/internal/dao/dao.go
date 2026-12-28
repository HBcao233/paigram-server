package dao

import (
	"github.com/teamgram/marmota/pkg/net/rpcx"
	"github.com/teamgram/marmota/pkg/stores/sqlc"
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/config"
	chat_client "github.com/teamgram/teamgram-server/app/service/biz/chat/client"
	media_client "github.com/teamgram/teamgram-server/app/service/media/client"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
)

type Dao struct {
	*Mysql
	sqlc.CachedConn
	media_client.MediaClient
	chat_client.ChatClient
	ChannelStore *channelmsg.Store
}

func New(c config.Config) *Dao {
	db := sqlx.NewMySQL(&c.Mysql)
	return &Dao{
		Mysql:        newMysqlDao(db, c.MessageSharding),
		CachedConn:   sqlc.NewConn(db, c.Cache),
		MediaClient:  media_client.NewMediaClient(rpcx.GetCachedRpcClient(c.MediaClient)),
		ChatClient:   chat_client.NewChatClient(rpcx.GetCachedRpcClient(c.ChatClient)),
		ChannelStore: channelmsg.NewStore(db),
	}
}
