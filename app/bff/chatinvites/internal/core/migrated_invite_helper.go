package core

import (
	"errors"
	"strings"

	"github.com/teamgram/proto/mtproto"
	"google.golang.org/grpc/status"
)

func isMigratedToChannelError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, mtproto.ErrMigratedToChannel) {
		return true
	}
	s := status.Convert(err)
	if s.Code() == mtproto.ErrNotReturnClient && strings.Contains(s.Message(), "MIGRATED_TO_CHANNEL") {
		return true
	}
	return strings.Contains(err.Error(), "MIGRATED_TO_CHANNEL")
}
