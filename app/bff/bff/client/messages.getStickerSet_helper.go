package bff_proxy_client

import (
	"github.com/teamgram/proto/mtproto"
)

// makeMessagesGetStickerSetResult builds a complete messages.stickerSet result.
//
// This deployment does not have a sticker storage backend, so every requested
// sticker set is represented as an empty but structurally valid set. Returning
// messages.stickerSetNotModified here is not safe: Android clients expect a
// non-nil set when they do not have the set cached and may crash otherwise.
func makeMessagesGetStickerSetResult(in *mtproto.TLMessagesGetStickerSet) *mtproto.Messages_StickerSet {
	var (
		id         int64
		accessHash int64
		shortName  string
	)

	if input := in.GetStickerset(); input != nil {
		id = input.GetId()
		accessHash = input.GetAccessHash()
		shortName = input.GetShortName()
	}

	title := shortName
	if title == "" {
		title = "Stickers"
	}

	set := mtproto.MakeTLStickerSet(&mtproto.StickerSet{
		Id:         id,
		AccessHash: accessHash,
		Title:      title,
		ShortName:  shortName,
		Count:      0,
		Hash:       0,
	}).To_StickerSet()

	return mtproto.MakeTLMessagesStickerSet(&mtproto.Messages_StickerSet{
		Set:       set,
		Packs:     []*mtproto.StickerPack{},
		Keywords:  []*mtproto.StickerKeyword{},
		Documents: []*mtproto.Document{},
	}).To_Messages_StickerSet()
}
