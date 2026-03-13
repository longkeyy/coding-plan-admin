package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// openAICompatAdapter handles providers with OpenAI-compatible APIs:
// Aliyun Qwen, ByteDance Doubao, MiniMax
type openAICompatAdapter struct {
	baseURL      string
	apiKey       string
	models       []string
	extraHeaders map[string]string
	forceModel   string
	forceUserID  string
}

func newOpenAICompatAdapter(baseURL, apiKey string, models []string, extraHeaders map[string]string, forceModel, forceUserID string) ProviderAdapter {
	return &openAICompatAdapter{baseURL: baseURL, apiKey: apiKey, models: models, extraHeaders: extraHeaders, forceModel: forceModel, forceUserID: forceUserID}
}

func (a *openAICompatAdapter) ChatCompletion(ctx context.Context, req *ChatCompletionRequest, w http.ResponseWriter) (*UsageResult, error) {
	if a.forceModel != "" {
		copy := *req
		copy.Model = a.forceModel
		req = &copy
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	if a.forceUserID != "" {
		body = ReplaceUserID(body, a.forceUserID)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+a.apiKey)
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

	// Copy status code and headers
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)

	if req.Stream {
		// Stream passthrough: capture tail to extract usage from final SSE chunk
		cw := NewCapturingWriter(w)
		_, _ = io.Copy(cw, resp.Body)
		if u := ParseStreamUsage(cw.Buf()); u != nil {
			return u, nil
		}
		return &UsageResult{}, nil
	}

	// Non-streaming: read body, parse usage, write response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	_, _ = w.Write(respBody)
	return parseUsageFromBody(respBody), nil
}

func (a *openAICompatAdapter) ListModels(ctx context.Context) ([]string, error) {
	if len(a.models) > 0 {
		return a.models, nil
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+a.apiKey)

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	models := make([]string, len(result.Data))
	for i, m := range result.Data {
		models[i] = m.ID
	}
	return models, nil
}

func (a *openAICompatAdapter) Test(ctx context.Context) error {
	// Use a minimal chat completion to test connectivity.
	// Some providers (e.g. Aliyun Coding Plan) don't expose GET /models.
	model := "gpt-3.5-turbo"
	if len(a.models) > 0 {
		model = a.models[0]
	}
	testReq := &ChatCompletionRequest{
		Model:    model,
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
		Stream:   false,
	}
	body, _ := json.Marshal(testReq)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Authorization", "Bearer "+a.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("provider returned %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}
