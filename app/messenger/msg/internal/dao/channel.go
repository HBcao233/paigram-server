package dao

import (
	"context"
	"fmt"
	"time"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/messenger/msg/msg/msg"
	"github.com/teamgram/teamgram-server/pkg/channelmsg"
	"google.golang.org/protobuf/proto"
)

type ChannelMessageResult struct {
	Box     *mtproto.MessageBox
	Message *mtproto.Message
	Pts     int32
}

func (d *Dao) channelCacheKey(channelId int64) string {
	return fmt.Sprintf("channel#%d", channelId)
}

func (d *Dao) invalidateChannelCache(ctx context.Context, channelId int64) {
	_ = d.CachedConn.DelCache(ctx, d.channelCacheKey(channelId))
}

func (d *Dao) invalidateChannelParticipantCache(ctx context.Context, channelId, userId int64) {
	_ = d.CachedConn.DelCache(ctx, fmt.Sprintf("channel_participant.1#%d_%d", channelId, userId))
}

func (d *Dao) SendChannelMessageV2(ctx context.Context, fromId, channelId int64, outBox *msg.OutboxMessage) (*ChannelMessageResult, error) {
	results, err := d.SendChannelMessagesV2(ctx, fromId, channelId, []*msg.OutboxMessage{outBox})
	if err != nil {
		return nil, err
	}
	return results[0], nil
}

// SendChannelMessagesV2 在单个事务中写入一批频道消息，避免部分成功造成重试重复。
func (d *Dao) SendChannelMessagesV2(ctx context.Context, fromId, channelId int64, outBoxes []*msg.OutboxMessage) ([]*ChannelMessageResult, error) {
	if len(outBoxes) == 0 {
		return nil, mtproto.ErrInputRequestInvalid
	}
	results := make([]*ChannelMessageResult, len(outBoxes))

	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		for i, outBox := range outBoxes {
			message := proto.Clone(outBox.GetMessage()).(*mtproto.Message)
			message = channelmsg.NormalizeMessage(message, channelId, fromId)
			if message.GetDate() == 0 {
				message.Date = int32(time.Now().Unix())
			}
			message.Out = false
			mentioned := channelmsg.HasAnyMention(message)

			pts, err := d.ChannelStore.IncrementPtsTx(tx, channelId)
			if err != nil {
				result.Err = err
				return
			}
			id, err := d.ChannelStore.NextMessageIDTx(tx, channelId)
			if err != nil {
				result.Err = err
				return
			}
			message.Id = id
			data := channelmsg.MarshalMessage(message)
			if data == "" {
				result.Err = mtproto.ErrInputRequestInvalid
				return
			}
			do := &channelmsg.MessageDO{
				ChannelId:    channelId,
				Id:           id,
				Pts:          pts,
				SenderUserId: fromId,
				MessageData:  data,
				Mentioned:    mentioned,
				Pinned:       false,
				Date2:        int64(message.Date),
				TtlPeriod:    message.GetTtlPeriod().GetValue(),
				Deleted:      false,
			}
			if err = d.ChannelStore.InsertTx(tx, do); err != nil {
				result.Err = err
				return
			}
			update := mtproto.MakeTLUpdateNewChannelMessage(&mtproto.Update{
				Message_MESSAGE: message,
				Pts_INT32:       pts,
				PtsCount:        1,
			}).To_Update()
			if err = d.ChannelStore.AppendPtsUpdatesTx(tx, channelId, pts, 1, update); err != nil {
				result.Err = err
				return
			}
			box := channelmsg.MakeMessageBox(fromId, do)
			box.RandomId = outBox.RandomId
			box.Pts = pts
			box.PtsCount = 1
			box.Message = message
			results[i] = &ChannelMessageResult{Box: box, Message: message, Pts: pts}
		}
	})
	if tR.Err != nil {
		return nil, tR.Err
	}

	d.invalidateChannelCache(ctx, channelId)
	return results, nil
}

