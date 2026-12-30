package pixiv

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/FloatTech/floatbox/binary"
	"github.com/FloatTech/floatbox/math"
	"github.com/FloatTech/floatbox/process"
)

// CacheDir 图片本地缓存目录。
const CacheDir = "data/pixiv/"

func init() {
	if err := os.MkdirAll(CacheDir, 0755); err != nil {
		panic(err)
	}
}

// Illust 插画下载信息：包含各页原图地址及元数据。
type Illust struct {
	Pid         int64    `json:"pid"`
	Title       string   `json:"title"`
	Caption     string   `json:"caption"`
	Tags        []string `json:"tags"`
	ImageURLs   []string `json:"image_urls"` // 各页原图地址
	AgeLimit    string   `json:"age_limit"`
	CreatedTime string   `json:"created_time"`
	UserID      int64    `json:"user_id"`
	UserName    string   `json:"user_name"`
}

// Path 返回第 page 页图片的本地缓存路径。
func (i *Illust) Path(page int) string {
	u := i.ImageURLs[page]
	return CacheDir + u[strings.LastIndex(u, "/")+1:]
}

// DownloadToCache 多线程下载第 page 页到本地缓存路径。
func (i *Illust) DownloadToCache(page int) error {
	return i.Download(page, i.Path(page))
}

// Download 多线程分片下载第 page 页图片到 filepath。
// 已存在且大小一致的缓存文件会直接复用，避免重复下载。
func (i *Illust) Download(page int, path string) error {
	u := i.ImageURLs[page]

	// 命中缓存则跳过下载
	if fi, err := os.Stat(path); err == nil && fi.Size() > 0 {
		return nil
	}

	client := NewClient()
	contentLength, err := headContentLength(client.Client, u)
	if err != nil {
		return err
	}

	data, err := downloadRange(client.Client, u, contentLength)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	return f.Close()
}

// headContentLength 通过 HEAD 请求获取图片大小。
func headContentLength(client *http.Client, u string) (int64, error) {
	req, err := http.NewRequest(http.MethodHead, u, nil)
	if err != nil {
		return 0, err
	}
	setImageHeaders(req)

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return 0, &HTTPStatusError{StatusCode: resp.StatusCode, URL: u}
	}
	return strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
}

func setImageHeaders(req *http.Request) {
	req.Header.Set("Referer", webReferer)
	req.Header.Set("User-Agent", webUA)
	req.Header.Set("Cache-Control", "no-cache")
}

// downloadRange 按 64KB 分片并发下载，每片最多重试 3 次。
func downloadRange(client *http.Client, u string, contentLength int64) ([]byte, error) {
	const sliceCap int64 = 65536

	slices := make([][2]int64, 0, contentLength/sliceCap+1)
	for start := int64(0); start < contentLength; start += sliceCap {
		end := math.Min(start+sliceCap, contentLength)
		slices = append(slices, [2]int64{start, end})
	}

	chunks := make([][]byte, len(slices))
	errs := make(chan error, len(slices))
	var wg sync.WaitGroup
	for idx, s := range slices {
		wg.Add(1)
		go func(idx int, start, end int64) {
			defer wg.Done()
			data, err := downloadSlice(client, u, start, end)
			if err != nil {
				errs <- fmt.Errorf("分片 [%d,%d): %w", start, end, err)
				return
			}
			chunks[idx] = data
		}(idx, s[0], s[1])
	}
	wg.Wait()
	close(errs)

	var msg strings.Builder
	for err := range errs {
		msg.WriteString(err.Error())
		msg.WriteByte('&')
	}
	if msg.Len() > 0 {
		return nil, errors.New(msg.String()[:msg.Len()-1])
	}

	w := binary.SelectWriter()
	defer binary.PutWriter(w)
	for _, c := range chunks {
		if _, err := w.Write(c); err != nil {
			return nil, err
		}
	}
	return w.Bytes(), nil
}

// downloadSlice 下载单个分片，失败时最多重试 3 次。
func downloadSlice(client *http.Client, u string, start, end int64) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		setImageHeaders(req)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end-1))

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			process.SleepAbout1sTo2s()
			continue
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, end-start))
		_ = resp.Body.Close()
		if err != nil {
			lastErr = err
			process.SleepAbout1sTo2s()
			continue
		}
		return data, nil
	}
	return nil, lastErr
}
