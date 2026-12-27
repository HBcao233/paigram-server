// Copyright (c) 2026-present, Teamgram Authors.
// All rights reserved.
//
// Author: teamgramio (teamgram.io@gmail.com)

package channel

import (
	"strings"
	"time"

	"github.com/teamgram/marmota/pkg/random2"
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/pkg/env2"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (m *MutableChannel) Id() int64 {
	if m == nil || m.Channel == nil {
		return 0
	}
	return m.Channel.GetId()
}

func (m *MutableChannel) Title() string {
	if m == nil || m.Channel == nil {
		return ""
	}
	return m.Channel.GetTitle()
}

func (m *MutableChannel) About() string {
	if m == nil || m.ChannelFull == nil {
		return ""
	}
	return m.ChannelFull.GetAbout()
}

func (m *MutableChannel) Megagroup() bool {
	if m == nil || m.Channel == nil {
		return false
	}
	return m.Channel.GetMegagroup()
}

func (m *MutableChannel) Broadcast() bool {
	if m == nil || m.Channel == nil {
		return false
	}
	return m.Channel.GetBroadcast()
}

func (m *MutableChannel) Deactivated() bool {
	if m == nil || m.Channel == nil {
		return false
	}
	return m.Channel.GetDeactivated()
}

func (m *MutableChannel) HiddenPrehistory() bool {
	if m == nil || m.ChannelFull == nil {
		return false
	}
	return m.ChannelFull.GetHiddenPrehistory()
}

func (m *MutableChannel) MigratedFromChatId() int64 {
	if m == nil || m.ChannelFull == nil {
		return 0
	}
	return m.ChannelFull.GetMigratedFromChatId().GetValue()
}

func (m *MutableChannel) MigratedFromMaxId() int32 {
	if m == nil || m.ChannelFull == nil {
		return 0
	}
	return m.ChannelFull.GetMigratedFromMaxId().GetValue()
}

func (m *MutableChannel) Pts() int32 {
	if m == nil || m.ChannelFull == nil {
		return 0
	}
	return m.ChannelFull.GetPts()
}

func (m *MutableChannel) DefaultBannedRights() *mtproto.ChatBannedRights {
	if m == nil || m.Channel == nil {
		return nil
	}
	return m.Channel.GetDefaultBannedRights()
}

func (m *MutableChannel) ChannelParticipantsIDs() []int64 {
	if m == nil {
		return nil
	}
	ids := make([]int64, 0, len(m.ChannelParticipants))
	for _, p := range m.ChannelParticipants {
		if userId := ChannelParticipantUserId(p); userId != 0 {
			ids = append(ids, userId)
		}
	}
	return ids
}

func (m *MutableChannel) GetChannelParticipant(userId int64) (*mtproto.ChannelParticipant, bool) {
	if m == nil {
		return nil, false
	}
	for _, p := range m.ChannelParticipants {
		if ChannelParticipantUserId(p) == userId {
			return p, true
		}
	}
	return nil, false
}

const (
	// ChannelParticipantFilterLeft 用于按“已离开/被踢出但未被封禁”过滤参与者。
	// 0/Creator/Admin/Banned 与 mtproto.ChatMember* 常量保持一致。
	ChannelParticipantFilterLeft   int32 = 3
	ChannelParticipantFilterAdmins int32 = 5
	ChannelParticipantFilterBots   int32 = 6
)

func ChannelParticipantUserId(p *mtproto.ChannelParticipant) int64 {
	if p == nil {
		return 0
	}
	if p.GetUserId() != 0 {
		return p.GetUserId()
	}
	if p.GetPeer() != nil {
		return p.GetPeer().GetUserId()
	}
	return 0
}

func (m *MutableChannel) IsCreator(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	return p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator
}

func (m *MutableChannel) IsAdmin(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	return p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator ||
		p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin
}

func (m *MutableChannel) IsParticipant(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	switch p.GetPredicateName() {
	case mtproto.Predicate_channelParticipantLeft:
		return false
	case mtproto.Predicate_channelParticipantBanned:
		// left=false 表示仍留在频道但被限制（禁言、禁止邀请等）。
		return !p.GetLeft()
	default:
		return true
	}
}

func (m *MutableChannel) IsBanned(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	return p.GetPredicateName() == mtproto.Predicate_channelParticipantBanned && p.GetLeft()
}

func (m *MutableChannel) IsLeft(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantLeft {
		return true
	}
	return p.GetPredicateName() == mtproto.Predicate_channelParticipantBanned && p.GetLeft()
}

func (m *MutableChannel) JoinRequest() bool {
	if m == nil || m.Channel == nil {
		return false
	}
	return m.Channel.GetJoinRequest()
}

func (m *MutableChannel) ParticipantsHidden() bool {
	if m == nil || m.ChannelFull == nil {
		return false
	}
	return m.ChannelFull.GetParticipantsHidden()
}

func (m *MutableChannel) CanChangeInfo(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return true
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin {
		return p.GetAdminRights().GetChangeInfo()
	}
	return false
}