func (d *Dao) EditChannelMessageV2(ctx context.Context, fromId, channelId int64, id int32, newMessage *mtproto.Message) (*ChannelMessageResult, error) {
	existing, err := d.ChannelStore.SelectByID(ctx, channelId, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, mtproto.ErrMessageIdInvalid
	}

	message := proto.Clone(newMessage).(*mtproto.Message)
	message = channelmsg.NormalizeMessage(message, channelId, fromId)
	message.Id = id
	data := channelmsg.MarshalMessage(message)
	if data == "" {
		return nil, mtproto.ErrInputRequestInvalid
	}
	mentioned := channelmsg.HasAnyMention(message)

	var pts int32
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err2 error
		pts, err2 = d.ChannelStore.IncrementPtsTx(tx, channelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 = d.ChannelStore.UpdateMessageDataTx(tx, channelId, id, data, mentioned); err2 != nil {
			result.Err = err2
			return
		}
		update := mtproto.MakeTLUpdateEditChannelMessage(&mtproto.Update{
			Message_MESSAGE: message,
			Pts_INT32:       pts,
			PtsCount:        1,
		}).To_Update()
		if err2 = d.ChannelStore.AppendPtsUpdatesTx(tx, channelId, pts, 1, update); err2 != nil {
			result.Err = err2
			return
		}
	})
	if tR.Err != nil {
		return nil, tR.Err
	}

	d.invalidateChannelCache(ctx, channelId)

	existing.MessageData = data
	existing.Mentioned = mentioned
	existing.Pts = pts
	existing.Date2 = int64(message.Date)
	if message.GetEditDate() != nil && message.GetEditDate().GetValue() != 0 {
		existing.Date2 = int64(message.GetEditDate().GetValue())
	}
	box := channelmsg.MakeMessageBox(fromId, existing)
	box.Pts = pts
	box.PtsCount = 1
	box.Message = message
	return &ChannelMessageResult{Box: box, Message: message, Pts: pts}, nil
}

func (d *Dao) DeleteChannelMessagesV2(ctx context.Context, channelId int64, ids []int32) (int32, error) {
	if len(ids) == 0 {
		pts, _ := d.ChannelStore.SelectPts(ctx, channelId)
		return pts, nil
	}
	ptsCount := int32(len(ids))
	var pts int32
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err error
		pts, err = d.ChannelStore.IncrementPtsByTx(tx, channelId, ptsCount)
		if err != nil {
			result.Err = err
			return
		}
		if _, err = d.ChannelStore.SoftDeleteByIDsTx(tx, channelId, ids); err != nil {
			result.Err = err
			return
		}
		update := mtproto.MakeTLUpdateDeleteChannelMessages(&mtproto.Update{
			ChannelId: channelId,
			Messages:  ids,
			Pts_INT32: pts,
			PtsCount:  ptsCount,
		}).To_Update()
		result.Err = d.ChannelStore.AppendPtsUpdatesTx(tx, channelId, pts, ptsCount, update)
	})
	if tR.Err != nil {
		return 0, tR.Err
	}
	d.invalidateChannelCache(ctx, channelId)
	return pts, nil
}

func (d *Dao) UpdateChannelPinnedMessageV2(ctx context.Context, channelId int64, id int32, pinned bool) (int32, error) {
	var pts int32
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err error
		pts, err = d.ChannelStore.IncrementPtsTx(tx, channelId)
		if err != nil {
			result.Err = err
			return
		}
		if _, err = d.ChannelStore.UpdatePinnedTx(tx, channelId, id, pinned); err != nil {
			result.Err = err
			return
		}
		update := mtproto.MakeTLUpdatePinnedChannelMessages(&mtproto.Update{
			Pinned:    pinned,
			ChannelId: channelId,
			Messages:  []int32{id},
			Pts_INT32: pts,
			PtsCount:  1,
		}).To_Update()
		result.Err = d.ChannelStore.AppendPtsUpdatesTx(tx, channelId, pts, 1, update)
	})
	if tR.Err != nil {
		return 0, tR.Err
	}
	d.invalidateChannelCache(ctx, channelId)
	return pts, nil
}

