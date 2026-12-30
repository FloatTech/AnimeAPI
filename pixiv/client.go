// Package pixiv 提供 Pixiv API 客户端与图片下载能力。
package pixiv

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/FloatTech/AnimeAPI/pixiv/model"
)

const (
	appUA      = "PixivAndroidApp/5.0.234 (Android 11; Pixel 5)"
	webUA      = "Mozilla/5.0 (Windows NT 6.1; WOW64; rv:6.0) Gecko/20100101 Firefox/6.0"
	appReferer = "https://app-api.pixiv.net/"
	webReferer = "https://www.pixiv.net/"
)

// HTTPStatusError 表示请求返回了非预期的 HTTP 状态码。
type HTTPStatusError struct {
	StatusCode int
	URL        string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("请求失败: %s 返回 HTTP %d", e.URL, e.StatusCode)
}

// Client 封装带代理支持的 HTTP 客户端与 Pixiv 公共请求逻辑。
type Client struct {
	*http.Client
	transport *http.Transport
}

// NewClient 创建默认客户端（超时 1 分钟，TLS 最高 1.3）。
func NewClient() *Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{MaxVersion: tls.VersionTLS13},
		Proxy:           http.ProxyFromEnvironment,
	}
	return &Client{
		Client: &http.Client{
			Transport: transport,
			Timeout:   time.Minute,
		},
		transport: transport,
	}
}

// SetProxy 设置代理，传空字符串则恢复为跟随环境变量。
func (c *Client) SetProxy(proxyURL string) error {
	if c == nil || c.transport == nil {
		return errors.New("pixiv client is nil")
	}
	proxyURL = strings.TrimSpace(proxyURL)
	if proxyURL == "" {
		c.transport.Proxy = http.ProxyFromEnvironment
		return nil
	}
	u, err := url.Parse(proxyURL)
	if err != nil {
		return err
	}
	c.transport.Proxy = http.ProxyURL(u)
	return nil
}

// Search 携带 app-api 鉴权头请求 Pixiv 官方 API 并解析返回。
func (c *Client) Search(accessToken, rawurl string) (*model.RootEntity, error) {
	req, err := http.NewRequest(http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", appUA)
	req.Header.Set("App-OS", "android")
	req.Header.Set("App-OS-Version", "11")
	req.Header.Set("App-Version", "5.0.234")
	req.Header.Set("Accept-Language", "en_US")
	req.Header.Set("Referer", appReferer)
	req.Header.Set("Connection", "keep-alive")
	req.Host = "app-api.pixiv.net"

	body, err := c.fetch(req)
	if err != nil {
		return nil, err
	}
	var result model.RootEntity
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// FetchImage 从图片 CDN 下载单张图片。
func (c *Client) FetchImage(rawurl string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Referer", webReferer)
	req.Header.Set("User-Agent", appUA)

	body, err := c.fetch(req)
	if err != nil {
		return nil, err
	}
	return body, nil
}

// fetch 执行请求，非 200 状态码统一转为 HTTPStatusError。
func (c *Client) fetch(req *http.Request) ([]byte, error) {
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, URL: req.URL.String()}
	}
	return body, nil
}
