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
	"github.com/teamgram/proto/mtproto"
)

// LangpackGetLanguages
// langpack.getLanguages#800fd57d lang_pack:string = Vector<LangPackLanguage>;
func (c *LangpackCore) LangpackGetLanguages(in *mtproto.TLLangpackGetLanguages) (*mtproto.Vector_LangPackLanguage, error) {
	rows, err := c.svcCtx.GetLangPackLanguages(c.ctx, in.GetLangPack())
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		exists, err := c.svcCtx.HasLangPack(c.ctx, in.GetLangPack())
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, mtproto.ErrLangPackInvalid
		}
	}

	languages := make([]*mtproto.LangPackLanguage, 0, len(rows))
	for _, row := range rows {
		languages = append(languages, buildLangPackLanguage(row))
	}

	return &mtproto.Vector_LangPackLanguage{
		Datas: languages,
	}, nil
}
