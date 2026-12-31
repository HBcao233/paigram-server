// Copyright 2026 Paigram Authors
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
// Author: HBcao (hbcaoqaq@outlook.com)
//

package core

import (
	"context"
	"errors"
	"testing"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/proto/mtproto/rpc/metadata"
	channelpb "github.com/teamgram/teamgram-server/app/service/biz/channel/channel"
	channel_client "github.com/teamgram/teamgram-server/app/service/biz/channel/client"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
	chat_client "github.com/teamgram/teamgram-server/app/service/biz/chat/client"
	status_client "github.com/teamgram/teamgram-server/app/service/status/client"
	statuspb "github.com/teamgram/teamgram-server/app/service/status/status"

	"github.com/teamgram/teamgram-server/app/bff/dialogs/internal/dao"
	"github.com/teamgram/teamgram-server/app/bff/dialogs/internal/svc"
)

type fakeStatusClient struct {
	status_client.StatusClient
	getChannelOnlineUsersFn func(ctx context.Context, in *statuspb.TLStatusGetChannelOnlineUsers) (*statuspb.Vector_Long, error)
	getUsersSessionsFn      func(ctx context.Context, in *statuspb.TLStatusGetUsersOnlineSessionsList) (*statuspb.Vector_UserSessionEntryList, error)
	getUserSessionsFn       func(ctx context.Context, in *statuspb.TLStatusGetUserOnlineSessions) (*statuspb.UserSessionEntryList, error)
}

func (f *fakeStatusClient) StatusGetChannelOnlineUsers(ctx context.Context, in *statuspb.TLStatusGetChannelOnlineUsers) (*statuspb.Vector_Long, error) {
	return f.getChannelOnlineUsersFn(ctx, in)
}

func (f *fakeStatusClient) StatusGetUsersOnlineSessionsList(ctx context.Context, in *statuspb.TLStatusGetUsersOnlineSessionsList) (*statuspb.Vector_UserSessionEntryList, error) {
	return f.getUsersSessionsFn(ctx, in)
}

func (f *fakeStatusClient) StatusGetUserOnlineSessions(ctx context.Context, in *statuspb.TLStatusGetUserOnlineSessions) (*statuspb.UserSessionEntryList, error) {
	return f.getUserSessionsFn(ctx, in)
}

type fakeChannelClient struct {
	channel_client.ChannelClient
	getParticipantsFn func(ctx context.Context, in *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error)
}

func (f *fakeChannelClient) ChannelGetParticipants(ctx context.Context, in *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error) {
	return f.getParticipantsFn(ctx, in)
}

type fakeChatClient struct {
	chat_client.ChatClient
	getParticipantIdListFn func(ctx context.Context, in *chatpb.TLChatGetChatParticipantIdList) (*chatpb.Vector_Long, error)
}

func (f *fakeChatClient) ChatGetChatParticipantIdList(ctx context.Context, in *chatpb.TLChatGetChatParticipantIdList) (*chatpb.Vector_Long, error) {
	return f.getParticipantIdListFn(ctx, in)
}

func newOnlinesTestCore(status status_client.StatusClient, channel channel_client.ChannelClient) *DialogsCore {
	c := New(context.Background(), &svc.ServiceContext{
		Dao: &dao.Dao{
			StatusClient:  status,
			ChannelClient: channel,
		},
	})
	c.MD = &metadata.RpcMetadata{UserId: 1000}
	return c
}

func newOnlinesTestCoreWithChat(status status_client.StatusClient, chat chat_client.ChatClient) *DialogsCore {
	c := New(context.Background(), &svc.ServiceContext{
		Dao: &dao.Dao{
			StatusClient: status,
			ChatClient:   chat,
		},
	})
	c.MD = &metadata.RpcMetadata{UserId: 1000}
	return c
}

func inputPeerChannelResult(channelId int64) *mtproto.InputPeer {
	return mtproto.MakeTLInputPeerChannel(&mtproto.InputPeer{ChannelId: channelId}).To_InputPeer()
}

func TestMessagesGetOnlines_InvalidPeer(t *testing.T) {
	c := newOnlinesTestCore(nil, nil)

	tests := []struct {
		name string
		peer *mtproto.InputPeer
	}{
		{"nil peer", nil},
		{"empty peer", mtproto.MakeTLInputPeerEmpty(nil).To_InputPeer()},
		{"zero user", mtproto.MakeTLInputPeerUser(&mtproto.InputPeer{UserId: 0}).To_InputPeer()},
		{"zero chat", mtproto.MakeTLInputPeerChat(&mtproto.InputPeer{ChatId: 0}).To_InputPeer()},
		{"zero channel", inputPeerChannelResult(0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := c.MessagesGetOnlines(&mtproto.TLMessagesGetOnlines{Peer: tt.peer})
			if err != mtproto.ErrPeerIdInvalid {
				t.Fatalf("expected ErrPeerIdInvalid, got %v", err)
			}
		})
	}
}