func (m *MutableChannel) CanInvite(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return true
	}
	// 成员级限制优先于管理员/默认权限判断。
	now := int32(time.Now().Unix())
	if p.GetBannedRights() != nil && !p.GetBannedRights().CanInviteUsers(now) {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin {
		if p.GetAdminRights().GetInviteUsers() {
			return true
		}
	}
	// 广播频道的普通订阅者（或已无邀请权限的管理员）不能直接邀请用户。
	if m.Broadcast() {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipant ||
		p.GetPredicateName() == mtproto.Predicate_channelParticipantSelf {
		rights := m.DefaultBannedRights()
		if rights == nil {
			return true
		}
		return rights.CanInviteUsers(now)
	}
	return false
}

func (m *MutableChannel) CanEditHistoryVisibility(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return true
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin {
		return p.GetAdminRights().GetChangeInfo() || p.GetAdminRights().GetOther()
	}
	return false
}

func (m *MutableChannel) CanBanUsers(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return true
	}
	return p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin &&
		p.GetAdminRights().GetBanUsers()
}

func (m *MutableChannel) CanAddAdmins(userId int64) bool {
	p, ok := m.GetChannelParticipant(userId)
	if !ok {
		return false
	}
	if p.GetPredicateName() == mtproto.Predicate_channelParticipantCreator {
		return true
	}
	return p.GetPredicateName() == mtproto.Predicate_channelParticipantAdmin &&
		p.GetAdminRights().GetAddAdmins()
}

func (m *MutableChannel) ToUnsafeChannel(selfId int64) *mtproto.Chat {
	if m == nil || m.Channel == nil {
		return nil
	}

	channel := proto.Clone(m.Channel).(*mtproto.Chat)
	channel.Creator = false
	channel.Left = false
	channel.AdminRights = nil
	channel.BannedRights = nil

	if me, ok := m.GetChannelParticipant(selfId); ok {
		switch me.GetPredicateName() {
		case mtproto.Predicate_channelParticipantCreator:
			channel.Creator = true
			channel.AdminRights = me.GetAdminRights()
		case mtproto.Predicate_channelParticipantAdmin:
			channel.AdminRights = me.GetAdminRights()
		case mtproto.Predicate_channelParticipantBanned:
			channel.BannedRights = me.GetBannedRights()
			channel.Left = me.GetLeft()
		case mtproto.Predicate_channelParticipantLeft:
			channel.Left = true
		}
	} else {
		channel.Left = true
	}

	return mtproto.MakeTLChannel(channel).To_Chat()
}

func (m *MutableChannel) ToUnsafeChat(selfId int64) *mtproto.Chat {
	return m.ToUnsafeChannel(selfId)
}

func (m *MutableChannel) ToChannelFull(selfId int64) *mtproto.ChatFull {
	if m == nil {
		return nil
	}

	var full *mtproto.ChatFull
	if m.ChannelFull != nil {
		full = proto.Clone(m.ChannelFull).(*mtproto.ChatFull)
	} else {
		full = &mtproto.ChatFull{}
	}

	if m.Channel != nil {
		full.Id = m.Channel.GetId()
	}
	if full.ChatPhoto == nil {
		full.ChatPhoto = mtproto.MakeTLPhotoEmpty(nil).To_Photo()
	}
	if full.NotifySettings == nil {
		full.NotifySettings = mtproto.MakeTLPeerNotifySettings(&mtproto.PeerNotifySettings{}).To_PeerNotifySettings()
	}
	if full.ParticipantsCount == nil && m.Channel != nil {
		full.ParticipantsCount = wrapperspb.Int32(m.Channel.GetParticipantsCount_INT32())
	}
	if full.Pts == 0 && m.ChannelFull != nil {
		full.Pts = m.ChannelFull.GetPts()
	}
	if full.ParticipantsCount != nil && (!full.ParticipantsHidden || m.IsAdmin(selfId)) {
		full.CanViewParticipants = true
	}
	full.CanDeleteChannel = m.IsCreator(selfId)

	return mtproto.MakeTLChannelFull(full).To_ChatFull()
}

func GenChannelInviteHash() string {
	return random2.RandomAlphabetic(1) + random2.RandomAlphanumeric(19)
}

func GetInviteHashByLink(link string) string {
	link = strings.TrimSpace(link)
	prefixes := []string{
		"https://" + env2.TDotMe + "/+",
		"http://" + env2.TDotMe + "/+",
		"https://t.me/+",
		"http://t.me/+",
		"t.me/+",
		"+",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(link, prefix) {
			return strings.TrimPrefix(link, prefix)
		}
	}
	return link
}

func (m *Vector_MutableChannel) Length() int32 {
	if m == nil {
		return 0
	}
	return int32(len(m.Datas))
}

func (m *Vector_MutableChannel) Walk(cb func(idx int, v *MutableChannel)) {
	if m == nil || cb == nil {
		return
	}
	for i, v := range m.Datas {
		cb(i, v)
	}
}
