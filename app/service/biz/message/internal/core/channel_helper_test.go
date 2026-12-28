package core

import (
	"testing"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
)

func TestChannelMediaPredicates(t *testing.T) {
	supported := []int32{
		mtproto.MEDIA_PHOTOS_ONLY,
		mtproto.MEDIA_PHOTOVIDEO,
		mtproto.MEDIA_FILE,
		mtproto.MEDIA_VIDEOS_ONLY,
		mtproto.MEDIA_AUDIO,
		mtproto.MEDIA_MUSIC,
		mtproto.MEDIA_GIF,
		mtproto.MEDIA_STICKER,
		mtproto.MEDIA_URL,
	}
	for _, mediaType := range supported {
		if !channelmsg.IsSupportedMediaType(mediaType) {
			t.Fatalf("media type %d should be supported", mediaType)
		}
	}
	if channelmsg.IsSupportedMediaType(mtproto.MEDIA_EMPTY) {
		t.Fatal("MEDIA_EMPTY should not be supported")
	}
}
