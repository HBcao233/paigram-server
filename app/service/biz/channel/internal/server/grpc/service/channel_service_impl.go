package service

import (
	"context"

	"github.com/teamgram/proto/mtproto"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	"github.com/teamgram/teamgram-server/app/service/biz/channel/internal/core"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
)

func (s *Service) ChannelGetMutableChannel(ctx context.Context, request *channelpb.TLChannelGetMutableChannel) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetMutableChannel(request)
}

func (s *Service) ChannelGetChannelListByIdList(ctx context.Context, request *channelpb.TLChannelGetChannelListByIdList) (*channelpb.Vector_MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetChannelListByIdList(request)
}

func (s *Service) ChannelCreateChannel(ctx context.Context, request *channelpb.TLChannelCreateChannel) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelCreateChannel(request)
}

func (s *Service) ChannelMigrateFromChat(ctx context.Context, request *channelpb.TLChannelMigrateFromChat) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelMigrateFromChat(request)
}

func (s *Service) ChannelEditTitle(ctx context.Context, request *channelpb.TLChannelEditTitle) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelEditTitle(request)
}

func (s *Service) ChannelEditAbout(ctx context.Context, request *channelpb.TLChannelEditAbout) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelEditAbout(request)
}

func (s *Service) ChannelEditPhoto(ctx context.Context, request *channelpb.TLChannelEditPhoto) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelEditPhoto(request)
}

func (s *Service) ChannelTogglePreHistoryHidden(ctx context.Context, request *channelpb.TLChannelTogglePreHistoryHidden) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelTogglePreHistoryHidden(request)
}

func (s *Service) ChannelGetFullChannel(ctx context.Context, request *channelpb.TLChannelGetFullChannel) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetFullChannel(request)
}

func (s *Service) ChannelGetParticipants(ctx context.Context, request *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetParticipants(request)
}

func (s *Service) ChannelGetParticipant(ctx context.Context, request *channelpb.TLChannelGetParticipant) (*mtproto.ChannelParticipant, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetParticipant(request)
}

func (s *Service) ChannelInviteToChannel(ctx context.Context, request *channelpb.TLChannelInviteToChannel) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelInviteToChannel(request)
}

func (s *Service) ChannelLeaveChannel(ctx context.Context, request *channelpb.TLChannelLeaveChannel) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelLeaveChannel(request)
}

func (s *Service) ChannelEditAdmin(ctx context.Context, request *channelpb.TLChannelEditAdmin) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelEditAdmin(request)
}

func (s *Service) ChannelEditBanned(ctx context.Context, request *channelpb.TLChannelEditBanned) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelEditBanned(request)
}

func (s *Service) ChannelJoinChannel(ctx context.Context, request *channelpb.TLChannelJoinChannel) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelJoinChannel(request)
}

func (s *Service) ChannelDeleteChannel(ctx context.Context, request *channelpb.TLChannelDeleteChannel) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelDeleteChannel(request)
}

func (s *Service) ChannelCheckChatInvite(ctx context.Context, request *channelpb.TLChannelCheckChatInvite) (*mtproto.ChatInvite, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelCheckChatInvite(request)
}

func (s *Service) ChannelImportChatInvite(ctx context.Context, request *channelpb.TLChannelImportChatInvite) (*channelpb.MutableChannel, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelImportChatInvite(request)
}

func (s *Service) ChannelExportChatInvite(ctx context.Context, request *channelpb.TLChannelExportChatInvite) (*mtproto.ExportedChatInvite, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelExportChatInvite(request)
}

func (s *Service) ChannelGetExportedChatInvites(ctx context.Context, request *chatpb.TLChatGetExportedChatInvites) (*chatpb.Vector_ExportedChatInvite, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetExportedChatInvites(request)
}

func (s *Service) ChannelGetAdminsWithInvites(ctx context.Context, request *chatpb.TLChatGetAdminsWithInvites) (*chatpb.Vector_ChatAdminWithInvites, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetAdminsWithInvites(request)
}

func (s *Service) ChannelGetChatInviteImporters(ctx context.Context, request *chatpb.TLChatGetChatInviteImporters) (*chatpb.Vector_ChatInviteImporter, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelGetChatInviteImporters(request)
}
