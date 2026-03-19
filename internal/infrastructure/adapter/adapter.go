package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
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
	UserID      string   `json:"user_id,omitempty"` // pass-through for providers that use it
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

// normalizeBaseURL ensures the base URL ends with a version path like /v1.
// If the URL has no path (or just "/"), append "/v1".
func normalizeBaseURL(u string) string {
	// Strip trailing slash
	for len(u) > 0 && u[len(u)-1] == '/' {
		u = u[:len(u)-1]
	}
	// If URL ends with a host (no path segment starting with /v or /api),
	// assume OpenAI-style and append /v1
	if !containsVersionPath(u) {
		u += "/v1"
	}
	return u
}

func containsVersionPath(u string) bool {
	// Check if the path contains a version or API segment
	for _, seg := range []string{"/v1", "/v2", "/v3", "/v4", "/api/", "/paas/"} {
		if len(u) > len(seg) {
			idx := len(u) - len(seg)
			if u[idx:] == seg || containsSubstring(u, seg) {
				return true
			}
		}
	}
	return false
}

func containsSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// NewAdapter creates the appropriate adapter for the given channel
func NewAdapter(ch *channel.Channel) ProviderAdapter {
	baseURL := normalizeBaseURL(ch.EffectiveBaseURL())
	apiKey := ch.APIKey

	extra := map[string]string(ch.ExtraHeaders)
	forceModel := ch.ForceModel
	forceUserID := ch.ForceUserID

	switch ch.Type {
	case channel.ProviderAliyun:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models, extra, forceModel, forceUserID)
	case channel.ProviderByteDance:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models, extra, forceModel, forceUserID)
	case channel.ProviderMiniMax:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models, extra, forceModel, forceUserID)
	case channel.ProviderZhipu:
		return newZhipuAdapter(baseURL, apiKey, ch.Models, extra, forceModel, forceUserID)
	case channel.ProviderBaidu:
		return newBaiduAdapter(baseURL, apiKey, ch.Models, extra, forceModel, forceUserID)
	default:
		return newOpenAICompatAdapter(baseURL, apiKey, ch.Models, extra, forceModel, forceUserID)
	}
}

// CapturingWriter wraps an http.ResponseWriter and tees written bytes into a ring buffer.
// Used to capture the tail of a streaming SSE response for usage extraction.
type CapturingWriter struct {
	http.ResponseWriter
	buf    []byte
	maxCap int
}

// NewCapturingWriter creates a CapturingWriter that keeps up to 256KB of written bytes.
// This is large enough to capture full responses for logging while also supporting
// tail-scanning for SSE usage extraction via ParseStreamUsage.
func NewCapturingWriter(w http.ResponseWriter) *CapturingWriter {
	return &CapturingWriter{ResponseWriter: w, maxCap: 256 * 1024}
}

func (cw *CapturingWriter) Write(p []byte) (n int, err error) {
	n, err = cw.ResponseWriter.Write(p)
	cw.buf = append(cw.buf, p...)
	if len(cw.buf) > cw.maxCap {
		cw.buf = cw.buf[len(cw.buf)-cw.maxCap:]
	}
	return
}

