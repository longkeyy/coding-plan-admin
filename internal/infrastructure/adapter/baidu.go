package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// baiduAdapter handles Baidu ERNIE API.
//
// Two modes depending on apiKey format:
//   - AI Studio mode (recommended): apiKey is a plain access token (no colon).
//     base_url = https://aistudio.baidu.com/llm/lmapi/v3
//     Uses standard OpenAI-compatible Bearer auth.
//   - Qianfan OAuth2 mode (legacy): apiKey = "AK:SK".
//     base_url = https://aip.baidubce.com
//     Exchanges AK+SK for access_token via OAuth2.
type baiduAdapter struct {
	baseURL      string
	ak           string // Qianfan API Key (OAuth2 mode)
	sk           string // Qianfan Secret Key (OAuth2 mode)
	plainToken   string // AI Studio access token (Bearer mode)
	models       []string
	extraHeaders map[string]string
	forceModel   string
	forceUserID  string
	accessToken  string
	tokenExpiry  time.Time
	mu           sync.Mutex
}

func newBaiduAdapter(baseURL, apiKey string, models []string, extraHeaders map[string]string, forceModel, forceUserID string) ProviderAdapter {
	if strings.Contains(apiKey, ":") {
		// Qianfan OAuth2 mode: "AK:SK"
		parts := strings.SplitN(apiKey, ":", 2)
		return &baiduAdapter{baseURL: baseURL, ak: parts[0], sk: parts[1], models: models, extraHeaders: extraHeaders, forceModel: forceModel, forceUserID: forceUserID}
	}
	// AI Studio Bearer mode: plain access token
	return &baiduAdapter{baseURL: baseURL, plainToken: apiKey, models: models, extraHeaders: extraHeaders, forceModel: forceModel, forceUserID: forceUserID}
}

// getAccessToken fetches or refreshes the OAuth2 access token
func (a *baiduAdapter) getAccessToken(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.accessToken != "" && time.Now().Before(a.tokenExpiry) {
		return a.accessToken, nil
	}

	tokenURL := fmt.Sprintf("https://aip.baidubce.com/oauth/2.0/token?grant_type=client_credentials&client_id=%s&client_secret=%s", a.ak, a.sk)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, nil)
	if err != nil {
		return "", err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch access token: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.Error != "" {
		return "", fmt.Errorf("baidu oauth error: %s", result.Error)
	}

	a.accessToken = result.AccessToken
	a.tokenExpiry = time.Now().Add(time.Duration(result.ExpiresIn-60) * time.Second)
	return a.accessToken, nil
}

// modelEndpoint returns the Baidu API endpoint for a given model
func modelEndpoint(model string) string {
	endpoints := map[string]string{
		"ernie-4.5":   "completions_pro",
		"ernie-3.5":   "completions",
		"ernie-speed": "ernie_speed",
	}
	if ep, ok := endpoints[model]; ok {
		return ep
	}
	return "completions"
}

func (a *baiduAdapter) ChatCompletion(ctx context.Context, req *ChatCompletionRequest, w http.ResponseWriter) (*UsageResult, error) {
	if a.forceModel != "" {
		copy := *req
		copy.Model = a.forceModel
		req = &copy
	}
	// AI Studio mode: OpenAI-compatible, use plain Bearer token
	if a.plainToken != "" {
		return a.chatCompletionOpenAI(ctx, req, w)
	}
	// Qianfan OAuth2 mode: custom endpoint format
	return a.chatCompletionQianfan(ctx, req, w)
}

// chatCompletionOpenAI handles AI Studio mode (OpenAI-compatible)
func (a *baiduAdapter) chatCompletionOpenAI(ctx context.Context, req *ChatCompletionRequest, w http.ResponseWriter) (*UsageResult, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if a.forceUserID != "" {
		body = ReplaceUserID(body, a.forceUserID)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+a.plainToken)
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range a.extraHeaders {
		if v == "" {
			httpReq.Header.Del(k)
		} else {
			httpReq.Header.Set(k, v)
		}
	}

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)

	if req.Stream {
		_, _ = io.Copy(w, resp.Body)
		return &UsageResult{}, nil
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	_, _ = w.Write(respBody)
	return parseUsageFromBody(respBody), nil
}

// chatCompletionQianfan handles Qianfan OAuth2 mode
func (a *baiduAdapter) chatCompletionQianfan(ctx context.Context, req *ChatCompletionRequest, w http.ResponseWriter) (*UsageResult, error) {
	token, err := a.getAccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("get access token: %w", err)
	}

	baiduReq := map[string]any{
		"messages": req.Messages,
		"stream":   req.Stream,
	}
	body, err := json.Marshal(baiduReq)
	if err != nil {
		return nil, err
	}
	if a.forceUserID != "" {
		body = ReplaceUserID(body, a.forceUserID)
	}

	endpoint := modelEndpoint(req.Model)
	apiURL := fmt.Sprintf("%s/rpc/2.0/ai_custom/v1/wenxinworkshop/chat/%s?access_token=%s",
		a.baseURL, endpoint, url.QueryEscape(token))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range a.extraHeaders {
		if v == "" {
			httpReq.Header.Del(k)
		} else {
			httpReq.Header.Set(k, v)
		}
	}

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)

	if req.Stream {
		_, _ = io.Copy(w, resp.Body)
		return &UsageResult{}, nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var baiduResp struct {
		Result string `json:"result"`
		Usage  struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(respBody, &baiduResp); err != nil {
		_, _ = w.Write(respBody)
		return &UsageResult{}, nil
	}

	openaiResp := map[string]any{
		"object": "chat.completion",
		"model":  req.Model,
		"choices": []map[string]any{
			{"index": 0, "message": map[string]any{"role": "assistant", "content": baiduResp.Result}, "finish_reason": "stop"},
		},
		"usage": map[string]any{
			"prompt_tokens":     baiduResp.Usage.PromptTokens,
			"completion_tokens": baiduResp.Usage.CompletionTokens,
			"total_tokens":      baiduResp.Usage.PromptTokens + baiduResp.Usage.CompletionTokens,
		},
	}
	out, _ := json.Marshal(openaiResp)
	_, _ = w.Write(out)
	return &UsageResult{InputTokens: baiduResp.Usage.PromptTokens, OutputTokens: baiduResp.Usage.CompletionTokens}, nil
}

func (a *baiduAdapter) ListModels(ctx context.Context) ([]string, error) {
	if len(a.models) > 0 {
		return a.models, nil
	}
	return []string{"ernie-4.5", "ernie-x1", "ernie-4.0", "ernie-3.5-8k", "ernie-speed"}, nil
}

func (a *baiduAdapter) Test(ctx context.Context) error {
	if a.plainToken != "" {
		// AI Studio mode: just verify token is non-empty
		return nil
	}
	_, err := a.getAccessToken(ctx)
	return err
}
