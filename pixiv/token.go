package pixiv

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

// Pixiv 官方 Android 客户端的 OAuth 凭据（公开值）。
const (
	pixivClientID     = "MOBrBDS8blbauoSck0ZfDbtuzpyT"
	pixivClientSecret = "lsACyCD94FhDUtGTXi3QzcFE2uU1hqtDaKeqrdwj"
)

// tokenResponse OAuth 接口返回结构。
type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
	RefreshToken string `json:"refresh_token"`
}

// TokenStore 管理 access_token 的获取与自动刷新。
type TokenStore struct {
	client       *Client
	refreshToken string

	mu          sync.Mutex
	accessToken string
	expiresIn   int64
	tokenType   string
	expiresAt   time.Time
}

// NewTokenStore 用 refresh_token 创建令牌仓库。
func NewTokenStore(refreshToken string, c *Client) *TokenStore {
	return &TokenStore{
		client:       c,
		refreshToken: refreshToken,
	}
}

// AccessToken 返回有效的 access_token，过期时自动刷新。
func (t *TokenStore) AccessToken() (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if time.Now().Before(t.expiresAt) && t.accessToken != "" {
		return t.accessToken, nil
	}
	if err := t.refresh(); err != nil {
		return "", err
	}
	// 提前一半有效期刷新，避免边界过期
	t.expiresAt = time.Now().Add(time.Duration(t.expiresIn/2) * time.Second)
	return t.accessToken, nil
}

// RefreshToken 返回当前的 refresh_token。
func (t *TokenStore) RefreshToken() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.refreshToken
}

// refresh 用 refresh_token 向 Pixiv OAuth 接口换取新的 access_token。
func (t *TokenStore) refresh() error {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", pixivClientID)
	data.Set("client_secret", pixivClientSecret)
	data.Set("refresh_token", t.refreshToken)

	req, err := http.NewRequest(http.MethodPost, "https://oauth.secure.pixiv.net/auth/token", bytes.NewBufferString(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", appUA)

	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		log.Errorf("刷新 access_token 失败: %s body: %s", resp.Status, string(body))
		return errors.New("刷新 access_token 失败: " + resp.Status)
	}

	var res tokenResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return err
	}
	t.accessToken = res.AccessToken
	t.expiresIn = res.ExpiresIn
	t.tokenType = res.TokenType
	// 部分场景下服务端会轮换 refresh_token，需同步更新
	if res.RefreshToken != "" {
		t.refreshToken = res.RefreshToken
	}
	return nil
}
