package dao

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
)

type fakeQuerier struct {
	rowFn  func(ctx context.Context, v interface{}, query string, args ...interface{}) error
	rowsFn func(ctx context.Context, v interface{}, query string, args ...interface{}) error

	lastQuery string
	lastArgs  []interface{}
}

func (f *fakeQuerier) QueryRowPartial(ctx context.Context, v interface{}, query string, args ...interface{}) error {
	f.lastQuery = query
	f.lastArgs = args
	if f.rowFn != nil {
		return f.rowFn(ctx, v, query, args...)
	}
	return nil
}

func (f *fakeQuerier) QueryRowsPartial(ctx context.Context, v interface{}, query string, args ...interface{}) error {
	f.lastQuery = query
	f.lastArgs = args
	if f.rowsFn != nil {
		return f.rowsFn(ctx, v, query, args...)
	}
	return nil
}

func TestHasLangPack(t *testing.T) {
	q := &fakeQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return nil
		},
	}
	d := &Dao{querier: q}

	exists, err := d.HasLangPack(context.Background(), "android")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exists {
		t.Fatal("expected pack to exist")
	}
	wantQuery := "select lang_pack from langpack_packs where lang_pack = ? limit 1"
	if q.lastQuery != wantQuery {
		t.Fatalf("unexpected query:\n got: %s\nwant: %s", q.lastQuery, wantQuery)
	}
	if len(q.lastArgs) != 1 || q.lastArgs[0] != "android" {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
}

func TestHasLangPackNotFound(t *testing.T) {
	q := &fakeQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return sqlx.ErrNotFound
		},
	}
	d := &Dao{querier: q}

	exists, err := d.HasLangPack(context.Background(), "android")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exists {
		t.Fatal("expected pack not to exist")
	}
}

func TestHasLangPackError(t *testing.T) {
	wantErr := errors.New("db error")
	q := &fakeQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return wantErr
		},
	}
	d := &Dao{querier: q}

	exists, err := d.HasLangPack(context.Background(), "android")
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if exists {
		t.Fatal("expected pack not to exist on error")
	}
}

func TestGetLangPackPack(t *testing.T) {
	q := &fakeQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			do, ok := v.(*LangPackPackDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*do = LangPackPackDO{
				LangPack:        "android",
				LangCode:        "zh-hans",
				Official:        true,
				Rtl:             false,
				Beta:            false,
				Name:            "Chinese (Simplified)",
				NativeName:      "简体中文",
				BaseLangCode:    "",
				PluralCode:      "zh",
				StringsCount:    12404,
				TranslatedCount: 12382,
				TranslationsUrl: "https://translations.telegram.org/zh-hans/",
				Version:         63674536,
			}
			return nil
		},
	}
	d := &Dao{querier: q}

	row, err := d.GetLangPackPack(context.Background(), "android", "zh-hans")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if row == nil {
		t.Fatal("expected row")
	}
	if row.LangPack != "android" || row.LangCode != "zh-hans" || row.Version != 63674536 {
		t.Fatalf("unexpected row: %+v", row)
	}
	if !row.Official || row.PluralCode != "zh" {
		t.Fatalf("unexpected row fields: %+v", row)
	}
	if len(q.lastArgs) != 2 || q.lastArgs[0] != "android" || q.lastArgs[1] != "zh-hans" {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
	wantQuery := "select lang_pack, lang_code, official, rtl, beta, name, native_name, base_lang_code, plural_code, strings_count, translated_count, translations_url, version from langpack_packs where lang_pack = ? and lang_code = ? limit 1"
	if q.lastQuery != wantQuery {
		t.Fatalf("unexpected query:\n got: %s\nwant: %s", q.lastQuery, wantQuery)
	}
}

func TestGetLangPackPackNotFound(t *testing.T) {
	q := &fakeQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return sqlx.ErrNotFound
		},
	}
	d := &Dao{querier: q}

	row, err := d.GetLangPackPack(context.Background(), "android", "unknown")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if row != nil {
		t.Fatalf("expected nil row, got %+v", row)
	}
}

