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

	"github.com/teamgram/marmota/pkg/stores/sqlx"
	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/bff/langpack/internal/dao"
	"github.com/teamgram/teamgram-server/app/bff/langpack/internal/svc"
)

type handlerTestQuerier struct {
	rowFn  func(ctx context.Context, v interface{}, query string, args ...interface{}) error
	rowsFn func(ctx context.Context, v interface{}, query string, args ...interface{}) error

	lastQuery string
	lastArgs  []interface{}
}

func (f *handlerTestQuerier) QueryRowPartial(ctx context.Context, v interface{}, query string, args ...interface{}) error {
	f.lastQuery = query
	f.lastArgs = args
	if f.rowFn != nil {
		return f.rowFn(ctx, v, query, args...)
	}
	return nil
}

func (f *handlerTestQuerier) QueryRowsPartial(ctx context.Context, v interface{}, query string, args ...interface{}) error {
	f.lastQuery = query
	f.lastArgs = args
	if f.rowsFn != nil {
		return f.rowsFn(ctx, v, query, args...)
	}
	return nil
}

func newHandlerTestCore(q *handlerTestQuerier) *LangpackCore {
	return New(context.Background(), &svc.ServiceContext{
		Dao: dao.NewWithQuerier(q),
	})
}

func TestLangpackGetStringsTooManyKeys(t *testing.T) {
	c := &LangpackCore{}
	keys := make([]string, maxLangPackGetStringsKeys+1)
	for i := range keys {
		keys[i] = "Key"
	}

	_, err := c.LangpackGetStrings(&mtproto.TLLangpackGetStrings{
		LangPack: "android",
		LangCode: "zh-hans",
		Keys:     keys,
	})
	if err != ErrKeysTooMuch {
		t.Fatalf("expected ErrKeysTooMuch, got %v", err)
	}
}

