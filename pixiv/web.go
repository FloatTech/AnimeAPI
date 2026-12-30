package pixiv

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

// Works 通过 Pixiv Web Ajax 接口获取插画信息（无需 OAuth）。
// 原图地址不可用时回退到第三方 pixiv.cat 接口。
func Works(id int64) (*Illust, error) {
	data, err := webGet("https://www.pixiv.net/ajax/illust/" + strconv.FormatInt(id, 10))
	if err != nil {
		return nil, err
	}
	body := gjson.ParseBytes(data).Get("body")

	// 如果有 "R-18" tag 则判断为 R-18（暂时）
	ageLimit := "all-age"
	tags := body.Get("tags.tags.#.tag").Array()
	tagNames := make([]string, 0, len(tags))
	for _, tag := range tags {
		tagNames = append(tagNames, tag.Str)
		if tag.Str == "R-18" {
			ageLimit = "r18"
			break
		}
	}

	// 解决 json 返回带 html 格式
	caption := strings.ReplaceAll(body.Get("illustComment").Str, "<br />", "\n")
	if index := strings.Index(caption, "<"); index != -1 {
		caption = caption[:index]
	}

	i := &Illust{
		Pid:         body.Get("illustId").Int(),
		Title:       body.Get("illustTitle").Str,
		Caption:     caption,
		Tags:        tagNames,
		AgeLimit:    ageLimit,
		CreatedTime: body.Get("createDate").Str,
		UserID:      body.Get("userId").Int(),
		UserName:    body.Get("userName").Str,
	}

	orgs := body.Get("urls.original")
	if orgs.Type != gjson.Null {
		u := strings.ReplaceAll(orgs.Str, "_p0.", "_p%d.")
		for j := 0; j < int(body.Get("pageCount").Int()); j++ {
			i.ImageURLs = append(i.ImageURLs, fmt.Sprintf(u, j))
		}
	} else { // try third-party API
		g, err := Cat(id)
		if err == nil {
			if g.Multiple {
				i.ImageURLs = g.OriginalURLs
			} else {
				i.ImageURLs = []string{g.OriginalURL}
			}
		}
	}
	return i, nil
}

// RankValue 排行榜搜索参数。
type RankValue struct {
	/* required, possible rank modes:
		- daily (default)
	    - weekly
	    - monthly
	    - rookie
	    - original
	    - male
	    - female
	    - daily_r18
	    - weekly_r18
	    - male_r18
	    - female_r18
	    - r18g
	*/
	Mode string
	/* optional, possible rank type:
	    - all (default)
		- illust
		- ugoira
		- manga
	*/
	Type string
	Page int
	Date string
}

// Rank 获取画作排行榜前 18 名的作品 ID。
func (value RankValue) Rank() (r [18]int, err error) {
	if value.Mode == "male_r18" || value.Mode == "male" || value.Mode == "female_r18" || value.Mode == "female" {
		value.Type = "all"
	}
	body, err := webGet(fmt.Sprintf("https://www.pixiv.net/touch/ajax/ranking/illust?mode=%s&type=%s&page=%d&date=%s", value.Mode, value.Type, value.Page, value.Date))
	if err != nil {
		return r, err
	}
	i := 0
	gjson.ParseBytes(body).Get("body.ranking").ForEach(func(_, value gjson.Result) bool {
		r[i] = int(value.Get("illustId").Int())
		i++
		return i != len(r)
	})
	return r, nil
}

// webGet 以 Web 端身份请求页面数据。
func webGet(link string) ([]byte, error) {
	c := NewClient()
	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Referer", webReferer)
	req.Header.Set("User-Agent", webUA)

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, URL: link}
	}
	return data, nil
}
