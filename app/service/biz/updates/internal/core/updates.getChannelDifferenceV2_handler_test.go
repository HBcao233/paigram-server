package core

import (
	"context"
	"testing"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/updates/updates"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
	"github.com/zeromicro/go-zero/core/jsonx"
)

func TestBuildPtsUpdatePageKeepsSamePtsGroupTogether(t *testing.T) {
	rows := []channelmsg.PtsUpdateDO{
		{Id: 1, Pts: 5},
		{Id: 2, Pts: 5},
		{Id: 3, Pts: 6},
		{Id: 4, Pts: 7},
		{Id: 5, Pts: 7},
		{Id: 6, Pts: 8},
	}

	page := buildPtsUpdatePage(rows, 1)
	if len(page) != 2 || page[0].Pts != 5 || page[1].Pts != 5 {
		t.Fatalf("expected full pts=5 group, got %+v", page)
	}
	page = buildPtsUpdatePage(rows, 2)
	if len(page) != 2 || page[len(page)-1].Pts != 5 {
		t.Fatalf("expected pts=5 group, got %+v", page)
	}
	page = buildPtsUpdatePage(rows, 3)
	if len(page) != 3 || page[len(page)-1].Pts != 6 {
		t.Fatalf("expected page ending at pts=6, got %+v", page)
	}

	remaining := rows
	cursor := int32(0)
	var got []int64
	for len(remaining) > 0 {
		var filtered []channelmsg.PtsUpdateDO
		for _, row := range remaining {
			if row.Pts > cursor {
				filtered = append(filtered, row)
			}
		}
		if len(filtered) == 0 {
			break
		}
		page = buildPtsUpdatePage(filtered, 2)
		for _, row := range page {
			got = append(got, row.Id)
		}
		cursor = page[len(page)-1].Pts
		remaining = filtered
		if len(got) > len(rows) {
			t.Fatalf("pagination looped: %v", got)
		}
	}
	if len(got) != len(rows) {
		t.Fatalf("expected all rows once, got %v", got)
	}
	for i := range rows {
		if got[i] != rows[i].Id {
			t.Fatalf("unexpected page order: %v", got)
		}
	}
}

func TestChannelDifferenceFirstPtsTooOld(t *testing.T) {
	first := &channelmsg.PtsUpdateDO{Pts: 10, PtsCount: 2}
	if channelDifferenceFirstPtsTooOld(first, 8) {
		t.Fatal("pts=8 should be able to apply update starting at 8")
	}
	if !channelDifferenceFirstPtsTooOld(first, 7) {
		t.Fatal("pts=7 is older than the retained update log")
	}
	if channelDifferenceFirstPtsTooOld(nil, 0) {
		t.Fatal("nil first row should not be classified as too old")
	}
}

func TestFindChannelPtsUpdateGap(t *testing.T) {
	if idx := findChannelPtsUpdateGap([]channelmsg.PtsUpdateDO{
		{Pts: 11, PtsCount: 1},
		{Pts: 12, PtsCount: 1},
	}, 10); idx != -1 {
		t.Fatalf("contiguous updates should not have gap, got %d", idx)
	}

	if idx := findChannelPtsUpdateGap([]channelmsg.PtsUpdateDO{
		{Pts: 12, PtsCount: 2},
		{Pts: 13, PtsCount: 1},
	}, 10); idx != -1 {
		t.Fatalf("multi-pts update should not have gap, got %d", idx)
	}

	if idx := findChannelPtsUpdateGap([]channelmsg.PtsUpdateDO{
		{Pts: 11, PtsCount: 1},
		{Pts: 11, PtsCount: 0},
		{Pts: 12, PtsCount: 1},
	}, 10); idx != -1 {
		t.Fatalf("grouped updates sharing pts should not have gap, got %d", idx)
	}

	if idx := findChannelPtsUpdateGap([]channelmsg.PtsUpdateDO{
		{Pts: 12, PtsCount: 1},
	}, 10); idx != 0 {
		t.Fatalf("gap before first row should be detected at 0, got %d", idx)
	}

	if idx := findChannelPtsUpdateGap([]channelmsg.PtsUpdateDO{
		{Pts: 11, PtsCount: 1},
		{Pts: 13, PtsCount: 1},
	}, 10); idx != 1 {
		t.Fatalf("internal gap should be detected at 1, got %d", idx)
	}

	if idx := findChannelPtsUpdateGap([]channelmsg.PtsUpdateDO{
		{Pts: 11, PtsCount: 0},
	}, 10); idx != 0 {
		t.Fatalf("missing pts_count must be treated as a gap, got %d", idx)
	}
}

