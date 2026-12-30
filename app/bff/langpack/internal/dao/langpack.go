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
	"errors"

	"github.com/teamgram/marmota/pkg/stores/sqlx"
)

const (
	LangPackStringTypeString     int32 = 0
	LangPackStringTypePluralized int32 = 1
	LangPackStringTypeDeleted    int32 = 2
)

type LangPackPackDO struct {
	LangPack string `db:"lang_pack"`
	LangCode string `db:"lang_code"`
	Version  int32  `db:"version"`
}

type LangPackStringDO struct {
	LangPack   string `db:"lang_pack"`
	LangCode   string `db:"lang_code"`
	StringKey  string `db:"string_key"`
	StringType int32  `db:"string_type"`
	Value      string `db:"value"`
	ZeroValue  string `db:"zero_value"`
	OneValue   string `db:"one_value"`
	TwoValue   string `db:"two_value"`
	FewValue   string `db:"few_value"`
	ManyValue  string `db:"many_value"`
	OtherValue string `db:"other_value"`
}

func (d *Dao) GetLangPackPack(ctx context.Context, langPack, langCode string) (*LangPackPackDO, error) {
	var (
		do    = &LangPackPackDO{}
		query = "select lang_pack, lang_code, version from langpack_packs where lang_pack = ? and lang_code = ? limit 1"
	)

	err := d.QueryRowPartial(ctx, do, query, langPack, langCode)
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return do, nil
}

func (d *Dao) GetLangPackStrings(ctx context.Context, langPack, langCode string) ([]LangPackStringDO, error) {
	var (
		rows  []LangPackStringDO
		query = "select lang_pack, lang_code, string_key, string_type, value, zero_value, one_value, two_value, few_value, many_value, other_value from langpack_strings where lang_pack = ? and lang_code = ? order by id asc"
	)

	err := d.QueryRowsPartial(ctx, &rows, query, langPack, langCode)
	if err != nil {
		return nil, err
	}

	return rows, nil
}
