package core

import (
	"testing"

	"github.com/teamgram/proto/mtproto"
)

func TestChannelMediaPredicates(t *testing.T) {
	cases := map[int32][]string{
		mtproto.MEDIA_PHOTOS_ONLY: {"messageMediaPhoto"},
		mtproto.MEDIA_PHOTOVIDEO:  {"messageMediaPhoto", "messageMediaDocument"},
		mtproto.MEDIA_FILE:        {"messageMediaDocument"},
	}
	for mediaType, expected := range cases {
		got := channelMediaPredicates(mediaType)
		if len(got) != len(expected) {
			t.Fatalf("media type %d: expected %v, got %v", mediaType, expected, got)
		}
		for i := range expected {
			if got[i] != expected[i] {
				t.Fatalf("media type %d: expected %v, got %v", mediaType, expected, got)
			}
		}
	}
}
