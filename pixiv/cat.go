package pixiv

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Generate pixiv.cat generate API 返回结果。
type Generate struct {
	Success           bool     `json:"success"`
	ErrorMsg          string   `json:"error"`
	ID                int      `json:"id"`
	Title             string   `json:"title"`
	Artist            Artist   `json:"artist"`
	Multiple          bool     `json:"multiple"`
	OriginalURL       string   `json:"original_url"`
	OriginalURLProxy  string   `json:"original_url_proxy"`
	OriginalURLs      []string `json:"original_urls"`
	OriginalURLsProxy []string `json:"original_urls_proxy"`
	Thumbnails        []string `json:"thumbnails"`
}

// Artist pixiv.cat 返回的作者信息。
type Artist struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Cat 调用 pixiv.cat 的 generate API，作为官方原图地址不可用时的回退方案。
func Cat(id int64) (*Generate, error) {
	client := &http.Client{
		Transport: &http.Transport{
			DialTLS: func(_, _ string) (net.Conn, error) {
				return tls.Dial("tcp", "66.42.35.2:443", &tls.Config{
					ServerName: "api.pixiv.cat",
					MaxVersion: tls.VersionTLS12,
				})
			},
		},
	}

	form := url.Values{}
	form.Set("p", "https://www.pixiv.net/member_illust.php?illust_id="+strconv.FormatInt(id, 10))

	req, err := http.NewRequest(http.MethodPost, "https://api.pixiv.cat/v1/generate", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("authority", "api.pixiv.cat")
	req.Header.Set("accept", "*/*")
	req.Header.Set("content-type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("origin", "https://pixiv.cat")
	req.Header.Set("referer", "https://pixiv.cat/")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 Edg/108.0.1462.76")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	g := &Generate{}
	if err := json.Unmarshal(data, g); err != nil {
		return nil, err
	}
	return g, nil
}
