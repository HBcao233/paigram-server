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

// LangpackGetLangPack
// langpack.getLangPack#f2e4e14b lang_pack:string lang_code:string = LangPackDifference;
func (c *LangpackCore) LangpackGetLangPack(in *mtproto.TLLangpackGetLangPack) (*mtproto.LangPackDifference, error) {
	pack, err := c.svcCtx.GetLangPackPack(c.ctx, in.GetLangPack(), in.GetLangCode())
	if err != nil {
		return nil, err
	}
	if pack == nil {
		return mtproto.MakeTLLangPackDifference(&mtproto.LangPackDifference{
			LangCode:    in.GetLangCode(),
			FromVersion: 0,
			Version:     0,
			Strings:     []*mtproto.LangPackString{},
		}).To_LangPackDifference(), nil
	}

	rows, err := c.svcCtx.GetLangPackStrings(c.ctx, in.GetLangPack(), in.GetLangCode())
	if err != nil {
		return nil, err
	}

	return buildLangPackDifference(in.GetLangCode(), pack.Version, rows), nil
}
