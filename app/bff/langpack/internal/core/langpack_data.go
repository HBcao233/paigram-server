package core

import (
	"github.com/teamgram/proto/mtproto"
)

const androidLangPack = "android"

var androidLangPackLanguages = []*mtproto.LangPackLanguage{
	mtproto.MakeTLLangPackLanguage(&mtproto.LangPackLanguage{
		Official:        true,
		Rtl:             false,
		Beta:            false,
		Name:            "English",
		NativeName:      "English",
		LangCode:        "en",
		PluralCode:      "en",
		StringsCount:    12404,
		TranslatedCount: 12404,
		TranslationsUrl: "https://translations.telegram.org/en/",
	}).To_LangPackLanguage(),
	mtproto.MakeTLLangPackLanguage(&mtproto.LangPackLanguage{
		Official:        true,
		Rtl:             false,
		Beta:            false,
		Name:            "Chinese (Simplified)",
		NativeName:      "简体中文",
		LangCode:        "zh-hans",
		PluralCode:      "zh",
		StringsCount:    12404,
		TranslatedCount: 12382,
		TranslationsUrl: "https://translations.telegram.org/zh-hans/",
	}).To_LangPackLanguage(),
}

func getAndroidLangPackLanguages(langPack string) []*mtproto.LangPackLanguage {
	if langPack != androidLangPack {
		return []*mtproto.LangPackLanguage{}
	}
	return androidLangPackLanguages
}