func TestGetLangPackPackError(t *testing.T) {
	wantErr := errors.New("db error")
	q := &fakeQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return wantErr
		},
	}
	d := &Dao{querier: q}

	row, err := d.GetLangPackPack(context.Background(), "android", "en")
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if row != nil {
		t.Fatalf("expected nil row, got %+v", row)
	}
}

func TestGetLangPackLanguages(t *testing.T) {
	q := &fakeQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			rows, ok := v.(*[]LangPackPackDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*rows = []LangPackPackDO{
				{LangPack: "android", LangCode: "en", Name: "English", Version: 63710533},
				{LangPack: "android", LangCode: "zh-hans", Name: "Chinese (Simplified)", Version: 63674536},
			}
			return nil
		},
	}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackLanguages(context.Background(), "android")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 2 || rows[0].LangCode != "en" || rows[1].LangCode != "zh-hans" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if len(q.lastArgs) != 1 || q.lastArgs[0] != "android" {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
	wantQuery := "select lang_pack, lang_code, official, rtl, beta, name, native_name, base_lang_code, plural_code, strings_count, translated_count, translations_url, version from langpack_packs where lang_pack = ? order by id asc"
	if q.lastQuery != wantQuery {
		t.Fatalf("unexpected query:\n got: %s\nwant: %s", q.lastQuery, wantQuery)
	}
}

func TestGetLangPackStrings(t *testing.T) {
	q := &fakeQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			rows, ok := v.(*[]LangPackStringDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*rows = []LangPackStringDO{
				{
					LangPack:   "android",
					LangCode:   "zh-hans",
					StringKey:  "PlainKey",
					StringType: LangPackStringTypeString,
					Value:      "plain value",
					ZeroValue:  sql.NullString{},
					OneValue:   sql.NullString{},
					TwoValue:   sql.NullString{},
					FewValue:   sql.NullString{},
					ManyValue:  sql.NullString{},
					OtherValue: "",
				},
				{
					LangPack:   "android",
					LangCode:   "zh-hans",
					StringKey:  "PluralKey",
					StringType: LangPackStringTypePluralized,
					Value:      "",
					ZeroValue:  sql.NullString{String: "zero", Valid: true},
					OneValue:   sql.NullString{String: "", Valid: true},
					TwoValue:   sql.NullString{},
					FewValue:   sql.NullString{},
					ManyValue:  sql.NullString{String: "many", Valid: true},
					OtherValue: "%1$d 条消息",
				},
			}
			return nil
		},
	}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackStrings(context.Background(), "android", "zh-hans")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("unexpected rows count: %d", len(rows))
	}
	if rows[0].StringKey != "PlainKey" || rows[0].StringType != LangPackStringTypeString {
		t.Fatalf("unexpected first row: %+v", rows[0])
	}
	if rows[0].ZeroValue.Valid {
		t.Fatalf("expected NULL zero_value, got %+v", rows[0].ZeroValue)
	}
	if !rows[1].ZeroValue.Valid || rows[1].ZeroValue.String != "zero" {
		t.Fatalf("unexpected zero_value: %+v", rows[1].ZeroValue)
	}
	if !rows[1].OneValue.Valid || rows[1].OneValue.String != "" {
		t.Fatalf("unexpected one_value: %+v", rows[1].OneValue)
	}
	if rows[1].TwoValue.Valid {
		t.Fatalf("expected NULL two_value, got %+v", rows[1].TwoValue)
	}
	if !rows[1].ManyValue.Valid || rows[1].ManyValue.String != "many" {
		t.Fatalf("unexpected many_value: %+v", rows[1].ManyValue)
	}
	if len(q.lastArgs) != 2 || q.lastArgs[0] != "android" || q.lastArgs[1] != "zh-hans" {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
	wantQuery := "select lang_pack, lang_code, string_key, string_type, value, zero_value, one_value, two_value, few_value, many_value, other_value from langpack_strings where lang_pack = ? and lang_code = ? order by id asc"
	if q.lastQuery != wantQuery {
		t.Fatalf("unexpected query:\n got: %s\nwant: %s", q.lastQuery, wantQuery)
	}
}

