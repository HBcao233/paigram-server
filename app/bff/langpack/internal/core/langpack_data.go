package core

import (
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/bff/langpack/internal/dao"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func buildLangPackLanguage(row dao.LangPackPackDO) *mtproto.LangPackLanguage {
	var baseLangCode *wrapperspb.StringValue
	if row.BaseLangCode != "" {
		baseLangCode = wrapperspb.String(row.BaseLangCode)
	}

	return mtproto.MakeTLLangPackLanguage(&mtproto.LangPackLanguage{
		Official:        row.Official,
		Rtl:             row.Rtl,
		Beta:            row.Beta,
		Name:            row.Name,
		NativeName:      row.NativeName,
		LangCode:        row.LangCode,
		BaseLangCode:    baseLangCode,
		PluralCode:      row.PluralCode,
		StringsCount:    row.StringsCount,
		TranslatedCount: row.TranslatedCount,
		TranslationsUrl: row.TranslationsUrl,
	}).To_LangPackLanguage()
}