func (d *Dao) UnpinAllChannelMessagesV2(ctx context.Context, channelId int64) ([]int32, int32, error) {
	var (
		idList []int32
		pts    int32
	)
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		// 与其它频道写路径保持相同锁顺序：先锁 channel_pts，再操作消息行。
		// 无 pinned 消息时不创建缺失的 channel_pts 行，保持 no-op 语义。
		lockedPts, hasPts, err := d.ChannelStore.LockPtsIfExistsTx(tx, channelId)
		if err != nil {
			result.Err = err
			return
		}
		if !hasPts {
			hasPinned, err2 := d.ChannelStore.HasPinnedMessagesTx(tx, channelId)
			if err2 != nil {
				result.Err = err2
				return
			}
			if !hasPinned {
				pts = 0
				return
			}
			lockedPts, err = d.ChannelStore.LockPtsTx(tx, channelId)
			if err != nil {
				result.Err = err
				return
			}
		}
		idList, err = d.ChannelStore.SelectPinnedIDsForUpdateTx(tx, channelId)
		if err != nil {
			result.Err = err
			return
		}
		if len(idList) == 0 {
			pts = lockedPts
			return
		}
		ptsCount := int32(len(idList))
		pts, err = d.ChannelStore.AddLockedPtsTx(tx, channelId, lockedPts, ptsCount)
		if err != nil {
			result.Err = err
			return
		}
		if _, err = d.ChannelStore.UpdateUnpinnedAllTx(tx, channelId); err != nil {
			result.Err = err
			return
		}
		update := mtproto.MakeTLUpdatePinnedChannelMessages(&mtproto.Update{
			Pinned:    false,
			ChannelId: channelId,
			Messages:  idList,
			Pts_INT32: pts,
			PtsCount:  ptsCount,
		}).To_Update()
		result.Err = d.ChannelStore.AppendPtsUpdatesTx(tx, channelId, pts, ptsCount, update)
	})
	if tR.Err != nil {
		return nil, 0, tR.Err
	}
	d.invalidateChannelCache(ctx, channelId)
	return idList, pts, nil
}

func (d *Dao) ClearChannelHistoryForUserV2(ctx context.Context, userId, channelId int64, maxId int32) (int32, error) {
	if maxId <= 0 {
		var err error
		maxId, err = d.ChannelStore.MaxMessageID(ctx, channelId)
		if err != nil {
			return 0, err
		}
	}
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		_, result.Err = d.ChannelStore.SetParticipantAvailableMinIDTx(tx, channelId, userId, maxId)
	})
	if tR.Err != nil {
		return 0, tR.Err
	}
	d.invalidateChannelCache(ctx, channelId)
	d.invalidateChannelParticipantCache(ctx, channelId, userId)
	pts, _ := d.ChannelStore.SelectPts(ctx, channelId)
	return pts, nil
}

func (d *Dao) DeleteChannelHistoryForEveryoneV2(ctx context.Context, channelId int64, maxId int32) ([]int32, int32, error) {
	ids, err := d.ChannelStore.SelectActiveIDsUpTo(ctx, channelId, maxId)
	if err != nil {
		return nil, 0, err
	}
	if len(ids) == 0 {
		pts, _ := d.ChannelStore.SelectPts(ctx, channelId)
		return ids, pts, nil
	}
	ptsCount := int32(len(ids))
	var pts int32
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err2 error
		pts, err2 = d.ChannelStore.IncrementPtsByTx(tx, channelId, ptsCount)
		if err2 != nil {
			result.Err = err2
			return
		}
		if _, err2 = d.ChannelStore.SoftDeleteAllTx(tx, channelId, maxId); err2 != nil {
			result.Err = err2
			return
		}
		update := mtproto.MakeTLUpdateDeleteChannelMessages(&mtproto.Update{
			ChannelId: channelId,
			Messages:  ids,
			Pts_INT32: pts,
			PtsCount:  ptsCount,
		}).To_Update()
		result.Err = d.ChannelStore.AppendPtsUpdatesTx(tx, channelId, pts, ptsCount, update)
	})
	if tR.Err != nil {
		return nil, 0, tR.Err
	}
	d.invalidateChannelCache(ctx, channelId)
	return ids, pts, nil
}
