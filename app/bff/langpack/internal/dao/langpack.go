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

package dao

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
)

const (
	LangPackStringTypeString     int32 = 0
	LangPackStringTypePluralized int32 = 1
	LangPackStringTypeDeleted    int32 = 2

	langPackPackColumns = "lang_pack, lang_code, official, rtl, beta, name, native_name, base_lang_code, plural_code, strings_count, translated_count, translations_url, version"
)

type LangPackPackDO struct {
	LangPack        string `db:"lang_pack"`
	LangCode        string `db:"lang_code"`
	Official        bool   `db:"official"`
	Rtl             bool   `db:"rtl"`
	Beta            bool   `db:"beta"`
	Name            string `db:"name"`
	NativeName      string `db:"native_name"`
	BaseLangCode    string `db:"base_lang_code"`
	PluralCode      string `db:"plural_code"`
	StringsCount    int32  `db:"strings_count"`
	TranslatedCount int32  `db:"translated_count"`
	TranslationsUrl string `db:"translations_url"`
	Version         int32  `db:"version"`
}

type LangPackStringDO struct {
	LangPack   string         `db:"lang_pack"`
	LangCode   string         `db:"lang_code"`
	StringKey  string         `db:"string_key"`
	StringType int32          `db:"string_type"`
	Value      string         `db:"value"`
	ZeroValue  sql.NullString `db:"zero_value"`
	OneValue   sql.NullString `db:"one_value"`
	TwoValue   sql.NullString `db:"two_value"`
	FewValue   sql.NullString `db:"few_value"`
	ManyValue  sql.NullString `db:"many_value"`
	OtherValue string         `db:"other_value"`
}

type langPackExistsDO struct {
	LangPack string `db:"lang_pack"`
}

func (d *Dao) HasLangPack(ctx context.Context, langPack string) (bool, error) {
	var (
		do    langPackExistsDO
		query = "select lang_pack from langpack_packs where lang_pack = ? limit 1"
	)

	err := d.q().QueryRowPartial(ctx, &do, query, langPack)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (d *Dao) GetLangPackPack(ctx context.Context, langPack, langCode string) (*LangPackPackDO, error) {
	var (
		do    = &LangPackPackDO{}
		query = "select " + langPackPackColumns + " from langpack_packs where lang_pack = ? and lang_code = ? limit 1"
	)

	err := d.q().QueryRowPartial(ctx, do, query, langPack, langCode)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return do, nil
}

func (d *Dao) GetLangPackLanguages(ctx context.Context, langPack string) ([]LangPackPackDO, error) {
	var (
		rows  []LangPackPackDO
		query = "select " + langPackPackColumns + " from langpack_packs where lang_pack = ? order by id asc"
	)

	err := d.q().QueryRowsPartial(ctx, &rows, query, langPack)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (d *Dao) GetLangPackStrings(ctx context.Context, langPack, langCode string) ([]LangPackStringDO, error) {
	var (
		rows  []LangPackStringDO
		query = "select lang_pack, lang_code, string_key, string_type, value, zero_value, one_value, two_value, few_value, many_value, other_value from langpack_strings where lang_pack = ? and lang_code = ? order by id asc"
	)

	err := d.q().QueryRowsPartial(ctx, &rows, query, langPack, langCode)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (d *Dao) GetLangPackStringsByKeys(ctx context.Context, langPack, langCode string, keys []string) ([]LangPackStringDO, error) {
	if len(keys) == 0 {
		return []LangPackStringDO{}, nil
	}

	placeholders := make([]string, len(keys))
	args := make([]interface{}, 0, len(keys)+2)
	args = append(args, langPack, langCode)
	for i, key := range keys {
		placeholders[i] = "?"
		args = append(args, key)
	}

	var (
		rows  []LangPackStringDO
		query = "select lang_pack, lang_code, string_key, string_type, value, zero_value, one_value, two_value, few_value, many_value, other_value from langpack_strings where lang_pack = ? and lang_code = ? and string_key in (" + strings.Join(placeholders, ",") + ") order by id asc"
	)

	err := d.q().QueryRowsPartial(ctx, &rows, query, args...)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (d *Dao) GetLangPackStringsByVersion(ctx context.Context, langPack, langCode string, fromVersion int32) ([]LangPackStringDO, error) {
	var (
		rows  []LangPackStringDO
		query = "select lang_pack, lang_code, string_key, string_type, value, zero_value, one_value, two_value, few_value, many_value, other_value from langpack_strings where lang_pack = ? and lang_code = ? and version > ? order by id asc"
	)

	err := d.q().QueryRowsPartial(ctx, &rows, query, langPack, langCode, fromVersion)
	if err != nil {
		return nil, err
	}

	return rows, nil
}
