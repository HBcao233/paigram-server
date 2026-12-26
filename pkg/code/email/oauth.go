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
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultOAuthTenant = "common"
	defaultOAuthScope  = "https://outlook.office.com/SMTP.Send offline_access"
)

type oauthConfig struct {
	clientID     string
	clientSecret string
	refreshToken string
	tenantID     string
	scope        string
	tokenURL     string
}

func (c oauthConfig) enabled() bool {
	return c.clientID != "" && c.refreshToken != ""
}

func oauthConfigFromEnv() oauthConfig {
	tenant := envOr([]string{
		"OUTLOOK_TENANT_ID",
		"OUTLOOK_OAUTH_TENANT_ID",
		"SMTP_OAUTH_TENANT_ID",
		"OAUTH_TENANT_ID",
	}, defaultOAuthTenant)

	tokenURL := envOr([]string{
		"OUTLOOK_OAUTH_TOKEN_URL",
		"SMTP_OAUTH_TOKEN_URL",
		"OAUTH_TOKEN_URL",
	}, "")
	if tokenURL == "" {
		tokenURL = fmt.Sprintf(
			"https://login.microsoftonline.com/%s/oauth2/v2.0/token",
			url.PathEscape(tenant))
	}

	return oauthConfig{
		clientID: envOr([]string{
			"OUTLOOK_CLIENT_ID",
			"OUTLOOK_OAUTH_CLIENT_ID",
			"SMTP_OAUTH_CLIENT_ID",
			"OAUTH_CLIENT_ID",
		}, ""),
		clientSecret: envOr([]string{
			"OUTLOOK_CLIENT_SECRET",
			"OUTLOOK_OAUTH_CLIENT_SECRET",
			"SMTP_OAUTH_CLIENT_SECRET",
			"OAUTH_CLIENT_SECRET",
		}, ""),
		refreshToken: envOr([]string{
			"OUTLOOK_REFRESH_TOKEN",
			"OUTLOOK_OAUTH_REFRESH_TOKEN",
			"SMTP_OAUTH_REFRESH_TOKEN",
			"OAUTH_REFRESH_TOKEN",
		}, ""),
		tenantID: tenant,
		scope: envOr([]string{
			"OUTLOOK_OAUTH_SCOPE",
			"SMTP_OAUTH_SCOPE",
			"OAUTH_SCOPE",
		}, defaultOAuthScope),
		tokenURL: tokenURL,
	}
}

type oauthClient struct {
	mu           sync.Mutex
	accessToken  string
	expiry       time.Time
	refreshToken string
}

func (c *oauthClient) getAccessToken(ctx context.Context, cfg oauthConfig) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.accessToken != "" && time.Now().Add(time.Minute).Before(c.expiry) {
		return c.accessToken, nil
	}

	refreshToken := c.refreshToken
	if refreshToken == "" {
		refreshToken = cfg.refreshToken
	}

	form := url.Values{}
	form.Set("client_id", cfg.clientID)
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("scope", cfg.scope)
	if cfg.clientSecret != "" {
		form.Set("client_secret", cfg.clientSecret)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		cfg.tokenURL,
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create oauth token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("oauth token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("read oauth token response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"oauth token endpoint returned %s: %s",
			resp.Status,
			strings.TrimSpace(string(body)))
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("decode oauth token response: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("oauth token response missing access_token")
	}

	c.accessToken = tokenResp.AccessToken
	if tokenResp.RefreshToken != "" {
		c.refreshToken = tokenResp.RefreshToken
	}
	ttl := time.Duration(tokenResp.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	c.expiry = time.Now().Add(ttl)
	return c.accessToken, nil
}

// xoauth2Auth implements SMTP AUTH XOAUTH2 for Microsoft OAuth 2.0 access tokens.
type xoauth2Auth struct {
	username    string
	accessToken string
}

func (a *xoauth2Auth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	return "XOAUTH2", []byte(
		"user=" + a.username +
			"\x01auth=Bearer " + a.accessToken +
			"\x01\x01"), nil
}

func (a *xoauth2Auth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	// Acknowledge the error challenge with an empty response so the SMTP
	// client receives and reports the server's final AUTH error.
	return []byte{}, nil
}
