package dao

import (
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/dal/dataobject"
	"github.com/teamgram/teamgram-server/pkg/env2"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func makeChatPhoto(photo *mtproto.Photo) *mtproto.ChatPhoto {
	if photo == nil {
		return mtproto.MakeTLChatPhotoEmpty(nil).To_ChatPhoto()
	}
	return mtproto.MakeChatPhotoByPhoto(photo)
}

func makeFullPhoto(photo *mtproto.Photo) *mtproto.Photo {
	if photo == nil {
		return mtproto.MakeTLPhotoEmpty(nil).To_Photo()
	}
	return photo
}

func (d *Dao) MakeChannelByDO(do *dataobject.ChannelsDO, pts int32, photo *mtproto.Photo) *mtproto.Chat {
	chat := &mtproto.Chat{
		Id:                          do.Id,
		Title:                       do.Title,
		Photo:                       makeChatPhoto(photo),
		Deactivated:                 do.Deactivated,
		Noforwards:                  do.Noforwards,
		ParticipantsCount_INT32:     do.ParticipantCount,
		Date:                        int32(do.Date),
		Version:                     do.Version,
		AccessHash_FLAGINT64:        wrapperspb.Int64(do.AccessHash),
		DefaultBannedRights:         mtproto.BannedRights(do.DefaultBannedRights).ToChatBannedRights(),
		Broadcast:                   do.Broadcast,
		Megagroup:                   do.Megagroup,
		Signatures:                  do.Signatures,
		SlowmodeEnabled:             do.SlowmodeSeconds > 0,
		JoinToSend:                  do.JoinToSend,
		JoinRequest:                 do.JoinRequest,
		ParticipantsCount_FLAGINT32: wrapperspb.Int32(do.ParticipantCount),
	}
	if do.Username != "" {
		chat.Username = wrapperspb.String(do.Username)
	}
	return mtproto.MakeTLChannel(chat).To_Chat()
}

func (d *Dao) MakeChannelFullByDO(do *dataobject.ChannelsDO, pts int32, photo *mtproto.Photo) *mtproto.ChatFull {
	full := &mtproto.ChatFull{
		Id:                 do.Id,
		About:              do.About,
		ChatPhoto:          makeFullPhoto(photo),
		NotifySettings:     mtproto.MakeTLPeerNotifySettings(&mtproto.PeerNotifySettings{}).To_PeerNotifySettings(),
		HiddenPrehistory:   do.HiddenPrehistory,
		ParticipantsHidden: do.ParticipantsHidden,
		SlowmodeSeconds:    wrapperspb.Int32(do.SlowmodeSeconds),
		TtlPeriod:          wrapperspb.Int32(do.TtlPeriod),
		AvailableMinId:     wrapperspb.Int32(do.AvailableMinId),
		Pts:                pts,
		ParticipantsCount:  wrapperspb.Int32(do.ParticipantCount),
	}
	if do.MigratedFromChatId != 0 {
		full.MigratedFromChatId = wrapperspb.Int64(do.MigratedFromChatId)
	}
	if do.MigratedFromMaxId != 0 {
		full.MigratedFromMaxId = wrapperspb.Int32(do.MigratedFromMaxId)
	}
	return mtproto.MakeTLChannelFull(full).To_ChatFull()
}

func participantDateByDO(do *dataobject.ChannelParticipantsDO) int32 {
	switch {
	case do.ParticipantType == mtproto.ChatMemberBanned && do.KickedAt != 0:
		return int32(do.KickedAt)
	case do.State == mtproto.ChatMemberStateLeft && do.LeftAt != 0:
		return int32(do.LeftAt)
	case do.State == mtproto.ChatMemberStateKicked && do.KickedAt != 0:
		return int32(do.KickedAt)
	case do.KickedAt != 0:
		return int32(do.KickedAt)
	case do.LeftAt != 0:
		return int32(do.LeftAt)
	default:
		return int32(do.JoinedAt)
	}
}

func (d *Dao) MakeChannelParticipantByDO(do *dataobject.ChannelParticipantsDO) *mtproto.ChannelParticipant {
	participant := &mtproto.ChannelParticipant{
		UserId:          do.UserId,
		Date:            participantDateByDO(do),
		InviterId_INT64: do.InviterUserId,
		Rank:            makeFlagsString(do.Rank),
		Left:            do.State == mtproto.ChatMemberStateLeft || do.State == mtproto.ChatMemberStateKicked,
	}
	if do.AdminRights != 0 {
		participant.AdminRights = mtproto.AdminRights(int32(do.AdminRights)).ToChatAdminRights()
	}
	if do.BannedRights != 0 {
		participant.BannedRights = mtproto.BannedRights(do.BannedRights).ToChatBannedRights()
	}
	if do.InviterUserId != 0 {
		participant.InviterId_FLAGINT64 = wrapperspb.Int64(do.InviterUserId)
	}

	switch {
	case do.ParticipantType == mtproto.ChatMemberBanned:
		if participant.BannedRights == nil {
			participant.BannedRights = mtproto.MakeDefaultBannedRights()
		}
		participant.Left = do.State == mtproto.ChatMemberStateLeft || do.State == mtproto.ChatMemberStateKicked
		participant.Peer = mtproto.MakeTLPeerUser(&mtproto.Peer{UserId: do.UserId}).To_Peer()
		return mtproto.MakeTLChannelParticipantBanned(participant).To_ChannelParticipant()
	case do.State == mtproto.ChatMemberStateLeft || do.State == mtproto.ChatMemberStateKicked:
		participant.Left = true
		participant.Peer = mtproto.MakeTLPeerUser(&mtproto.Peer{UserId: do.UserId}).To_Peer()
		return mtproto.MakeTLChannelParticipantLeft(participant).To_ChannelParticipant()
	case do.ParticipantType == mtproto.ChatMemberCreator:
		if participant.AdminRights == nil {
			participant.AdminRights = mtproto.MakeDefaultChatAdminRights()
		}
		return mtproto.MakeTLChannelParticipantCreator(participant).To_ChannelParticipant()
	case do.ParticipantType == mtproto.ChatMemberAdmin:
		if participant.AdminRights == nil {
			participant.AdminRights = mtproto.MakeTLChatAdminRights(&mtproto.ChatAdminRights{}).To_ChatAdminRights()
		}
		return mtproto.MakeTLChannelParticipantAdmin(participant).To_ChannelParticipant()
	case do.BannedRights != 0:
		// 仅限制发言/邀请等但仍留在频道的成员，需用 channelParticipantBanned 保留 banned_rights，
		// 通过 left=false 与真正被踢出的成员区分。
		participant.Left = false
		participant.Peer = mtproto.MakeTLPeerUser(&mtproto.Peer{UserId: do.UserId}).To_Peer()
		return mtproto.MakeTLChannelParticipantBanned(participant).To_ChannelParticipant()
	default:
		return mtproto.MakeTLChannelParticipant(participant).To_ChannelParticipant()
	}
}

func (d *Dao) MakeChannelInviteExported(do *dataobject.ChannelInvitesDO) *mtproto.ExportedChatInvite {
	invite := &mtproto.ExportedChatInvite{
		Revoked:       do.Revoked,
		Permanent:     do.Permanent,
		RequestNeeded: do.RequestNeeded,
		Link:          "https://" + env2.TDotMe + "/+" + do.Link,
		AdminId:       do.AdminId,
		Date:          int32(do.Date2),
		StartDate:     makeFlagsInt32(int32(do.StartDate)),
		ExpireDate:    makeFlagsInt32(int32(do.ExpireDate)),
		UsageLimit:    makeFlagsInt32(do.UsageLimit),
		Usage:         makeFlagsInt32(do.Usage2),
		Requested:     makeFlagsInt32(do.Requested),
		Title:         makeFlagsString(do.Title),
	}
	return mtproto.MakeTLChatInviteExported(invite).To_ExportedChatInvite()
}

func makeFlagsInt32(v int32) *wrapperspb.Int32Value {
	if v == 0 {
		return nil
	}
	return wrapperspb.Int32(v)
}

func makeFlagsString(v string) *wrapperspb.StringValue {
	if v == "" {
		return nil
	}
	return wrapperspb.String(v)
}
