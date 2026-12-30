package core

import (
	"testing"

	"github.com/teamgram/teamgram-server/app/bff/langpack/internal/dao"
)

func TestBuildLangPackDifference(t *testing.T) {
	rows := []dao.LangPackStringDO{
		{
			StringKey:  "AIAutoRewriteOffHint",
			StringType: dao.LangPackStringTypeString,
			Value:      "**自动改写已关闭**\n点击并按住即可开启。",
		},
		{
			StringKey:  "messages",
			StringType: dao.LangPackStringTypePluralized,
			OtherValue: "%1$d 条消息",
		},
		{
			StringKey:  "deleted_key",
			StringType: dao.LangPackStringTypeDeleted,
		},
	}

	diff := buildLangPackDifference("zh-hans", 63674536, rows)
	if diff.GetLangCode() != "zh-hans" {
		t.Fatalf("unexpected lang_code: %q", diff.GetLangCode())
	}
	if diff.GetVersion() != 63674536 {
		t.Fatalf("unexpected version: %d", diff.GetVersion())
	}
	if len(diff.GetStrings()) != 3 {
		t.Fatalf("unexpected strings count: %d", len(diff.GetStrings()))
	}
	if diff.GetStrings()[0].GetValue() != "**自动改写已关闭**\n点击并按住即可开启。" {
		t.Fatalf("unexpected first value: %q", diff.GetStrings()[0].GetValue())
	}
	if diff.GetStrings()[1].GetOtherValue() != "%1$d 条消息" {
		t.Fatalf("unexpected pluralized value: %q", diff.GetStrings()[1].GetOtherValue())
	}
}
