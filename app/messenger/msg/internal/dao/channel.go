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
	message := proto.Clone(outBox.GetMessage()).(*mtproto.Message)
	message = channelmsg.NormalizeMessage(message, channelId, fromId)
	if message.GetDate() == 0 {
		message.Date = int32(time.Now().Unix())
	}
	message.Out = false
	mentioned := channelmsg.HasAnyMention(message)

	var (
		do  *channelmsg.MessageDO
		pts int32
	)

	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err error
		pts, err = d.ChannelStore.IncrementPtsTx(tx, channelId)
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
		do = &channelmsg.MessageDO{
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
		result.Err = d.ChannelStore.InsertTx(tx, do)
	})
	if tR.Err != nil {
		return nil, tR.Err
	}

	d.invalidateChannelCache(ctx, channelId)

	box := channelmsg.MakeMessageBox(fromId, do)
	box.RandomId = outBox.RandomId
	box.Pts = pts
	box.PtsCount = 1
	box.Message = message
	return &ChannelMessageResult{Box: box, Message: message, Pts: pts}, nil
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
	var pts int32
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err error
		pts, err = d.ChannelStore.IncrementPtsTx(tx, channelId)
		if err != nil {
			result.Err = err
			return
		}
		_, result.Err = d.ChannelStore.SoftDeleteByIDsTx(tx, channelId, ids)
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
		_, result.Err = d.ChannelStore.UpdatePinnedTx(tx, channelId, id, pinned)
	})
	if tR.Err != nil {
		return 0, tR.Err
	}
	d.invalidateChannelCache(ctx, channelId)
	return pts, nil
}

func (d *Dao) UnpinAllChannelMessagesV2(ctx context.Context, channelId int64) ([]int32, int32, error) {
	idList, err := d.ChannelStore.SelectPinnedIDs(ctx, channelId, 0)
	if err != nil {
		return nil, 0, err
	}
	if len(idList) == 0 {
		pts, _ := d.ChannelStore.SelectPts(ctx, channelId)
		return idList, pts, nil
	}
	var pts int32
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err2 error
		pts, err2 = d.ChannelStore.IncrementPtsTx(tx, channelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		_, result.Err = d.ChannelStore.UpdateUnpinnedAllTx(tx, channelId)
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
	var pts int32
	tR := sqlx.TxWrapper(ctx, d.DB, func(tx *sqlx.Tx, result *sqlx.StoreResult) {
		var err2 error
		pts, err2 = d.ChannelStore.IncrementPtsTx(tx, channelId)
		if err2 != nil {
			result.Err = err2
			return
		}
		_, result.Err = d.ChannelStore.SoftDeleteAllTx(tx, channelId, maxId)
	})
	if tR.Err != nil {
		return nil, 0, tR.Err
	}
	d.invalidateChannelCache(ctx, channelId)
	return ids, pts, nil
}
