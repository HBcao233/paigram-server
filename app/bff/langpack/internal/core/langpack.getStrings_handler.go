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
	"google.golang.org/grpc/status"
)

const maxLangPackGetStringsKeys = 1000

var ErrKeysTooMuch = status.Error(mtproto.ErrBadRequest, "KEYS_TOO_MUCH")

// LangpackGetStrings
// langpack.getStrings#efea3803 lang_pack:string lang_code:string keys:Vector<string> = Vector<LangPackString>;
func (c *LangpackCore) LangpackGetStrings(in *mtproto.TLLangpackGetStrings) (*mtproto.Vector_LangPackString, error) {
	keys := in.GetKeys()
	if len(keys) > maxLangPackGetStringsKeys {
		return nil, ErrKeysTooMuch
	}

	if _, err := c.getLangPackPackOrError(in.GetLangPack(), in.GetLangCode()); err != nil {
		return nil, err
	}

	rows, err := c.svcCtx.GetLangPackStringsByKeys(c.ctx, in.GetLangPack(), in.GetLangCode(), keys)
	if err != nil {
		return nil, err
	}

	return &mtproto.Vector_LangPackString{
		Datas: buildLangPackStrings(rows),
	}, nil
}
