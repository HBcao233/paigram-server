package core

import (
	"database/sql"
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
			ZeroValue:  sql.NullString{String: "没有消息", Valid: true},
			OneValue:   sql.NullString{String: "", Valid: true},
			TwoValue:   sql.NullString{},
			FewValue:   sql.NullString{},
			ManyValue:  sql.NullString{String: "%1$d 条消息", Valid: true},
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
	if got := diff.GetStrings()[1].GetZeroValue(); got == nil || got.GetValue() != "没有消息" {
		t.Fatalf("unexpected pluralized zero value: %v", got)
	}
	if got := diff.GetStrings()[1].GetOneValue(); got == nil || got.GetValue() != "" {
		t.Fatalf("unexpected pluralized one value: %v", got)
	}
	if got := diff.GetStrings()[1].GetTwoValue(); got != nil {
		t.Fatalf("expected nil pluralized two value, got %v", got)
	}
	if got := diff.GetStrings()[1].GetFewValue(); got != nil {
		t.Fatalf("expected nil pluralized few value, got %v", got)
	}
	if got := diff.GetStrings()[1].GetManyValue(); got == nil || got.GetValue() != "%1$d 条消息" {
		t.Fatalf("unexpected pluralized many value: %v", got)
	}
	if diff.GetStrings()[1].GetOtherValue() != "%1$d 条消息" {
		t.Fatalf("unexpected pluralized value: %q", diff.GetStrings()[1].GetOtherValue())
	}
	if diff.GetStrings()[2].GetKey() != "deleted_key" {
		t.Fatalf("unexpected deleted key: %q", diff.GetStrings()[2].GetKey())
	}
}

func TestBuildLangPackDifferenceFromVersion(t *testing.T) {
	diff := buildLangPackDifferenceFromVersion("zh-hans", 63674536, 63710533, []dao.LangPackStringDO{
		{
			StringKey:  "ChangedKey",
			StringType: dao.LangPackStringTypeString,
			Value:      "changed value",
		},
	})
	if diff.GetLangCode() != "zh-hans" {
		t.Fatalf("unexpected lang_code: %q", diff.GetLangCode())
	}
	if diff.GetFromVersion() != 63674536 {
		t.Fatalf("unexpected from_version: %d", diff.GetFromVersion())
	}
	if diff.GetVersion() != 63710533 {
		t.Fatalf("unexpected version: %d", diff.GetVersion())
	}
	if len(diff.GetStrings()) != 1 || diff.GetStrings()[0].GetKey() != "ChangedKey" {
		t.Fatalf("unexpected strings: %+v", diff.GetStrings())
	}
}

func TestOptionalLangPackString(t *testing.T) {
	if got := optionalLangPackString(sql.NullString{}); got != nil {
		t.Fatalf("expected nil for NULL value, got %v", got)
	}
	if got := optionalLangPackString(sql.NullString{String: "", Valid: true}); got == nil || got.GetValue() != "" {
		t.Fatalf("expected empty string wrapper for non-NULL empty value, got %v", got)
	}
	if got := optionalLangPackString(sql.NullString{String: "value", Valid: true}); got == nil || got.GetValue() != "value" {
		t.Fatalf("expected value wrapper, got %v", got)
	}
}
