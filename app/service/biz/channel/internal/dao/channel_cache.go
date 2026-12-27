package dao

import (
	"context"
	"errors"
	"fmt"

	"github.com/teamgram/marmota/pkg/stores/sqlc"
	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/teamgram/teamgram-server/app/service/media/media"
)

const (
	channelKeyPrefix            = "channel"
	channelParticipantKeyPrefix = "channel_participant.1"
)

type ChannelCacheData struct {
	ChannelData       *mtproto.Chat     `json:"channel_data"`
	ChannelFullData   *mtproto.ChatFull `json:"channel_full_data"`
	ParticipantIdList []int64           `json:"participant_id_list"`
}

func (d *Dao) GetChannelCacheKey(channelId int64) string {
	return fmt.Sprintf("%s#%d", channelKeyPrefix, channelId)
}

func (d *Dao) GetChannelParticipantCacheKey(channelId, userId int64) string {
	return fmt.Sprintf("%s#%d_%d", channelParticipantKeyPrefix, channelId, userId)
}

func (d *Dao) getChannelData(ctx context.Context, channelId int64) (*ChannelCacheData, error) {
	cacheData := &ChannelCacheData{}
	err := d.CachedConn.QueryRow(
		ctx,
		cacheData,
		d.GetChannelCacheKey(channelId),
		func(ctx context.Context, conn *sqlx.DB, v interface{}) error {
			do, err := d.ChannelsDAO.Select(ctx, channelId)
			if err != nil {
				return err
			}
			if do == nil {
				return sqlc.ErrNotFound
			}

			pts := int32(0)
			if ptsDO, _ := d.ChannelPtsDAO.Select(ctx, channelId); ptsDO != nil {
				pts = ptsDO.Pts
			}

			var photo *mtproto.Photo
			if do.PhotoId != 0 {
				photo, _ = d.MediaClient.MediaGetPhoto(ctx, &media.TLMediaGetPhoto{PhotoId: do.PhotoId})
			}

			data := v.(*ChannelCacheData)
			data.ChannelData = d.MakeChannelByDO(do, pts, photo)
			data.ChannelFullData = d.MakeChannelFullByDO(do, pts, photo)

			rows, err := d.ChannelParticipantsDAO.SelectListByChannel(ctx, channelId)
			if err != nil {
				return err
			}
			data.ParticipantIdList = make([]int64, 0, len(rows))
			for _, row := range rows {
				data.ParticipantIdList = append(data.ParticipantIdList, row.UserId)
			}
			return nil
		})
	if err != nil {
		if errors.Is(err, sqlc.ErrNotFound) {
			return nil, mtproto.ErrChannelInvalid
		}
		return nil, err
	}
	return cacheData, nil
}

func (d *Dao) getChannelParticipantListByIdList(ctx context.Context, channelId int64, idList []int64) []*mtproto.ChannelParticipant {
	if len(idList) == 0 {
		return []*mtproto.ChannelParticipant{}
	}
	participants := make([]*mtproto.ChannelParticipant, 0, len(idList))
	for _, userId := range idList {
		var p *mtproto.ChannelParticipant
		err := d.CachedConn.QueryRow(
			ctx,
			&p,
			d.GetChannelParticipantCacheKey(channelId, userId),
			func(ctx context.Context, conn *sqlx.DB, v interface{}) error {
				do, err := d.ChannelParticipantsDAO.SelectByChannelAndUser(ctx, channelId, userId)
				if err != nil {
					return err
				}
				if do == nil {
					return sqlc.ErrNotFound
				}
				*v.(**mtproto.ChannelParticipant) = d.MakeChannelParticipantByDO(do)
				return nil
			})
		if err == nil && p != nil {
			participants = append(participants, p)
		}
	}
	return participants
}

func (d *Dao) GetMutableChannel(ctx context.Context, channelId int64, id ...int64) (*channelpb.MutableChannel, error) {
	cacheData, err := d.getChannelData(ctx, channelId)
	if err != nil {
		return nil, err
	}

	idList := id
	if len(idList) == 0 {
		idList = cacheData.ParticipantIdList
	}
	participants := d.getChannelParticipantListByIdList(ctx, channelId, idList)

	return &channelpb.MutableChannel{
		PredicateName:       "mutableChannel",
		Channel:             cacheData.ChannelData,
		ChannelFull:         cacheData.ChannelFullData,
		ChannelParticipants: participants,
	}, nil
}

func (d *Dao) GetMutableChannelByDO(ctx context.Context, do *dataobject.ChannelsDO, participants []*dataobject.ChannelParticipantsDO) (*channelpb.MutableChannel, error) {
	pts := int32(0)
	if ptsDO, _ := d.ChannelPtsDAO.Select(ctx, do.Id); ptsDO != nil {
		pts = ptsDO.Pts
	}
	var photo *mtproto.Photo
	if do.PhotoId != 0 {
		photo, _ = d.MediaClient.MediaGetPhoto(ctx, &media.TLMediaGetPhoto{PhotoId: do.PhotoId})
	}

	m := &channelpb.MutableChannel{
		PredicateName: "mutableChannel",
		Channel:       d.MakeChannelByDO(do, pts, photo),
		ChannelFull:   d.MakeChannelFullByDO(do, pts, photo),
	}
	for _, p := range participants {
		m.ChannelParticipants = append(m.ChannelParticipants, d.MakeChannelParticipantByDO(p))
	}
	return m, nil
}

func (d *Dao) PutMutableChannel(ctx context.Context, m *channelpb.MutableChannel) error {
	if m == nil || m.Channel == nil {
		return nil
	}
	rows, err := d.ChannelParticipantsDAO.SelectListByChannel(ctx, m.Id())
	if err != nil {
		return err
	}
	cacheData := &ChannelCacheData{
		ChannelData:       m.Channel,
		ChannelFullData:   m.ChannelFull,
		ParticipantIdList: make([]int64, 0, len(rows)),
	}
	for _, row := range rows {
		if row.UserId != 0 {
			cacheData.ParticipantIdList = append(cacheData.ParticipantIdList, row.UserId)
		}
	}
	if err := d.CachedConn.SetCache(ctx, d.GetChannelCacheKey(m.Id()), cacheData); err != nil {
		return err
	}
	for _, p := range m.ChannelParticipants {
		userId := channelpb.ChannelParticipantUserId(p)
		if userId != 0 {
			_ = d.CachedConn.SetCache(ctx, d.GetChannelParticipantCacheKey(m.Id(), userId), p)
		}
	}
	return nil
}
