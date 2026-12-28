package updates

import "github.com/teamgram/proto/mtproto"

const (
	Predicate_channelDifferenceEmpty   = "channelDifferenceEmpty"
	Predicate_channelDifferenceSlice   = "channelDifferenceSlice"
	Predicate_channelDifferenceTooLong = "channelDifferenceTooLong"
)

func makeChannelDifference(predicate string, final bool, pts int32, newMessages []*mtproto.Message, otherUpdates []*mtproto.Update) *ChannelDifference {
	if predicate == "" {
		predicate = Predicate_channelDifference
	}
	return &ChannelDifference{
		PredicateName: predicate,
		Constructor:   TLConstructor_CRC32_channelDifference,
		Final:         final,
		Pts:           pts,
		NewMessages:   newMessages,
		OtherUpdates:  otherUpdates,
	}
}

func MakeChannelDifferenceEmpty(pts int32) *ChannelDifference {
	return makeChannelDifference(Predicate_channelDifferenceEmpty, true, pts, nil, nil)
}

func MakeChannelDifference(pts int32, newMessages []*mtproto.Message, otherUpdates []*mtproto.Update) *ChannelDifference {
	return makeChannelDifference(Predicate_channelDifference, true, pts, newMessages, otherUpdates)
}

func MakeChannelDifferenceSlice(pts int32, newMessages []*mtproto.Message, otherUpdates []*mtproto.Update) *ChannelDifference {
	return makeChannelDifference(Predicate_channelDifferenceSlice, false, pts, newMessages, otherUpdates)
}

func MakeChannelDifferenceTooLong(pts int32) *ChannelDifference {
	return makeChannelDifference(Predicate_channelDifferenceTooLong, true, pts, nil, nil)
}
