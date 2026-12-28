/*
 * Created from 'scheme.tl' by 'mtprotoc'
 *
 * Copyright (c) 2021-present,  Teamgram Studio (https://teamgram.io).
 *  All rights reserved.
 *
 * Author: teamgramio (teamgram.io@gmail.com)
 */

package core

import (
	"fmt"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/updates/updates"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
	"github.com/zeromicro/go-zero/core/jsonx"
)

const maxChannelPtsUpdateGroupRows = 2000

func buildPtsUpdatePage(rows []channelmsg.PtsUpdateDO, limit int) []channelmsg.PtsUpdateDO {
	if limit <= 0 {
		limit = 1
	}
	if len(rows) <= limit {
		return rows
	}
	cutoffPts := rows[limit-1].Pts
	end := limit
	for end < len(rows) && rows[end].Pts == cutoffPts {
		end++
	}
	return rows[:end]
}

func channelDifferenceFirstPtsTooOld(first *channelmsg.PtsUpdateDO, requestedPts int32) bool {
	if first == nil {
		return false
	}
	startPts := first.Pts - first.PtsCount
	if first.PtsCount <= 0 {
		startPts = first.Pts
	}
	return startPts > requestedPts
}

// findChannelPtsUpdateGap 返回第一个会跳过缺失 pts 区间的行下标，连续时返回 -1。
func findChannelPtsUpdateGap(rows []channelmsg.PtsUpdateDO, requestedPts int32) int {
	lastPts := requestedPts
	for i, row := range rows {
		startPts := row.Pts
		if row.PtsCount > 0 {
			startPts = row.Pts - row.PtsCount
		}
		if startPts > lastPts {
			return i
		}
		if row.Pts > lastPts {
			lastPts = row.Pts
		}
	}
	return -1
}

func (c *UpdatesCore) decodeChannelPtsUpdates(rows []channelmsg.PtsUpdateDO) ([]*mtproto.Message, []*mtproto.Update, error) {
	newMessages := make([]*mtproto.Message, 0)
	otherUpdates := make([]*mtproto.Update, 0)
	for _, row := range rows {
		update := &mtproto.Update{}
		if err := jsonx.UnmarshalFromString(row.UpdateData, update); err != nil {
			c.Logger.Errorf("unmarshal channel pts update(%d) error: %v", row.Id, err)
			return nil, nil, fmt.Errorf("unmarshal channel pts update %d: %w", row.Id, err)
		}
		update = update.FixData()
		if update.GetPredicateName() != mtproto.Predicate_updateNewChannelMessage &&
			row.UpdateType != 0 &&
			mtproto.GetUpdateType(update) != row.UpdateType {
			c.Logger.Errorf("channel pts update(%d) data type mismatch", row.Id)
			return nil, nil, fmt.Errorf("channel pts update %d data type mismatch", row.Id)
		}
		if update.GetPredicateName() == mtproto.Predicate_updateNewChannelMessage {
			if msg := update.GetMessage_MESSAGE(); msg != nil {
				newMessages = append(newMessages, msg)
			}
			continue
		}
		otherUpdates = append(otherUpdates, update)
	}
	return newMessages, otherUpdates, nil
}

