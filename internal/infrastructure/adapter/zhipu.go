package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)


// zhipuAdapter handles Zhipu GLM API which uses JWT authentication
// Docs: https://open.bigmodel.cn/api/paas/v4
type zhipuAdapter struct {
	baseURL      string
	apiKey       string // format: "id.secret"
	models       []string
	extraHeaders map[string]string
	forceModel   string
	forceUserID  string
}

func newZhipuAdapter(baseURL, apiKey string, models []string, extraHeaders map[string]string, forceModel, forceUserID string) ProviderAdapter {
	return &zhipuAdapter{baseURL: baseURL, apiKey: apiKey, models: models, extraHeaders: extraHeaders, forceModel: forceModel, forceUserID: forceUserID}
}

// generateToken creates a JWT token for Zhipu API authentication
// Zhipu API key format: "{id}.{secret}"
func (a *zhipuAdapter) generateToken() (string, error) {
	parts := strings.SplitN(a.apiKey, ".", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid Zhipu API key format, expected 'id.secret'")
	}
	keyID, secret := parts[0], parts[1]

	now := time.Now()
	claims := jwt.MapClaims{
		"api_key":   keyID,
		"exp":       now.Add(time.Hour).Unix(),
		"timestamp": now.UnixMilli(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func (a *zhipuAdapter) ChatCompletion(ctx context.Context, req *ChatCompletionRequest, w http.ResponseWriter) (*UsageResult, error) {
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

	token, err := a.generateToken()
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Authorization", token) // no "Bearer" prefix for Zhipu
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
		cw := NewCapturingWriter(w)
		_, _ = io.Copy(cw, resp.Body)
		if u := ParseStreamUsage(cw.Buf()); u != nil {
			return u, nil
		}
		return &UsageResult{}, nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	_, _ = w.Write(respBody)
	return parseUsageFromBody(respBody), nil
}

func (a *zhipuAdapter) ListModels(ctx context.Context) ([]string, error) {
	if len(a.models) > 0 {
		return a.models, nil
	}
	return []string{"glm-4-plus", "glm-4.5", "glm-4.7"}, nil
}

func (a *zhipuAdapter) Test(ctx context.Context) error {
	jwtToken, err := a.generateToken()
	if err != nil {
		return err
	}
	model := "glm-4.7"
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
	httpReq.Header.Set("Authorization", jwtToken)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("zhipu returned %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}