func TestLangpackGetStrings(t *testing.T) {
	q := &handlerTestQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			rows, ok := v.(*[]dao.LangPackStringDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*rows = []dao.LangPackStringDO{
				{
					LangPack:   "android",
					LangCode:   "zh-hans",
					StringKey:  "KeyA",
					StringType: dao.LangPackStringTypeString,
					Value:      "value a",
				},
			}
			return nil
		},
	}
	c := newHandlerTestCore(q)

	result, err := c.LangpackGetStrings(&mtproto.TLLangpackGetStrings{
		LangPack: "android",
		LangCode: "zh-hans",
		Keys:     []string{"KeyA"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil || len(result.Datas) != 1 || result.Datas[0].GetKey() != "KeyA" || result.Datas[0].GetValue() != "value a" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(q.lastArgs) != 3 || q.lastArgs[0] != "android" || q.lastArgs[1] != "zh-hans" || q.lastArgs[2] != "KeyA" {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
}

func TestLangpackGetStringsEmptyKeys(t *testing.T) {
	q := &handlerTestQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			do, ok := v.(*dao.LangPackPackDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*do = dao.LangPackPackDO{LangPack: "android", LangCode: "zh-hans"}
			return nil
		},
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			t.Fatalf("expected no rows query, got %q", query)
			return nil
		},
	}
	c := newHandlerTestCore(q)

	result, err := c.LangpackGetStrings(&mtproto.TLLangpackGetStrings{
		LangPack: "android",
		LangCode: "zh-hans",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil || len(result.Datas) != 0 {
		t.Fatalf("expected empty result, got %+v", result)
	}
}

func TestLangpackGetStringsError(t *testing.T) {
	wantErr := errors.New("db error")
	q := &handlerTestQuerier{
		rowsFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return wantErr
		},
	}
	c := newHandlerTestCore(q)

	result, err := c.LangpackGetStrings(&mtproto.TLLangpackGetStrings{
		LangPack: "android",
		LangCode: "zh-hans",
		Keys:     []string{"KeyA"},
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if result != nil {
		t.Fatalf("expected nil result, got %+v", result)
	}
}

func TestLangpackGetDifferencePackNotFound(t *testing.T) {
	q := &handlerTestQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return sqlx.ErrNotFound
		},
	}
	c := newHandlerTestCore(q)

	diff, err := c.LangpackGetDifference(&mtproto.TLLangpackGetDifference{
		LangPack:    "android",
		LangCode:    "zh-hans",
		FromVersion: 10,
	})
	if err != mtproto.ErrLangPackInvalid {
		t.Fatalf("expected ErrLangPackInvalid, got %v (diff=%+v)", err, diff)
	}
}

func TestLangpackGetDifferenceLangCodeNotSupported(t *testing.T) {
	q := &handlerTestQuerier{}
	q.rowFn = func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
		if _, ok := v.(*dao.LangPackPackDO); ok {
			return sqlx.ErrNotFound
		}
		return nil
	}
	c := newHandlerTestCore(q)

	diff, err := c.LangpackGetDifference(&mtproto.TLLangpackGetDifference{
		LangPack:    "android",
		LangCode:    "zh-hans",
		FromVersion: 10,
	})
	if err != mtproto.ErrLangCodeNotSupported {
		t.Fatalf("expected ErrLangCodeNotSupported, got %v (diff=%+v)", err, diff)
	}
}

func TestLangpackGetDifferenceUpToDate(t *testing.T) {
	q := &handlerTestQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			do, ok := v.(*dao.LangPackPackDO)
			if !ok {
				t.Fatalf("unexpected dest type: %T", v)
			}
			*do = dao.LangPackPackDO{
				LangPack: "android",
				LangCode: "zh-hans",
				Version:  100,
			}
			return nil
		},
	}
	c := newHandlerTestCore(q)

	diff, err := c.LangpackGetDifference(&mtproto.TLLangpackGetDifference{
		LangPack:    "android",
		LangCode:    "zh-hans",
		FromVersion: 100,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diff.GetFromVersion() != 100 || diff.GetVersion() != 100 || len(diff.GetStrings()) != 0 {
		t.Fatalf("unexpected diff: %+v", diff)
	}
	if q.lastQuery != "select lang_pack, lang_code, official, rtl, beta, name, native_name, base_lang_code, plural_code, strings_count, translated_count, translations_url, version from langpack_packs where lang_pack = ? and lang_code = ? limit 1" {
		t.Fatalf("unexpected query: %q", q.lastQuery)
	}
}

func TestLangpackGetDifferenceReturnsChangedStrings(t *testing.T) {
	q := &handlerTestQuerier{}
	q.rowFn = func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
		do, ok := v.(*dao.LangPackPackDO)
		if !ok {
			t.Fatalf("unexpected dest type: %T", v)
		}
		*do = dao.LangPackPackDO{
			LangPack: "android",
			LangCode: "zh-hans",
			Version:  200,
		}
		return nil
	}
	q.rowsFn = func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
		rows, ok := v.(*[]dao.LangPackStringDO)
		if !ok {
			t.Fatalf("unexpected dest type: %T", v)
		}
		*rows = []dao.LangPackStringDO{
			{
				StringKey:  "ChangedKey",
				StringType: dao.LangPackStringTypeString,
				Value:      "changed value",
			},
			{
				StringKey:  "DeletedKey",
				StringType: dao.LangPackStringTypeDeleted,
			},
		}
		return nil
	}
	c := newHandlerTestCore(q)

	diff, err := c.LangpackGetDifference(&mtproto.TLLangpackGetDifference{
		LangPack:    "android",
		LangCode:    "zh-hans",
		FromVersion: 100,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diff.GetFromVersion() != 100 || diff.GetVersion() != 200 {
		t.Fatalf("unexpected versions: from=%d version=%d", diff.GetFromVersion(), diff.GetVersion())
	}
	if len(diff.GetStrings()) != 2 || diff.GetStrings()[0].GetKey() != "ChangedKey" || diff.GetStrings()[1].GetKey() != "DeletedKey" {
		t.Fatalf("unexpected strings: %+v", diff.GetStrings())
	}
	if len(q.lastArgs) != 3 || q.lastArgs[0] != "android" || q.lastArgs[1] != "zh-hans" || q.lastArgs[2] != int32(100) {
		t.Fatalf("unexpected args: %#v", q.lastArgs)
	}
}

func TestLangpackGetLanguageErrors(t *testing.T) {
	tests := []struct {
		name       string
		packExists bool
		wantErr    error
	}{
		{name: "pack not found", packExists: false, wantErr: mtproto.ErrLangPackInvalid},
		{name: "lang code not supported", packExists: true, wantErr: mtproto.ErrLangCodeNotSupported},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &handlerTestQuerier{}
			q.rowFn = func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
				if _, ok := v.(*dao.LangPackPackDO); ok {
					return sqlx.ErrNotFound
				}
				if !tc.packExists {
					return sqlx.ErrNotFound
				}
				return nil
			}
			c := newHandlerTestCore(q)

			res, err := c.LangpackGetLanguage(&mtproto.TLLangpackGetLanguage{
				LangPack: "android",
				LangCode: "zh-hans",
			})
			if err != tc.wantErr {
				t.Fatalf("expected %v, got %v (res=%+v)", tc.wantErr, err, res)
			}
		})
	}
}

