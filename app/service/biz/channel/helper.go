package channel_helper

import (
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/config"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/server/grpc/service"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/svc"
)

type Config = config.Config

func New(c Config) *service.Service {
	return service.New(svc.NewServiceContext(c))
}
