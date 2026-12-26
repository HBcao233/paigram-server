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
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/pkg/code/conf"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	defaultSMTPHost = "smtp.office365.com"
	defaultSMTPPort = "587"
)

func New(c *conf.SmsVerifyCodeConfig) *emailVerifyCode {
	return &emailVerifyCode{
		code:  c,
		oauth: &oauthClient{},
	}
}

type emailVerifyCode struct {
	code  *conf.SmsVerifyCodeConfig
	oauth *oauthClient
}

func envOr(keys []string, fallback string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return fallback
}

func (m *emailVerifyCode) config() (host, port, username, password, from string) {
	host = envOr([]string{"OUTLOOK_SMTP_HOST", "SMTP_HOST"}, "")
	if host == "" && m.code != nil {
		host = strings.TrimSpace(m.code.Host)
	}
	if host == "" {
		host = defaultSMTPHost
	}

	port = envOr([]string{"OUTLOOK_SMTP_PORT", "SMTP_PORT"}, "")
	if port == "" && m.code != nil {
		port = strings.TrimSpace(m.code.Port)
	}
	if port == "" {
		port = defaultSMTPPort
	}

	username = envOr([]string{"OUTLOOK_EMAIL", "OUTLOOK_SMTP_USER", "SMTP_USERNAME"}, "")
	if username == "" && m.code != nil {
		username = strings.TrimSpace(m.code.Email)
	}
	if username == "" && m.code != nil {
		username = strings.TrimSpace(m.code.Key)
	}

	password = envOr([]string{"OUTLOOK_PASSWORD", "OUTLOOK_SMTP_PASSWORD", "SMTP_PASSWORD"}, "")
	if password == "" && m.code != nil {
		password = m.code.Password
	}
	if password == "" && m.code != nil {
		password = m.code.Secret
	}

	from = envOr([]string{"OUTLOOK_FROM"}, username)
	return
}

func (m *emailVerifyCode) SendSmsVerifyCode(ctx context.Context, emailAddress, code, codeHash string) (string, error) {
	to := strings.TrimSpace(emailAddress)
	if to == "" || !strings.Contains(to, "@") {
		return "", fmt.Errorf("invalid email address: %q", emailAddress)
	}

	host, port, username, password, from := m.config()
	oauthCfg := oauthConfigFromEnv()
	oauthEnabled := oauthCfg.enabled()
	if username == "" || (!oauthEnabled && password == "") {
		return "", fmt.Errorf("smtp is not configured: set OUTLOOK_EMAIL and either OUTLOOK_PASSWORD or OAuth2 variables (OUTLOOK_CLIENT_ID, OUTLOOK_REFRESH_TOKEN)")
	}

	addr := net.JoinHostPort(host, port)
	subject := "Teamgram login verification code"
	body := fmt.Sprintf(
		"Your Teamgram login verification code is: %s\r\n\r\n"+
			"This code expires in 3 minutes. If you did not request it, please ignore this email.\r\n",
		code,
	)
	message := []byte(
		"From: " + from + "\r\n" +
			"To: " + to + "\r\n" +
			"Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body,
	)

	timeout := 15 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			timeout = remaining
		}
	}
	if timeout <= 0 {
		return "", context.DeadlineExceeded
	}

	sendCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var accessToken string
	if oauthEnabled {
		var err error
		accessToken, err = m.oauth.getAccessToken(sendCtx, oauthCfg)
		if err != nil {
			logx.WithContext(ctx).Errorf("send email verify code to %s failed: oauth: %v", to, err)
			return "", err
		}
	}

	logx.WithContext(ctx).Infof("send email verify code to %s via %s (oauth=%t)", to, addr, oauthEnabled)
	if err := sendMailWithTimeout(sendCtx, addr, host, username, password, accessToken, from, to, message, timeout); err != nil {
		logx.WithContext(ctx).Errorf("send email verify code to %s failed: %v", to, err)
		return "", err
	}

	// The auth transaction stores this extra data and checks it on sign-in.
	return code, nil
}

func sendMailWithTimeout(ctx context.Context, addr, host, username, password, accessToken, from, to string, message []byte, timeout time.Duration) error {
	_, port, _ := net.SplitHostPort(addr)
	dialer := &net.Dialer{Timeout: timeout}

	var (
		conn net.Conn
		err  error
	)
	if port == "465" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: host})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", addr, err)
	}
	defer conn.Close()

	stop := context.AfterFunc(ctx, func() {
		_ = conn.SetDeadline(time.Now())
	})
	defer stop()

	deadline := time.Now().Add(timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("smtp handshake: %w", err)
	}
	defer client.Close()

	if port != "465" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
				return fmt.Errorf("smtp starttls: %w", err)
			}
		}
	}
	ok, authExt := client.Extension("AUTH")
	if !ok {
		return fmt.Errorf("smtp server does not support AUTH")
	}
	var auth smtp.Auth
	switch {
	case accessToken != "":
		if !strings.Contains(strings.ToUpper(authExt), "XOAUTH2") {
			return fmt.Errorf("smtp server does not support AUTH XOAUTH2 (advertised: %s)", authExt)
		}
		auth = &xoauth2Auth{username: username, accessToken: accessToken}
	case strings.Contains(strings.ToUpper(authExt), "LOGIN"):
		auth = &loginAuth{username: username, password: password}
	default:
		auth = smtp.PlainAuth("", username, password, host)
	}
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp MAIL FROM: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp RCPT TO: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	if _, err := w.Write(message); err != nil {
		_ = w.Close()
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp close data: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("smtp quit: %w", err)
	}
	return nil
}

// loginAuth implements SMTP AUTH LOGIN, which Outlook/Office 365 commonly expects.
type loginAuth struct {
	username string
	password string
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(string(fromServer))
	switch {
	case strings.Contains(prompt, "username"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "password"):
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("unexpected smtp auth challenge: %q", string(fromServer))
	}
}

func (m *emailVerifyCode) VerifySmsCode(ctx context.Context, codeHash, code, extraData string) error {
	if code == "" || code != extraData {
		return mtproto.ErrPhoneCodeInvalid
	}
	return nil
}
