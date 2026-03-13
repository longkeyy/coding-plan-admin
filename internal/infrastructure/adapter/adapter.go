package adapter

import (
	"context"
	"encoding/json"
	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"net/http"
)

// ChatMessage is an OpenAI-compatible message
type ChatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// ChatCompletionRequest is OpenAI-compatible
type ChatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	// Optional parameters
	MaxTokens   *int     `json:"max_tokens,omitempty"`
	Temperature *float64 `json:"temperature,omitempty"`
	TopP        *float64 `json:"top_p,omitempty"`
}

// UsageResult holds token usage extracted from the response
type UsageResult struct {
	InputTokens  int
	OutputTokens int
}

// ProviderAdapter is the core interface all provider adapters must implement
type ProviderAdapter interface {
	// ChatCompletion forwards a chat completion request.
	// Handles both streaming and non-streaming, writing response directly to w.
	ChatCompletion(ctx context.Context, req *ChatCompletionRequest, w http.ResponseWriter) (*UsageResult, error)
	// ListModels returns available model names from the provider
	ListModels(ctx context.Context) ([]string, error)
	// Test checks connectivity with the provider
	Test(ctx context.Context) error
}

// NewAdapter creates the appropriate adapter for the given channel
func NewAdapter(ch *channel.Channel) ProviderAdapter {
	baseURL := ch.EffectiveBaseURL()
	apiKey := ch.APIKey

	switch ch.Type {
	case channel.ProviderAliyun:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models)
	case channel.ProviderByteDance:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models)
	case channel.ProviderMiniMax:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models)
	case channel.ProviderZhipu:
		return newZhipuAdapter(baseURL, apiKey, ch.Models)
	case channel.ProviderBaidu:
		return newBaiduAdapter(baseURL, apiKey, ch.Models)
	default:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models)
	}
}

// parseUsageFromBody extracts token usage from an OpenAI-format response body
func parseUsageFromBody(body []byte) *UsageResult {
	var resp struct {
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return &UsageResult{}
	}
	return &UsageResult{
		InputTokens:  resp.Usage.PromptTokens,
		OutputTokens: resp.Usage.CompletionTokens,
	}
}
