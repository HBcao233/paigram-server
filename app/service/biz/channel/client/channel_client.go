package channel_client

import (
	"context"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/proto/mtproto/rpc/metadata"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
	"github.com/zeromicro/go-zero/zrpc"
)

var _ *mtproto.Bool

type ChannelClient interface {
	ChannelGetMutableChannel(ctx context.Context, in *channelpb.TLChannelGetMutableChannel) (*channelpb.MutableChannel, error)
	ChannelGetChannelListByIdList(ctx context.Context, in *channelpb.TLChannelGetChannelListByIdList) (*channelpb.Vector_MutableChannel, error)
	ChannelCreateChannel(ctx context.Context, in *channelpb.TLChannelCreateChannel) (*channelpb.MutableChannel, error)
	ChannelMigrateFromChat(ctx context.Context, in *channelpb.TLChannelMigrateFromChat) (*channelpb.MutableChannel, error)
	ChannelEditTitle(ctx context.Context, in *channelpb.TLChannelEditTitle) (*channelpb.MutableChannel, error)
	ChannelEditAbout(ctx context.Context, in *channelpb.TLChannelEditAbout) (*channelpb.MutableChannel, error)
	ChannelEditPhoto(ctx context.Context, in *channelpb.TLChannelEditPhoto) (*channelpb.MutableChannel, error)
	ChannelTogglePreHistoryHidden(ctx context.Context, in *channelpb.TLChannelTogglePreHistoryHidden) (*channelpb.MutableChannel, error)
	ChannelGetFullChannel(ctx context.Context, in *channelpb.TLChannelGetFullChannel) (*channelpb.MutableChannel, error)
	ChannelGetParticipants(ctx context.Context, in *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error)
	ChannelGetParticipant(ctx context.Context, in *channelpb.TLChannelGetParticipant) (*mtproto.ChannelParticipant, error)
	ChannelInviteToChannel(ctx context.Context, in *channelpb.TLChannelInviteToChannel) (*channelpb.MutableChannel, error)
	ChannelLeaveChannel(ctx context.Context, in *channelpb.TLChannelLeaveChannel) (*channelpb.MutableChannel, error)
	ChannelEditAdmin(ctx context.Context, in *channelpb.TLChannelEditAdmin) (*channelpb.MutableChannel, error)
	ChannelEditBanned(ctx context.Context, in *channelpb.TLChannelEditBanned) (*channelpb.MutableChannel, error)
	ChannelJoinChannel(ctx context.Context, in *channelpb.TLChannelJoinChannel) (*channelpb.MutableChannel, error)
	ChannelDeleteChannel(ctx context.Context, in *channelpb.TLChannelDeleteChannel) (*channelpb.MutableChannel, error)
	ChannelCheckChatInvite(ctx context.Context, in *channelpb.TLChannelCheckChatInvite) (*mtproto.ChatInvite, error)
	ChannelImportChatInvite(ctx context.Context, in *channelpb.TLChannelImportChatInvite) (*channelpb.MutableChannel, error)
	ChannelExportChatInvite(ctx context.Context, in *channelpb.TLChannelExportChatInvite) (*mtproto.ExportedChatInvite, error)
	ChannelGetExportedChatInvites(ctx context.Context, in *chatpb.TLChatGetExportedChatInvites) (*chatpb.Vector_ExportedChatInvite, error)
	ChannelGetAdminsWithInvites(ctx context.Context, in *chatpb.TLChatGetAdminsWithInvites) (*chatpb.Vector_ChatAdminWithInvites, error)
	ChannelGetChatInviteImporters(ctx context.Context, in *chatpb.TLChatGetChatInviteImporters) (*chatpb.Vector_ChatInviteImporter, error)
}

type defaultChannelClient struct {
	cli zrpc.Client
}

func NewChannelClient(cli zrpc.Client) ChannelClient {
	return &defaultChannelClient{cli: cli}
}

func (m *defaultChannelClient) withMetadata(ctx context.Context) context.Context {
	if md := metadata.RpcMetadataFromIncoming(ctx); md != nil {
		ctx, _ = metadata.RpcMetadataToOutgoing(ctx, md)
	}
	return ctx
}

func (m *defaultChannelClient) ChannelGetMutableChannel(ctx context.Context, in *channelpb.TLChannelGetMutableChannel) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetMutableChannel(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelGetChannelListByIdList(ctx context.Context, in *channelpb.TLChannelGetChannelListByIdList) (*channelpb.Vector_MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetChannelListByIdList(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelCreateChannel(ctx context.Context, in *channelpb.TLChannelCreateChannel) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelCreateChannel(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelMigrateFromChat(ctx context.Context, in *channelpb.TLChannelMigrateFromChat) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelMigrateFromChat(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelEditTitle(ctx context.Context, in *channelpb.TLChannelEditTitle) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelEditTitle(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelEditAbout(ctx context.Context, in *channelpb.TLChannelEditAbout) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelEditAbout(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelEditPhoto(ctx context.Context, in *channelpb.TLChannelEditPhoto) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelEditPhoto(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelTogglePreHistoryHidden(ctx context.Context, in *channelpb.TLChannelTogglePreHistoryHidden) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelTogglePreHistoryHidden(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelGetFullChannel(ctx context.Context, in *channelpb.TLChannelGetFullChannel) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetFullChannel(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelGetParticipants(ctx context.Context, in *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetParticipants(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelGetParticipant(ctx context.Context, in *channelpb.TLChannelGetParticipant) (*mtproto.ChannelParticipant, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetParticipant(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelInviteToChannel(ctx context.Context, in *channelpb.TLChannelInviteToChannel) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelInviteToChannel(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelLeaveChannel(ctx context.Context, in *channelpb.TLChannelLeaveChannel) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelLeaveChannel(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelEditAdmin(ctx context.Context, in *channelpb.TLChannelEditAdmin) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelEditAdmin(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelEditBanned(ctx context.Context, in *channelpb.TLChannelEditBanned) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelEditBanned(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelJoinChannel(ctx context.Context, in *channelpb.TLChannelJoinChannel) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelJoinChannel(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelDeleteChannel(ctx context.Context, in *channelpb.TLChannelDeleteChannel) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelDeleteChannel(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelCheckChatInvite(ctx context.Context, in *channelpb.TLChannelCheckChatInvite) (*mtproto.ChatInvite, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelCheckChatInvite(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelImportChatInvite(ctx context.Context, in *channelpb.TLChannelImportChatInvite) (*channelpb.MutableChannel, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelImportChatInvite(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelExportChatInvite(ctx context.Context, in *channelpb.TLChannelExportChatInvite) (*mtproto.ExportedChatInvite, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelExportChatInvite(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelGetExportedChatInvites(ctx context.Context, in *chatpb.TLChatGetExportedChatInvites) (*chatpb.Vector_ExportedChatInvite, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetExportedChatInvites(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelGetAdminsWithInvites(ctx context.Context, in *chatpb.TLChatGetAdminsWithInvites) (*chatpb.Vector_ChatAdminWithInvites, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetAdminsWithInvites(m.withMetadata(ctx), in)
}

func (m *defaultChannelClient) ChannelGetChatInviteImporters(ctx context.Context, in *chatpb.TLChatGetChatInviteImporters) (*chatpb.Vector_ChatInviteImporter, error) {
	return channelpb.NewRPCChannelClient(m.cli.Conn()).ChannelGetChatInviteImporters(m.withMetadata(ctx), in)
}