// Flush forwards flush to the underlying writer if it supports it (required for SSE streaming).
func (cw *CapturingWriter) Flush() {
	if f, ok := cw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Buf returns the captured tail bytes.
func (cw *CapturingWriter) Buf() []byte { return cw.buf }

// ParseStreamUsage scans the tail of a streaming SSE response for usage data.
// Handles both OpenAI format (data: {...}) and Anthropic format (data:{...}).
// For Anthropic, usage is in the message_delta event and includes cache tokens.
func ParseStreamUsage(buf []byte) *UsageResult {
	lines := bytes.Split(buf, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		line := bytes.TrimSpace(lines[i])

		// Extract JSON after "data:" or "data: " prefix
		var data []byte
		if bytes.HasPrefix(line, []byte("data: ")) {
			data = line[6:]
		} else if bytes.HasPrefix(line, []byte("data:")) {
			data = bytes.TrimSpace(line[5:])
		} else {
			continue
		}

		if !bytes.Contains(data, []byte(`"usage"`)) {
			continue
		}

		// OpenAI format: top-level usage with prompt_tokens/completion_tokens
		var openaiChunk struct {
			Usage struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(data, &openaiChunk); err == nil {
			if openaiChunk.Usage.PromptTokens > 0 || openaiChunk.Usage.CompletionTokens > 0 {
				return &UsageResult{
					InputTokens:  openaiChunk.Usage.PromptTokens,
					OutputTokens: openaiChunk.Usage.CompletionTokens,
				}
			}
		}

		// Anthropic message_delta format: usage with input_tokens/output_tokens + cache fields
		var anthropicChunk struct {
			Type  string `json:"type"`
			Usage struct {
				InputTokens              int `json:"input_tokens"`
				OutputTokens             int `json:"output_tokens"`
				CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
				CacheReadInputTokens     int `json:"cache_read_input_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(data, &anthropicChunk); err == nil && anthropicChunk.Type == "message_delta" {
			out := anthropicChunk.Usage.OutputTokens
			// Total input = new input + cache write + cache read
			in := anthropicChunk.Usage.InputTokens +
				anthropicChunk.Usage.CacheCreationInputTokens +
				anthropicChunk.Usage.CacheReadInputTokens
			if in > 0 || out > 0 {
				return &UsageResult{InputTokens: in, OutputTokens: out}
			}
		}
	}
	return nil
}

// ApplyExtraHeaders applies the channel's ExtraHeaders to an outgoing request.
// A header value of "" removes the header; otherwise it sets/replaces it.
func ApplyExtraHeaders(req *http.Request, ch *channel.Channel) {
	for k, v := range ch.ExtraHeaders {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
}

// ReplaceUserID replaces the userid portion in user_XXXX_account__ pattern using gjson/sjson.
// Checks both top-level "user_id" and Anthropic-style "metadata.user_id".
// Example: "user_abc123_account__session_xyz" → "user_{forceUserID}_account__session_xyz"
func ReplaceUserID(body []byte, forceUserID string) []byte {
	const prefix = "user_"
	const marker = "_account_"

	for _, path := range []string{"metadata.user_id", "user_id"} {
		uid := gjson.GetBytes(body, path).String()
		if uid == "" {
			continue
		}
		if !strings.HasPrefix(uid, prefix) {
			continue
		}
		idx := strings.Index(uid[len(prefix):], marker)
		if idx < 0 {
			continue
		}
		newUID := prefix + forceUserID + uid[len(prefix)+idx:]
		result, err := sjson.SetBytes(body, path, newUID)
		if err != nil {
			continue
		}
		body = result
	}
	return body
}

// ModelRewriteWriter wraps an http.ResponseWriter and replaces occurrences of
// forcedModel with originalModel in every Write call. This ensures that when
// force_model is used, the client still sees the model name they requested.
// Safe for both non-streaming (single write) and SSE streaming (per-chunk writes).
type ModelRewriteWriter struct {
	http.ResponseWriter
	old []byte // forced model bytes to find
	new []byte // original model bytes to replace with
}

// NewModelRewriteWriter returns a writer that rewrites model names, or the
// original writer unchanged when no rewrite is needed.
func NewModelRewriteWriter(w http.ResponseWriter, forcedModel, originalModel string) http.ResponseWriter {
	if forcedModel == "" || originalModel == "" || forcedModel == originalModel {
		return w
	}
	return &ModelRewriteWriter{
		ResponseWriter: w,
		old:            []byte(`"model":"` + forcedModel + `"`),
		new:            []byte(`"model":"` + originalModel + `"`),
	}
}

func (mw *ModelRewriteWriter) Write(p []byte) (int, error) {
	replaced := bytes.ReplaceAll(p, mw.old, mw.new)
	// Also handle the case with a space after colon: "model": "xxx"
	oldSpaced := bytes.ReplaceAll(mw.old, []byte(`":"`), []byte(`": "`))
	newSpaced := bytes.ReplaceAll(mw.new, []byte(`":"`), []byte(`": "`))
	replaced = bytes.ReplaceAll(replaced, oldSpaced, newSpaced)
	n, err := mw.ResponseWriter.Write(replaced)
	if n != len(replaced) && err == nil {
		return len(p), nil
	}
	// Return original length to satisfy caller expectations
	return len(p), err
}

func (mw *ModelRewriteWriter) Flush() {
	if f, ok := mw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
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
