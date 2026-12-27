// Copyright 2022 Teamgram Authors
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
// Author: teamgramio (teamgram.io@gmail.com)
//

package pbot

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/pkg/code/conf"

	"github.com/zeromicro/go-zero/core/logx"
)

const defaultPBotURL = "http://127.0.0.1:18080"

func New(c *conf.SmsVerifyCodeConfig) *pbotVerifyCode {
	return &pbotVerifyCode{
		code: c,
	}
}

type pbotVerifyCode struct {
	code *conf.SmsVerifyCodeConfig
}

func (m *pbotVerifyCode) sendURL() string {
	base := strings.TrimSpace(os.Getenv("PBOT_URL"))
	if base == "" && m.code != nil {
		base = strings.TrimSpace(m.code.SendCodeUrl)
	}
	if base == "" {
		base = defaultPBotURL
	}
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/send") {
		return base
	}
	return base + "/send"
}

func (m *pbotVerifyCode) SendSmsVerifyCode(ctx context.Context, userID, code, codeHash string) (string, error) {
	recipient := strings.TrimSpace(userID)
	if recipient == "" {
		return "", fmt.Errorf("pbot: empty recipient")
	}
	if strings.ContainsAny(recipient, "\r\n") ||
		strings.ContainsAny(code, "\r\n") ||
		strings.ContainsAny(codeHash, "\r\n") {
		return "", fmt.Errorf("pbot: invalid recipient or code")
	}

	body := fmt.Sprintf("to=%s\ncode=%s\nhash=%s\n", recipient, code, codeHash)
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		m.sendURL(),
		strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("pbot: create request: %w", err)
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		logx.WithContext(ctx).Errorf("send verify code to telegram user_id=%s failed: pbot request: %v", recipient, err)
		return "", fmt.Errorf("pbot request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("pbot returned %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
		logx.WithContext(ctx).Errorf("send verify code to telegram user_id=%s failed: %v", recipient, err)
		return "", err
	}

	logx.WithContext(ctx).Infof("sent verify code to telegram user_id=%s via pbot", recipient)
	return code, nil
}

func (m *pbotVerifyCode) VerifySmsCode(ctx context.Context, codeHash, code, extraData string) error {
	if code == "" || code != extraData {
		return mtproto.ErrPhoneCodeInvalid
	}
	return nil
}