// UpdatesGetChannelDifferenceV2
// updates.getChannelDifferenceV2 auth_key_id:long user_id:long channel_id:long pts:int limit:int = ChannelDifference;
func (c *UpdatesCore) UpdatesGetChannelDifferenceV2(in *updates.TLUpdatesGetChannelDifferenceV2) (*updates.ChannelDifference, error) {
	if in.ChannelId <= 0 {
		return nil, mtproto.ErrChannelInvalid
	}
	if in.UserId <= 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	ok, err := c.svcCtx.Dao.ChannelStore.IsActiveChannelParticipant(c.ctx, in.ChannelId, in.UserId)
	if err != nil {
		c.Logger.Errorf("updates.getChannelDifferenceV2 - check participant(%d, %d) error: %v", in.ChannelId, in.UserId, err)
		return nil, err
	}
	if !ok {
		return nil, mtproto.ErrChannelPrivate
	}

	currentPts, err := c.svcCtx.Dao.ChannelStore.SelectPts(c.ctx, in.ChannelId)
	if err != nil {
		c.Logger.Errorf("updates.getChannelDifferenceV2 - select pts(%d) error: %v", in.ChannelId, err)
		return nil, err
	}

	limit := int(in.Limit)
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	if in.Pts >= currentPts {
		return updates.MakeChannelDifferenceEmpty(currentPts), nil
	}

	first, err := c.svcCtx.Dao.ChannelStore.SelectFirstPtsUpdate(c.ctx, in.ChannelId)
	if err != nil {
		c.Logger.Errorf("updates.getChannelDifferenceV2 - select first update(%d) error: %v", in.ChannelId, err)
		return nil, err
	}
	if first == nil || channelDifferenceFirstPtsTooOld(first, in.Pts) {
		return updates.MakeChannelDifferenceTooLong(currentPts), nil
	}

	rows, err := c.svcCtx.Dao.ChannelStore.SelectPtsUpdatesByGtPts(c.ctx, in.ChannelId, in.Pts, int32(limit+1))
	if err != nil {
		c.Logger.Errorf("updates.getChannelDifferenceV2 - select updates(%d, %d) error: %v", in.ChannelId, in.Pts, err)
		return nil, err
	}
	if len(rows) == 0 {
		// There are newer pts on the channel, but the corresponding update log is
		// unavailable. Force the client to rebuild state instead of looping on a
		// slice that can never advance.
		return updates.MakeChannelDifferenceTooLong(currentPts), nil
	}
	if gapIndex := findChannelPtsUpdateGap(rows, in.Pts); gapIndex >= 0 {
		// Rows may have been pruned after SelectFirstPtsUpdate, or the log may
		// contain a hole. Never advance the client past missing updates.
		gap := rows[gapIndex]
		c.Logger.Errorf("updates.getChannelDifferenceV2 - update log gap(%d, %d, at %d, pts %d/%d)",
			in.ChannelId, in.Pts, gapIndex, gap.Pts, gap.PtsCount)
		return updates.MakeChannelDifferenceTooLong(currentPts), nil
	}

	var page []channelmsg.PtsUpdateDO
	if len(rows) <= limit {
		page = buildPtsUpdatePage(rows, limit)
	} else {
		probe := buildPtsUpdatePage(rows, limit)
		cutoffPts := probe[len(probe)-1].Pts
		if rows[limit].Pts > cutoffPts {
			page = rows[:limit]
		} else {
			page, err = c.svcCtx.Dao.ChannelStore.SelectPtsUpdatesByPtsRange(
				c.ctx, in.ChannelId, in.Pts, cutoffPts, maxChannelPtsUpdateGroupRows+1)
			if err != nil {
				c.Logger.Errorf("updates.getChannelDifferenceV2 - select update range(%d, %d, %d) error: %v",
					in.ChannelId, in.Pts, cutoffPts, err)
				return nil, err
			}
			if len(page) > maxChannelPtsUpdateGroupRows {
				c.Logger.Errorf("updates.getChannelDifferenceV2 - update group(%d, %d) exceeds %d rows",
					in.ChannelId, cutoffPts, maxChannelPtsUpdateGroupRows)
				return updates.MakeChannelDifferenceTooLong(currentPts), nil
			}
		}
	}
	if len(page) == 0 {
		return updates.MakeChannelDifferenceTooLong(currentPts), nil
	}

	lastPts := page[len(page)-1].Pts
	final := lastPts >= currentPts
	if !final {
		more, err2 := c.svcCtx.Dao.ChannelStore.SelectPtsUpdatesByGtPts(c.ctx, in.ChannelId, lastPts, 1)
		if err2 != nil {
			c.Logger.Errorf("updates.getChannelDifferenceV2 - select next update(%d, %d) error: %v", in.ChannelId, lastPts, err2)
			return nil, err2
		}
		if len(more) == 0 {
			// Updates between lastPts and currentPts are missing from the log.
			return updates.MakeChannelDifferenceTooLong(currentPts), nil
		}
		if findChannelPtsUpdateGap(more, lastPts) >= 0 {
			c.Logger.Errorf("updates.getChannelDifferenceV2 - update log gap after %d(%d)", in.ChannelId, lastPts)
			return updates.MakeChannelDifferenceTooLong(currentPts), nil
		}
	}

	newMessages, otherUpdates, err := c.decodeChannelPtsUpdates(page)
	if err != nil {
		c.Logger.Errorf("updates.getChannelDifferenceV2 - decode updates(%d, %d) error: %v", in.ChannelId, in.Pts, err)
		return updates.MakeChannelDifferenceTooLong(currentPts), nil
	}
	if final {
		return updates.MakeChannelDifference(lastPts, newMessages, otherUpdates), nil
	}
	return updates.MakeChannelDifferenceSlice(lastPts, newMessages, otherUpdates), nil
}
