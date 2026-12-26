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

package email

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// TestSendVerifyCodeLive sends a real verification email using the same code
// path as the server, so SMTP settings can be checked locally without
// rebuilding or restarting Teamgram.
//
// Run with:
//
//	TEAMGRAM_SMTP_LIVE_TEST=1 \
//	SMTP_HOST=smtp.example.com SMTP_PORT=587 \
//	SMTP_USERNAME=user@example.com SMTP_PASSWORD=secret \
//	SMTP_TEST_TO=user@example.com \
//	go test ./pkg/code/email -run TestSendVerifyCodeLive -v -count=1
func TestSendVerifyCodeLive(t *testing.T) {
	if os.Getenv("TEAMGRAM_SMTP_LIVE_TEST") != "1" {
		t.Skip("set TEAMGRAM_SMTP_LIVE_TEST=1 to send a real test email")
	}

	sender := New(nil)
	host, port, username, password, from := sender.config()
	to := strings.TrimSpace(os.Getenv("SMTP_TEST_TO"))
	if to == "" {
		to = username
	}
	if host == "" || username == "" || password == "" || to == "" {
		t.Fatal("missing SMTP config: set SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD, SMTP_TEST_TO")
	}
	if from == "" {
		from = username
	}

	// Never log the password.
	t.Logf("SMTP host=%s port=%s user=%s from=%s to=%s", host, port, username, from, to)

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	started := time.Now()
	extra, err := sender.SendSmsVerifyCode(ctx, to, "123456", "local-test")
	if err != nil {
		if strings.Contains(err.Error(), "535") {
			t.Log("Hint: 535 usually means the SMTP server disabled Basic/LOGIN/PLAIN authentication; enable SMTP AUTH for the mailbox, use OAuth2, or switch to another SMTP provider.")
		}
		t.Fatalf("send failed after %s: %v", time.Since(started).Round(time.Millisecond), err)
	}
	t.Logf("send succeeded in %s (extra=%s)", time.Since(started).Round(time.Millisecond), extra)
}