func TestDecodeChannelPtsUpdates(t *testing.T) {
	c := New(context.Background(), nil)
	newMsgUpdate := mtproto.MakeTLUpdateNewChannelMessage(&mtproto.Update{
		Message_MESSAGE: mtproto.MakeTLMessage(&mtproto.Message{
			Id:      11,
			PeerId:  mtproto.MakePeerChannel(99),
			FromId:  mtproto.MakePeerUser(1001),
			Message: "hello",
		}).To_Message(),
		Pts_INT32: 5,
		PtsCount:  1,
	}).To_Update()
	deleteUpdate := mtproto.MakeTLUpdateDeleteChannelMessages(&mtproto.Update{
		ChannelId: 99,
		Messages:  []int32{11},
		Pts_INT32: 6,
		PtsCount:  1,
	}).To_Update()

	newData, err := jsonx.MarshalToString(newMsgUpdate)
	if err != nil {
		t.Fatal(err)
	}
	deleteData, err := jsonx.MarshalToString(deleteUpdate)
	if err != nil {
		t.Fatal(err)
	}

	rows := []channelmsg.PtsUpdateDO{
		{Id: 1, Pts: 5, PtsCount: 1, UpdateType: mtproto.GetUpdateType(newMsgUpdate), UpdateData: newData},
		{Id: 2, Pts: 5, PtsCount: 0, UpdateType: mtproto.GetUpdateType(deleteUpdate), UpdateData: deleteData},
	}

	newMessages, otherUpdates, err := c.decodeChannelPtsUpdates(rows)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if len(newMessages) != 1 || newMessages[0].GetId() != 11 || newMessages[0].GetMessage() != "hello" {
		t.Fatalf("unexpected new messages: %+v", newMessages)
	}
	if len(otherUpdates) != 1 || otherUpdates[0].GetPredicateName() != mtproto.Predicate_updateDeleteChannelMessages {
		t.Fatalf("unexpected other updates: %+v", otherUpdates)
	}

	badJSONRows := append(rows, channelmsg.PtsUpdateDO{
		Id: 3, Pts: 6, PtsCount: 1, UpdateType: 123, UpdateData: "{bad json",
	})
	if _, _, err = c.decodeChannelPtsUpdates(badJSONRows); err == nil {
		t.Fatal("corrupted update log row must fail decoding so pts cannot advance past it")
	}

	mismatchedRows := append(rows, channelmsg.PtsUpdateDO{
		Id: 4, Pts: 6, PtsCount: 1, UpdateType: 123, UpdateData: deleteData,
	})
	if _, _, err = c.decodeChannelPtsUpdates(mismatchedRows); err == nil {
		t.Fatal("mismatched update log row must fail decoding so pts cannot advance past it")
	}
}

func TestChannelDifferenceVariants(t *testing.T) {
	empty := updates.MakeChannelDifferenceEmpty(7)
	if empty.GetPredicateName() != updates.Predicate_channelDifferenceEmpty || !empty.GetFinal() || empty.GetPts() != 7 {
		t.Fatalf("unexpected empty difference: %+v", empty)
	}
	slice := updates.MakeChannelDifferenceSlice(8, []*mtproto.Message{}, []*mtproto.Update{})
	if slice.GetPredicateName() != updates.Predicate_channelDifferenceSlice || slice.GetFinal() || slice.GetPts() != 8 {
		t.Fatalf("unexpected slice difference: %+v", slice)
	}
	tooLong := updates.MakeChannelDifferenceTooLong(9)
	if tooLong.GetPredicateName() != updates.Predicate_channelDifferenceTooLong || !tooLong.GetFinal() || tooLong.GetPts() != 9 {
		t.Fatalf("unexpected tooLong difference: %+v", tooLong)
	}
}
