package aireply

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/FloatTech/floatbox/binary"
)

// ChatGPT GPT回复类
type ChatGPT struct {
	u string
	k string
	m string
	b []string
}

// chatGPTResponseBody 响应体
type chatGPTResponseBody struct {
	ID      string                   `json:"id"`
	Object  string                   `json:"object"`
	Created int                      `json:"created"`
	Model   string                   `json:"model"`
	Choices []map[string]interface{} `json:"choices"`
	Usage   map[string]interface{}   `json:"usage"`
}

// chatGPTRequestBody 请求体
type chatGPTRequestBody struct {
	Model            string  `json:"model"`
	Prompt           string  `json:"prompt"`
	MaxTokens        int     `json:"max_tokens"`
	Temperature      float32 `json:"temperature"`
	TopP             int     `json:"top_p"`
	FrequencyPenalty int     `json:"frequency_penalty"`
	PresencePenalty  int     `json:"presence_penalty"`
}

const (
	// ChatGPTURL api地址
	ChatGPTURL = "https://api.openai.com/v1/"
	// DefaultChatGPTModel 默认补全模型
	DefaultChatGPTModel = "text-davinci-003"
)

// NewChatGPT ...
func NewChatGPT(u, key string, banwords ...string) *ChatGPT {
	return NewChatGPTModel(u, key, DefaultChatGPTModel, banwords...)
}

// NewChatGPTModel 使用自定义 API 地址与模型创建 ChatGPT 客户端（#38）
func NewChatGPTModel(u, key, model string, banwords ...string) *ChatGPT {
	if u == "" {
		u = ChatGPTURL
	}
	if model == "" {
		model = DefaultChatGPTModel
	}
	return &ChatGPT{u: u, k: key, m: model, b: banwords}
}

// String ...
func (*ChatGPT) String() string {
	return "ChatGPT"
}

// Talk 取得带 CQ 码的回复消息
func (c *ChatGPT) Talk(_ int64, msg, _ string) string {
	replystr := chat(msg, c.k, c.u, c.m)
	for _, w := range c.b {
		if strings.Contains(replystr, w) {
			return "ERROR: 回复可能含有敏感内容"
		}
	}
	return replystr
}

// TalkPlain 取得回复消息
func (c *ChatGPT) TalkPlain(_ int64, msg, nickname string) string {
	return c.Talk(0, msg, nickname)
}

func chat(msg string, apiKey string, url string, model string) string {
	requestBody := newChatGPTRequestBody(msg, model)
	requestData := binary.SelectWriter()
	defer binary.PutWriter(requestData)
	err := json.NewEncoder(requestData).Encode(&requestBody)
	if err != nil {
		return err.Error()
	}
	req, err := http.NewRequest("POST", url+"completions", (*bytes.Buffer)(requestData))
	if err != nil {
		return err.Error()
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	client := &http.Client{}
	response, err := client.Do(req)
	if err != nil {
		return err.Error()
	}
	defer response.Body.Close()
	var gptResponseBody chatGPTResponseBody
	err = json.NewDecoder(response.Body).Decode(&gptResponseBody)
	if err != nil {
		return err.Error()
	}
	if len(gptResponseBody.Choices) > 0 {
		for _, v := range gptResponseBody.Choices {
			return fmt.Sprint(v["text"])
		}
	}
	return ""
}

func newChatGPTRequestBody(msg, model string) chatGPTRequestBody {
	if model == "" {
		model = DefaultChatGPTModel
	}
	return chatGPTRequestBody{
		Model:            model,
		Prompt:           msg,
		MaxTokens:        2048,
		Temperature:      0.7,
		TopP:             1,
		FrequencyPenalty: 0,
		PresencePenalty:  0,
	}
}
