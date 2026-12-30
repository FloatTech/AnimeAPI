package pixiv

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/FloatTech/AnimeAPI/pixiv/model"
)

// highBookmarkThreshold 高质量插画的收藏数门槛。
const highBookmarkThreshold = 1000

var r18Keywords = []string{"r-18", "r18", "r_18"}

// IsR18 判断字符串是否包含 R-18 关键词。
func IsR18(s string) bool {
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)
	for _, keyword := range r18Keywords {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}

// RemoveR18Keywords 从关键词中移除独立的 R-18 词（按空格分词，仅删完全匹配项）。
func RemoveR18Keywords(keyword string) string {
	if keyword == "" {
		return keyword
	}
	words := strings.Fields(keyword)
	result := make([]string, 0, len(words))
	for _, word := range words {
		lowerWord := strings.ToLower(word)
		if lowerWord != "r-18" && lowerWord != "r18" && lowerWord != "r_18" {
			result = append(result, word)
		}
	}
	return strings.Join(result, " ")
}

func hasR18Tag(tags []string) bool {
	for _, tag := range tags {
		if IsR18(tag) {
			return true
		}
	}
	return false
}

func extractTagNames(tags []model.TagsEntity) []string {
	tagNames := make([]string, 0, len(tags))
	for _, tag := range tags {
		tagNames = append(tagNames, tag.Name)
	}
	return tagNames
}

// PageURL 将原图地址模板中的页码替换为指定页。
// 例如 "..._p0.jpg" 在 pageNum=2 时返回 "..._p2.jpg"。
func PageURL(originalURL string, pageNum int) string {
	u, err := url.Parse(originalURL)
	if err != nil {
		return originalURL
	}

	pathParts := strings.Split(u.Path, "/")
	fileName := pathParts[len(pathParts)-1]
	parts := strings.Split(fileName, "_")
	if len(parts) < 2 {
		return originalURL
	}

	pageAndExt := strings.SplitN(parts[1], ".", 2)
	if len(pageAndExt) < 2 {
		return originalURL
	}
	parts[1] = fmt.Sprintf("p%d.%s", pageNum, pageAndExt[1])

	pathParts[len(pathParts)-1] = strings.Join(parts, "_")
	u.Path = strings.Join(pathParts, "/")
	return u.String()
}

// convertToIllustInfo 将 app-api 返回的插画实体转换为数据库缓存结构。
func convertToIllustInfo(raw *model.IllustsEntity) *model.IllustInfo {
	tagNames := extractTagNames(raw.Tags)

	jsonTags, err := json.Marshal(tagNames)
	if err != nil {
		jsonTags = []byte("[]")
	}

	keyword := ""
	if len(tagNames) > 0 {
		keyword = tagNames[0] // 默认取第一个标签，调用方可覆盖
	}

	originalImageURL := raw.MetaSinglePage.OriginalImageURL
	if originalImageURL == "" && len(raw.MetaPages) > 0 {
		originalImageURL = raw.MetaPages[0].ImageURLs.Original
	}

	return &model.IllustInfo{
		PID:         raw.ID,
		UID:         raw.User.ID,
		Keyword:     keyword,
		Title:       raw.Title,
		Caption:     raw.Caption,
		AuthorName:  raw.User.Name,
		ImageURL:    raw.ImageURLs.Large,
		OriginalURL: originalImageURL,
		R18:         hasR18Tag(tagNames),
		Bookmarks:   raw.TotalBookmarks,
		TotalView:   raw.TotalView,
		CreateDate:  raw.CreateDate,
		PageCount:   raw.PageCount,
		Tags:        jsonTags,
	}
}