func TestMessagesGetOnlines_ChannelUsesStatus(t *testing.T) {
	status := &fakeStatusClient{
		getChannelOnlineUsersFn: func(ctx context.Context, in *statuspb.TLStatusGetChannelOnlineUsers) (*statuspb.Vector_Long, error) {
			if in.GetChannelId() != 10 {
				t.Fatalf("unexpected channel id: %d", in.GetChannelId())
			}
			return &statuspb.Vector_Long{Datas: []int64{1, 2, 2, 0}}, nil
		},
	}
	c := newOnlinesTestCore(status, nil)

	r, err := c.MessagesGetOnlines(&mtproto.TLMessagesGetOnlines{
		Peer: inputPeerChannelResult(10),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.GetOnlines() != 2 {
		t.Fatalf("unexpected onlines: %d", r.GetOnlines())
	}
}

func TestMessagesGetOnlines_ChannelFallbackParticipants(t *testing.T) {
	statusErr := errors.New("method not implemented")
	status := &fakeStatusClient{
		getChannelOnlineUsersFn: func(ctx context.Context, in *statuspb.TLStatusGetChannelOnlineUsers) (*statuspb.Vector_Long, error) {
			return nil, statusErr
		},
		getUsersSessionsFn: func(ctx context.Context, in *statuspb.TLStatusGetUsersOnlineSessionsList) (*statuspb.Vector_UserSessionEntryList, error) {
			return &statuspb.Vector_UserSessionEntryList{
				Datas: []*statuspb.UserSessionEntryList{
					{UserId: 1, UserSessions: []*statuspb.SessionEntry{{AuthKeyId: 1}}},
					{UserId: 2, UserSessions: nil},
					{UserId: 3, UserSessions: []*statuspb.SessionEntry{{AuthKeyId: 2}}},
				},
			}, nil
		},
	}
	channel := &fakeChannelClient{
		getParticipantsFn: func(ctx context.Context, in *channelpb.TLChannelGetParticipants) (*channelpb.ChannelParticipants, error) {
			if in.GetChannelId() != 10 || in.GetSelfUserId() != 1000 {
				t.Fatalf("unexpected request: %+v", in)
			}
			return &channelpb.ChannelParticipants{
				Count: 3,
				Participants: []*mtproto.ChannelParticipant{
					{UserId: 1},
					{UserId: 2},
					{UserId: 3},
				},
			}, nil
		},
	}
	c := newOnlinesTestCore(status, channel)

	r, err := c.MessagesGetOnlines(&mtproto.TLMessagesGetOnlines{
		Peer: inputPeerChannelResult(10),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.GetOnlines() != 2 {
		t.Fatalf("unexpected onlines: %d", r.GetOnlines())
	}
}

func TestMessagesGetOnlines_ChatOnlineParticipants(t *testing.T) {
	status := &fakeStatusClient{
		getUsersSessionsFn: func(ctx context.Context, in *statuspb.TLStatusGetUsersOnlineSessionsList) (*statuspb.Vector_UserSessionEntryList, error) {
			return &statuspb.Vector_UserSessionEntryList{
				Datas: []*statuspb.UserSessionEntryList{
					{UserId: 20, UserSessions: []*statuspb.SessionEntry{{AuthKeyId: 1}}},
					{UserId: 21},
				},
			}, nil
		},
	}
	chat := &fakeChatClient{
		getParticipantIdListFn: func(ctx context.Context, in *chatpb.TLChatGetChatParticipantIdList) (*chatpb.Vector_Long, error) {
			if in.GetChatId() != 30 {
				t.Fatalf("unexpected chat id: %d", in.GetChatId())
			}
			return &chatpb.Vector_Long{Datas: []int64{20, 21, 20}}, nil
		},
	}
	c := newOnlinesTestCoreWithChat(status, chat)

	r, err := c.MessagesGetOnlines(&mtproto.TLMessagesGetOnlines{
		Peer: mtproto.MakeTLInputPeerChat(&mtproto.InputPeer{ChatId: 30}).To_InputPeer(),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.GetOnlines() != 1 {
		t.Fatalf("unexpected onlines: %d", r.GetOnlines())
	}
}

func TestMessagesGetOnlines_UserAndChat(t *testing.T) {
	status := &fakeStatusClient{
		getUserSessionsFn: func(ctx context.Context, in *statuspb.TLStatusGetUserOnlineSessions) (*statuspb.UserSessionEntryList, error) {
			if in.GetUserId() == 20 {
				return &statuspb.UserSessionEntryList{
					UserId:       20,
					UserSessions: []*statuspb.SessionEntry{{AuthKeyId: 1}},
				}, nil
			}
			return &statuspb.UserSessionEntryList{UserId: in.GetUserId()}, nil
		},
	}
	c := newOnlinesTestCore(status, nil)

	r, err := c.MessagesGetOnlines(&mtproto.TLMessagesGetOnlines{
		Peer: mtproto.MakeTLInputPeerUser(&mtproto.InputPeer{UserId: 20}).To_InputPeer(),
	})
	if err != nil || r.GetOnlines() != 1 {
		t.Fatalf("user peer result = %v, err = %v", r, err)
	}

	r, err = c.MessagesGetOnlines(&mtproto.TLMessagesGetOnlines{
		Peer: mtproto.MakeTLInputPeerSelf(nil).To_InputPeer(),
	})
	if err != nil || r.GetOnlines() != 0 {
		t.Fatalf("self peer result = %v, err = %v", r, err)
	}

	r, err = c.MessagesGetOnlines(&mtproto.TLMessagesGetOnlines{
		Peer: mtproto.MakeTLInputPeerChat(&mtproto.InputPeer{ChatId: 30}).To_InputPeer(),
	})
	if err != nil || r.GetOnlines() != 0 {
		t.Fatalf("chat peer result = %v, err = %v", r, err)
	}
}
