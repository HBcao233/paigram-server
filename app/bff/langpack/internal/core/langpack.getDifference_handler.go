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

// LangpackGetDifference
// langpack.getDifference#cd984aa7 from_version:int lang_code:string = LangPackDifference;
func (c *LangpackCore) LangpackGetDifference(in *mtproto.TLLangpackGetDifference) (*mtproto.LangPackDifference, error) {
	var (
		langPack    = in.GetLangPack()
		langCode    = in.GetLangCode()
		fromVersion = in.GetFromVersion()
	)

	pack, err := c.svcCtx.GetLangPackPack(c.ctx, langPack, langCode)
	if err != nil {
		return nil, err
	}
	if pack == nil {
		return buildLangPackDifferenceFromVersion(langCode, fromVersion, 0, nil), nil
	}

	if fromVersion >= pack.Version {
		return buildLangPackDifferenceFromVersion(langCode, fromVersion, pack.Version, nil), nil
	}

	rows, err := c.svcCtx.GetLangPackStringsByVersion(c.ctx, langPack, langCode, fromVersion)
	if err != nil {
		return nil, err
	}

	return buildLangPackDifferenceFromVersion(langCode, fromVersion, pack.Version, rows), nil
}
