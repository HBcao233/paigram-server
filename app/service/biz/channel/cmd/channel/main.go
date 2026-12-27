package main

import (
	"github.com/teamgram/marmota/pkg/commands"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/server"
)

func main() {
	commands.Run(server.New())
}
