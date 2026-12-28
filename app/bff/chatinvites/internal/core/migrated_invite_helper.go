package core

import (
	"github.com/teamgram/proto/mtproto"
	"google.golang.org/grpc/status"
)

func isMigratedToChannelError(err error) bool {
	if err == nil {
		return false
	}
	s, ok := status.FromError(err)
	if !ok {
		return false
	}
	return s.Code() == mtproto.ErrNotReturnClient && s.Message() == "MIGRATED_TO_CHANNEL"
}
