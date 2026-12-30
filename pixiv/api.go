package pixiv

import (
	"errors"
	"fmt"
	"net/url"
	"sort"

	"github.com/FloatTech/AnimeAPI/pixiv/model"
)

// API 基于 Pixiv app-api 的插画客户端。
type API struct {
	client *Client
	token  *TokenStore
}

// NewAPI 用 refresh_token 创建 API 客户端。
func NewAPI(refreshToken string) *API {
	c := NewClient()
	return &API{
		client: c,
		token:  NewTokenStore(refreshToken, c),
	}
}

// SetProxy 设置底层 HTTP 代理。
func (a *API) SetProxy(proxyURL string) error {
	return a.client.SetProxy(proxyURL)
}

// ByPID 按作品 ID 获取插画详情。
func (a *API) ByPID(pid int64) (*model.IllustInfo, error) {
	rawurl := fmt.Sprintf("https://app-api.pixiv.net/v1/illust/detail?illust_id=%d", pid)
	root, err := a.search(rawurl)
	if err != nil {
		return nil, err
	}
	if root.Illust == nil {
		return nil, errors.New("pixiv 返回数据为空或结构不匹配")
	}
	return convertToIllustInfo(root.Illust), nil
}

// ByUser 获取指定用户的插画列表，exclude 中的作品 ID 会被跳过。
func (a *API) ByUser(uid int64, limit int, exclude []int64) ([]model.IllustInfo, error) {
	rawurl := fmt.Sprintf("https://app-api.pixiv.net/v1/user/illusts?user_id=%d&type=illust", uid)
	return a.fetchList(rawurl, limit, nil, toSet(exclude))
}

// Recommend 获取推荐插画列表。
func (a *API) Recommend(limit int) ([]model.IllustInfo, error) {
	rawurl := "https://app-api.pixiv.net/v1/illust/recommended?filter=for_ios"
	return a.fetchList(rawurl, limit, nil, nil)
}

// SearchByKeyword 按关键词搜索插画。r18 为 true 时仅返回 R-18 作品，
// exclude 中的作品 ID 会被跳过；调用方可自行决定缓存与去重策略。
func (a *API) SearchByKeyword(keyword string, r18 bool, limit int, exclude []int64) ([]model.IllustInfo, error) {
	rawurl := buildSearchURL(keyword)
	return a.fetchList(rawurl, limit, &r18, toSet(exclude))
}

// search 携带令牌请求 app-api。
func (a *API) search(rawurl string) (*model.RootEntity, error) {
	accessToken, err := a.token.AccessToken()
	if err != nil {
		return nil, err
	}
	return a.client.Search(accessToken, rawurl)
}

// fetchList 沿分页拉取插画列表，按收藏数优先返回最多 limit 张。
func (a *API) fetchList(firstURL string, limit int, r18 *bool, exclude map[int64]struct{}) ([]model.IllustInfo, error) {
	accessToken, err := a.token.AccessToken()
	if err != nil {
		return nil, err
	}

	high := make([]model.IllustInfo, 0, limit) // 收藏数 >=1000 的高质量图
	low := make([]model.IllustInfo, 0, limit)  // 其余作品，作为补齐候选
	seen := make(map[int64]struct{})

	for rawurl := firstURL; rawurl != ""; {
		root, err := a.client.Search(accessToken, rawurl)
		if err != nil {
			return nil, err
		}
		for i := range root.Illusts {
			raw := &root.Illusts[i]
			if _, ok := seen[raw.ID]; ok {
				continue
			}
			if _, ok := exclude[raw.ID]; ok {
				continue
			}
			seen[raw.ID] = struct{}{}

			tags := extractTagNames(raw.Tags)
			// R18 请求时仅保留带 R-18 标签的作品
			if r18 != nil && *r18 && !hasR18Tag(tags) {
				continue
			}
			ill := convertToIllustInfo(raw)
			if ill.Bookmarks >= highBookmarkThreshold {
				high = append(high, *ill)
				if len(high) >= limit {
					return high[:limit], nil
				}
			} else if len(low) < limit {
				low = append(low, *ill)
			}
		}
		rawurl = root.NextURL
	}

	// 高质量不足时用低质量池按收藏数倒序补齐
	sort.Slice(low, func(i, j int) bool { return low[i].Bookmarks > low[j].Bookmarks })
	high = append(high, low...)
	if len(high) > limit {
		high = high[:limit]
	}
	return high, nil
}

func toSet(ids []int64) map[int64]struct{} {
	if len(ids) == 0 {
		return nil
	}
	m := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		m[id] = struct{}{}
	}
	return m
}

func buildSearchURL(keyword string) string {
	params := url.Values{}
	params.Set("word", keyword)
	// 宽松匹配标签，按收藏数倒序
	params.Set("search_target", "partial_match_for_tags")
	params.Set("sort", "popular_desc")
	params.Set("filter", "for_android")

	baseURL := &url.URL{
		Scheme:   "https",
		Host:     "app-api.pixiv.net",
		Path:     "/v1/search/illust",
		RawQuery: params.Encode(),
	}
	return baseURL.String()
}