func TestLangpackGetLanguagesNotFound(t *testing.T) {
	q := &handlerTestQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return sqlx.ErrNotFound
		},
	}
	c := newHandlerTestCore(q)

	res, err := c.LangpackGetLanguages(&mtproto.TLLangpackGetLanguages{LangPack: "android"})
	if err != mtproto.ErrLangPackInvalid {
		t.Fatalf("expected ErrLangPackInvalid, got %v (res=%+v)", err, res)
	}
}

func TestLangpackGetLanguagesEmpty(t *testing.T) {
	q := &handlerTestQuerier{}
	c := newHandlerTestCore(q)

	res, err := c.LangpackGetLanguages(&mtproto.TLLangpackGetLanguages{LangPack: "android"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || len(res.Datas) != 0 {
		t.Fatalf("expected empty result, got %+v", res)
	}
}

func TestLangpackGetLangPackErrors(t *testing.T) {
	tests := []struct {
		name       string
		packExists bool
		wantErr    error
	}{
		{name: "pack not found", packExists: false, wantErr: mtproto.ErrLangPackInvalid},
		{name: "lang code not supported", packExists: true, wantErr: mtproto.ErrLangCodeNotSupported},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &handlerTestQuerier{}
			q.rowFn = func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
				if _, ok := v.(*dao.LangPackPackDO); ok {
					return sqlx.ErrNotFound
				}
				if !tc.packExists {
					return sqlx.ErrNotFound
				}
				return nil
			}
			c := newHandlerTestCore(q)

			res, err := c.LangpackGetLangPack(&mtproto.TLLangpackGetLangPack{
				LangPack: "android",
				LangCode: "zh-hans",
			})
			if err != tc.wantErr {
				t.Fatalf("expected %v, got %v (res=%+v)", tc.wantErr, err, res)
			}
		})
	}
}

func TestLangpackGetStringsErrors(t *testing.T) {
	tests := []struct {
		name       string
		packExists bool
		wantErr    error
	}{
		{name: "pack not found", packExists: false, wantErr: mtproto.ErrLangPackInvalid},
		{name: "lang code not supported", packExists: true, wantErr: mtproto.ErrLangCodeNotSupported},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &handlerTestQuerier{}
			q.rowFn = func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
				if _, ok := v.(*dao.LangPackPackDO); ok {
					return sqlx.ErrNotFound
				}
				if !tc.packExists {
					return sqlx.ErrNotFound
				}
				return nil
			}
			c := newHandlerTestCore(q)

			res, err := c.LangpackGetStrings(&mtproto.TLLangpackGetStrings{
				LangPack: "android",
				LangCode: "zh-hans",
				Keys:     []string{"KeyA"},
			})
			if err != tc.wantErr {
				t.Fatalf("expected %v, got %v (res=%+v)", tc.wantErr, err, res)
			}
		})
	}
}

func TestLangpackGetDifferenceError(t *testing.T) {
	wantErr := errors.New("db error")
	q := &handlerTestQuerier{
		rowFn: func(ctx context.Context, v interface{}, query string, args ...interface{}) error {
			return wantErr
		},
	}
	c := newHandlerTestCore(q)

	diff, err := c.LangpackGetDifference(&mtproto.TLLangpackGetDifference{
		LangPack:    "android",
		LangCode:    "zh-hans",
		FromVersion: 10,
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if diff != nil {
		t.Fatalf("expected nil diff, got %+v", diff)
	}
}
