package core

import (
	"database/sql"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/bff/langpack/internal/dao"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func buildLangPackDifference(langCode string, version int32, rows []dao.LangPackStringDO) *mtproto.LangPackDifference {
	return buildLangPackDifferenceFromVersion(langCode, 0, version, rows)
}

func buildLangPackDifferenceFromVersion(langCode string, fromVersion, version int32, rows []dao.LangPackStringDO) *mtproto.LangPackDifference {
	return mtproto.MakeTLLangPackDifference(&mtproto.LangPackDifference{
		LangCode:    langCode,
		FromVersion: fromVersion,
		Version:     version,
		Strings:     buildLangPackStrings(rows),
	}).To_LangPackDifference()
}

func buildLangPackStrings(rows []dao.LangPackStringDO) []*mtproto.LangPackString {
	stringsList := make([]*mtproto.LangPackString, 0, len(rows))
	for _, row := range rows {
		stringsList = append(stringsList, buildLangPackString(row))
	}
	return stringsList
}

func buildLangPackString(row dao.LangPackStringDO) *mtproto.LangPackString {
	switch row.StringType {
	case dao.LangPackStringTypePluralized:
		return mtproto.MakeTLLangPackStringPluralized(&mtproto.LangPackString{
			Key:        row.StringKey,
			ZeroValue:  optionalLangPackString(row.ZeroValue),
			OneValue:   optionalLangPackString(row.OneValue),
			TwoValue:   optionalLangPackString(row.TwoValue),
			FewValue:   optionalLangPackString(row.FewValue),
			ManyValue:  optionalLangPackString(row.ManyValue),
			OtherValue: row.OtherValue,
		}).To_LangPackString()
	case dao.LangPackStringTypeDeleted:
		return mtproto.MakeTLLangPackStringDeleted(&mtproto.LangPackString{
			Key: row.StringKey,
		}).To_LangPackString()
	default:
		return mtproto.MakeTLLangPackString(&mtproto.LangPackString{
			Key:   row.StringKey,
			Value: row.Value,
		}).To_LangPackString()
	}
}

func optionalLangPackString(v sql.NullString) *wrapperspb.StringValue {
	if !v.Valid {
		return nil
	}
	return wrapperspb.String(v.String)
}