func TestGetLangPackStringsByKeys(t *testing.T) {
	q := &fakeQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			rows, ok := v.(*[]LangPackStringDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*rows = []LangPackStringDO{
				{
					LangPack:   "android",
					LangCode:   "zh-hans",
					StringKey:  "KeyA",
					StringType: LangPackStringTypeString,
					Value:      "value a",
				},
				{
					LangPack:   "android",
					LangCode:   "zh-hans",
					StringKey:  "KeyB",
					StringType: LangPackStringTypeString,
					Value:      "value b",
				},
			}
			return nil
		},
	}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackStringsByKeys(context.Background(), "android", "zh-hans", []string{"KeyA", "KeyB"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 2 || rows[0].StringKey != "KeyA" || rows[1].StringKey != "KeyB" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if len(q.lastArgs) != 4 || q.lastArgs[0] != "android" || q.lastArgs[1] != "zh-hans" ||
		q.lastArgs[2] != "KeyA" || q.lastArgs[3] != "KeyB" {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
	wantQuery := "select lang_pack, lang_code, string_key, string_type, value, zero_value, one_value, two_value, few_value, many_value, other_value from langpack_strings where lang_pack = ? and lang_code = ? and string_key in (?,?) order by id asc"
	if q.lastQuery != wantQuery {
		t.Fatalf("unexpected query:\n got: %s\nwant: %s", q.lastQuery, wantQuery)
	}
}

func TestGetLangPackStringsByKeysEmpty(t *testing.T) {
	q := &fakeQuerier{}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackStringsByKeys(context.Background(), "android", "zh-hans", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("expected no rows, got %+v", rows)
	}
	if q.lastQuery != "" {
		t.Fatalf("expected no query, got %q", q.lastQuery)
	}
}

func TestGetLangPackStringsByKeysError(t *testing.T) {
	wantErr := errors.New("db error")
	q := &fakeQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return wantErr
		},
	}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackStringsByKeys(context.Background(), "android", "zh-hans", []string{"KeyA"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if rows != nil {
		t.Fatalf("expected nil rows, got %+v", rows)
	}
}

func TestGetLangPackStringsByVersion(t *testing.T) {
	q := &fakeQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			rows, ok := v.(*[]LangPackStringDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*rows = []LangPackStringDO{
				{
					LangPack:   "android",
					LangCode:   "zh-hans",
					StringKey:  "ChangedKey",
					StringType: LangPackStringTypeString,
					Value:      "changed value",
				},
			}
			return nil
		},
	}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackStringsByVersion(context.Background(), "android", "zh-hans", 63674536)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 1 || rows[0].StringKey != "ChangedKey" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if len(q.lastArgs) != 3 || q.lastArgs[0] != "android" || q.lastArgs[1] != "zh-hans" || q.lastArgs[2] != int32(63674536) {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
	wantQuery := "select lang_pack, lang_code, string_key, string_type, value, zero_value, one_value, two_value, few_value, many_value, other_value from langpack_strings where lang_pack = ? and lang_code = ? and version > ? order by id asc"
	if q.lastQuery != wantQuery {
		t.Fatalf("unexpected query:\n got: %s\nwant: %s", q.lastQuery, wantQuery)
	}
}

func TestGetLangPackStringsByVersionError(t *testing.T) {
	wantErr := errors.New("db error")
	q := &fakeQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return wantErr
		},
	}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackStringsByVersion(context.Background(), "android", "zh-hans", 0)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if rows != nil {
		t.Fatalf("expected nil rows, got %+v", rows)
	}
}

func TestGetLangPackStringsError(t *testing.T) {
	wantErr := errors.New("db error")
	q := &fakeQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return wantErr
		},
	}
	d := &Dao{querier: q}

	rows, err := d.GetLangPackStrings(context.Background(), "android", "en")
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if rows != nil {
		t.Fatalf("expected nil rows, got %+v", rows)
	}
}
