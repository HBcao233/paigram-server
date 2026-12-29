package bff_proxy_client

import (
	"testing"

	"github.com/teamgram/proto/mtproto"
)

func TestMakeMessagesGetStickerSetResult(t *testing.T) {
	in := &mtproto.TLMessagesGetStickerSet{
		Constructor: mtproto.CRC32_messages_getStickerSet_c8a0ec74,
		Stickerset: mtproto.MakeTLInputStickerSetID(&mtproto.InputStickerSet{
			Id:         123456789,
			AccessHash: 987654321,
		}).To_InputStickerSet(),
	}

	r := makeMessagesGetStickerSetResult(in)
	if r == nil {
		t.Fatal("result is nil")
	}
	if r.GetPredicateName() != mtproto.Predicate_messages_stickerSet {
		t.Fatalf("predicate = %q, want %q", r.GetPredicateName(), mtproto.Predicate_messages_stickerSet)
	}
	if r.GetSet() == nil {
		t.Fatal("set is nil")
	}
	if r.GetSet().GetId() != 123456789 || r.GetSet().GetAccessHash() != 987654321 {
		t.Fatalf("set id/access_hash = %d/%d", r.GetSet().GetId(), r.GetSet().GetAccessHash())
	}
	if r.GetPacks() == nil || r.GetKeywords() == nil || r.GetDocuments() == nil {
		t.Fatal("packs/keywords/documents are nil")
	}
	if len(r.GetPacks()) != 0 || len(r.GetKeywords()) != 0 || len(r.GetDocuments()) != 0 {
		t.Fatal("expected empty lists")
	}
}

func TestMakeMessagesGetStickerSetResultShortName(t *testing.T) {
	in := &mtproto.TLMessagesGetStickerSet{
		Constructor: mtproto.CRC32_messages_getStickerSet_2619a90e,
		Stickerset: mtproto.MakeTLInputStickerSetShortName(&mtproto.InputStickerSet{
			ShortName: "empty",
		}).To_InputStickerSet(),
	}

	r := makeMessagesGetStickerSetResult(in)
	if r.GetSet() == nil || r.GetSet().GetShortName() != "empty" || r.GetSet().GetTitle() != "empty" {
		t.Fatalf("unexpected set: %v", r.GetSet())
	}
}
