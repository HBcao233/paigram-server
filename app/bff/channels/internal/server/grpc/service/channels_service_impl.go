// Copyright 2026 Teamgram Authors
//  All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// Author: teamgramio (teamgram.io@gmail.com)

package service

import (
	"context"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/bff/channels/internal/core"
)

func (s *Service) ChannelsGetMessages(ctx context.Context, request *mtproto.TLChannelsGetMessages) (*mtproto.Messages_Messages, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.getMessages - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsGetMessages(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.getMessages - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsDeleteMessages(ctx context.Context, request *mtproto.TLChannelsDeleteMessages) (*mtproto.Messages_AffectedMessages, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.deleteMessages - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsDeleteMessages(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.deleteMessages - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsReadHistory(ctx context.Context, request *mtproto.TLChannelsReadHistory) (*mtproto.Bool, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.readHistory - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsReadHistory(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.readHistory - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsReadMessageContents(ctx context.Context, request *mtproto.TLChannelsReadMessageContents) (*mtproto.Bool, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.readMessageContents - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsReadMessageContents(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.readMessageContents - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsDeleteHistory9BAA9647(ctx context.Context, request *mtproto.TLChannelsDeleteHistory9BAA9647) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.deleteHistory - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsDeleteHistory9BAA9647(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.deleteHistory - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsDeleteHistoryAF369D42(ctx context.Context, request *mtproto.TLChannelsDeleteHistoryAF369D42) (*mtproto.Bool, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.deleteHistory - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsDeleteHistoryAF369D42(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.deleteHistory - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsGetFullChannel(ctx context.Context, request *mtproto.TLChannelsGetFullChannel) (*mtproto.Messages_ChatFull, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.getFullChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsGetFullChannel(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.getFullChannel - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsTogglePreHistoryHidden(ctx context.Context, request *mtproto.TLChannelsTogglePreHistoryHidden) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.togglePreHistoryHidden - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsTogglePreHistoryHidden(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.togglePreHistoryHidden - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsCreateChannel(ctx context.Context, request *mtproto.TLChannelsCreateChannel) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.createChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsCreateChannel(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.createChannel - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsGetChannels(ctx context.Context, request *mtproto.TLChannelsGetChannels) (*mtproto.Messages_Chats, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.getChannels - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsGetChannels(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.getChannels - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsGetParticipants(ctx context.Context, request *mtproto.TLChannelsGetParticipants) (*mtproto.Channels_ChannelParticipants, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.getParticipants - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsGetParticipants(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.getParticipants - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsGetParticipant(ctx context.Context, request *mtproto.TLChannelsGetParticipant) (*mtproto.Channels_ChannelParticipant, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.getParticipant - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsGetParticipant(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.getParticipant - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsEditTitle(ctx context.Context, request *mtproto.TLChannelsEditTitle) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.editTitle - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsEditTitle(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.editTitle - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsEditPhoto(ctx context.Context, request *mtproto.TLChannelsEditPhoto) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.editPhoto - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsEditPhoto(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.editPhoto - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsEditAdmin(ctx context.Context, request *mtproto.TLChannelsEditAdmin) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.editAdmin - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsEditAdmin(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.editAdmin - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsEditBanned(ctx context.Context, request *mtproto.TLChannelsEditBanned) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.editBanned - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsEditBanned(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.editBanned - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsInviteToChannelC9E33D54(ctx context.Context, request *mtproto.TLChannelsInviteToChannelC9E33D54) (*mtproto.Messages_InvitedUsers, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.inviteToChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsInviteToChannelC9E33D54(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.inviteToChannel - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsInviteToChannel199F3A6C(ctx context.Context, request *mtproto.TLChannelsInviteToChannel199F3A6C) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.inviteToChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsInviteToChannel199F3A6C(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.inviteToChannel - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsLeaveChannel(ctx context.Context, request *mtproto.TLChannelsLeaveChannel) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.leaveChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsLeaveChannel(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.leaveChannel - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsJoinChannel24B524C5(ctx context.Context, request *mtproto.TLChannelsJoinChannel24B524C5) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.joinChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsJoinChannel24B524C5(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.joinChannel - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsJoinChannel7F6A1E22(ctx context.Context, request *mtproto.TLChannelsJoinChannel7F6A1E22) (*mtproto.Messages_ChatInviteJoinResult, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.joinChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsJoinChannel7F6A1E22(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.joinChannel - reply: {%s}", r)
	return r, nil
}

func (s *Service) ChannelsDeleteChannel(ctx context.Context, request *mtproto.TLChannelsDeleteChannel) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.deleteChannel - metadata: {%s}, request: {%s}", c.MD, request)

	r, err := c.ChannelsDeleteChannel(request)
	if err != nil {
		return nil, err
	}

	c.Logger.Debugf("channels.deleteChannel - reply: {%s}", r)
	return r, nil
}
