package grpc

import (
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/server/grpc/service"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

func New(ctx *svc.ServiceContext, c zrpc.RpcServerConf) *zrpc.RpcServer {
	s, err := zrpc.NewServer(c, func(grpcServer *grpc.Server) {
		channelpb.RegisterRPCChannelServer(grpcServer, service.New(ctx))
	})
	logx.Must(err)
	return s
}
