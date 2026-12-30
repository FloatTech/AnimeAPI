package aireply

import (
	"encoding/json"
	"testing"
)

// Regress https://github.com/FloatTech/AnimeAPI/issues/38
func TestNewChatGPTModelUsesCustomURLAndModel(t *testing.T) {
	c := NewChatGPTModel("https://example.com/v1/", "k", "gpt-3.5-turbo-instruct")
	if c.u != "https://example.com/v1/" {
		t.Fatalf("url=%q", c.u)
	}
	if c.m != "gpt-3.5-turbo-instruct" {
		t.Fatalf("model=%q", c.m)
	}
	body := newChatGPTRequestBody("hi", c.m)
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "gpt-3.5-turbo-instruct" {
		t.Fatalf("request model=%v", got["model"])
	}
	if got["prompt"] != "hi" {
		t.Fatalf("prompt=%v", got["prompt"])
	}
}

func TestNewChatGPTDefaults(t *testing.T) {
	c := NewChatGPT("", "k")
	if c.u != ChatGPTURL {
		t.Fatalf("default url=%q", c.u)
	}
	if c.m != DefaultChatGPTModel {
		t.Fatalf("default model=%q", c.m)
	}
	body := newChatGPTRequestBody("x", "")
	if body.Model != DefaultChatGPTModel {
		t.Fatalf("empty model fallback=%q", body.Model)
	}
}

func TestNewChatGPTModelEmptyFallsBack(t *testing.T) {
	c := NewChatGPTModel("", "k", "")
	if c.u != ChatGPTURL || c.m != DefaultChatGPTModel {
		t.Fatalf("got u=%q m=%q", c.u, c.m)
	}
}
