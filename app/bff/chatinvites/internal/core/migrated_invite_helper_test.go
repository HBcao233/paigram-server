package core

import (
	"errors"
	"fmt"
	"testing"

	"github.com/teamgram/proto/mtproto"
)

func TestIsMigratedToChannelError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "direct", err: mtproto.ErrMigratedToChannel, want: true},
		{name: "wrapped", err: fmt.Errorf("chat invite: %w", mtproto.ErrMigratedToChannel), want: true},
		{name: "plain-string", err: errors.New("rpc error: code = Code(700) desc = MIGRATED_TO_CHANNEL"), want: true},
		{name: "other", err: errors.New("other error"), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isMigratedToChannelError(tc.err); got != tc.want {
				t.Fatalf("isMigratedToChannelError() = %v, want %v", got, tc.want)
			}
		})
	}
}
