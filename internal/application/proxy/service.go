package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/tidwall/sjson"

	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
	"github.com/longkeyy/coding-plan-admin/internal/domain/usage"
	"github.com/longkeyy/coding-plan-admin/internal/infrastructure/adapter"
)

type Service struct {
	channelRepo channel.Repository
	tokenRepo   token.Repository
	usageRepo   usage.Repository
	channelSvc  ChannelDecrypter
}

// ChannelDecrypter decrypts API keys for channels
type ChannelDecrypter interface {
	Decrypt(encoded string) (string, error)
}

func NewService(
	channelRepo channel.Repository,
	tokenRepo token.Repository,
	usageRepo usage.Repository,
	channelSvc ChannelDecrypter,
) *Service {
	return &Service{
		channelRepo: channelRepo,
		tokenRepo:   tokenRepo,
		usageRepo:   usageRepo,
		channelSvc:  channelSvc,
	}
}

// Route selects the best channel for the given token and model
func (s *Service) Route(ctx context.Context, tok *token.Token, model string) (*channel.Channel, error) {
	channels, err := s.channelRepo.ListEnabled(ctx)
	if err != nil {
		return nil, err
	}

	// Filter by token's allowed channels and model support
	var candidates []*channel.Channel
	for _, ch := range channels {
		if !tok.CanUseChannel(ch.ID) {
			continue
		}
		if model != "" && !supportsModel(ch, model) {
			continue
		}
		candidates = append(candidates, ch)
	}

	if len(candidates) == 0 {
		// Fall back to any enabled channel
		candidates = channels
	}

	if len(candidates) == 0 {
		return nil, errors.New("no available channels")
	}

	return weightedRandom(candidates), nil
}

// Forward proxies the request to the selected channel
func (s *Service) Forward(
	ctx context.Context,
	tok *token.Token,
	ch *channel.Channel,
	req *adapter.ChatCompletionRequest,
	w http.ResponseWriter,
	ip, userAgent string,
) {
	start := time.Now()
	statusCode := http.StatusOK

	// Decrypt API key
	decryptedKey, err := s.channelSvc.Decrypt(ch.APIKey)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	chCopy := *ch
	chCopy.APIKey = decryptedKey

	// Capture request body for logging (marshal original req before adapter transforms it)
	reqBodyBytes, _ := json.Marshal(req)

	// Wrap writer to capture response bytes for logging
	cw := adapter.NewCapturingWriter(w)
	adpt := adapter.NewAdapter(&chCopy)
	result, err := adpt.ChatCompletion(ctx, req, cw)

	duration := int(time.Since(start).Milliseconds())
	errMsg := ""
	if err != nil {
		statusCode = http.StatusBadGateway
		errMsg = err.Error()
	}

	inputTok, outputTok := 0, 0
	if result != nil {
		inputTok = result.InputTokens
		outputTok = result.OutputTokens
	}

	respBodyStr := string(cw.Buf())

	// Async usage logging
	go func() {
		bgCtx := context.Background()
		log := &usage.Log{
			TokenID:        tok.ID,
			ChannelID:      ch.ID,
			Model:          req.Model,
			RequestCount:   1,
			InputTokens:    inputTok,
			OutputTokens:   outputTok,
			IsStream:       req.Stream,
			RequestPreview: requestPreview(req),
			RequestBody:    string(reqBodyBytes),
			ResponseBody:   respBodyStr,
			Duration:       duration,
			StatusCode:     statusCode,
			Error:          errMsg,
			IP:             ip,
			UserAgent:      userAgent,
		}
		_ = s.usageRepo.Save(bgCtx, log)
		_ = s.tokenRepo.IncrStats(bgCtx, tok.ID, 1, int64(inputTok), int64(outputTok))
		_ = s.channelRepo.IncrStats(bgCtx, ch.ID, 1, int64(inputTok), int64(outputTok))
	}()
}

// requestPreview returns a truncated preview of the first user message for logging.
func requestPreview(req *adapter.ChatCompletionRequest) string {
	for _, msg := range req.Messages {
		if msg.Role == "user" {
			content := fmt.Sprintf("%v", msg.Content)
			if len(content) > 200 {
				return content[:200] + "..."
			}
			return content
		}
	}
	return ""
}

// ForwardAnthropic proxies an Anthropic Messages API request to the channel's Anthropic endpoint.
// The body should be the raw JSON request body. The method handles both streaming and non-streaming.
func (s *Service) ForwardAnthropic(
	ctx context.Context,
	tok *token.Token,
	ch *channel.Channel,
	body []byte,
	incomingHeaders http.Header,
	w http.ResponseWriter,
	ip, userAgent string,
) {
	start := time.Now()
	statusCode := http.StatusOK

	targetBase := ch.EffectiveAnthropicBaseURL()
	if targetBase == "" {
		http.Error(w, `{"error":{"message":"channel has no Anthropic base URL configured","type":"server_error"}}`, http.StatusServiceUnavailable)
		return
	}

	decryptedKey, err := s.channelSvc.Decrypt(ch.APIKey)
	if err != nil {
		http.Error(w, `{"error":{"message":"internal error","type":"server_error"}}`, http.StatusInternalServerError)
		return
	}

	// Apply channel-level body transformations
	if ch.ForceModel != "" {
		if b, err := sjson.SetBytes(body, "model", ch.ForceModel); err == nil {
			body = b
		}
	}
	if ch.ForceUserID != "" {
		body = adapter.ReplaceUserID(body, ch.ForceUserID)
	}

	targetURL := strings.TrimRight(targetBase, "/") + "/v1/messages"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		http.Error(w, `{"error":{"message":"create request failed","type":"server_error"}}`, http.StatusInternalServerError)
		return
	}

	// Forward headers from client, skip auth headers we'll override
	for key, vals := range incomingHeaders {
		lower := strings.ToLower(key)
		if lower == "x-api-key" || lower == "authorization" || lower == "host" || lower == "content-length" {
			continue
		}
		for _, v := range vals {
			httpReq.Header.Add(key, v)
		}
	}
	// Set both auth headers: Anthropic standard (x-api-key) and OpenAI-compat (Authorization: Bearer)
	// Providers vary in which they accept on their Anthropic-compatible endpoints
	httpReq.Header.Set("x-api-key", decryptedKey)
	httpReq.Header.Set("Authorization", "Bearer "+decryptedKey)
	httpReq.Header.Set("Content-Type", "application/json")
	// Apply channel-level custom headers (overrides defaults above if key matches)
	for k, v := range ch.ExtraHeaders {
		if v == "" {
			httpReq.Header.Del(k)
		} else {
			httpReq.Header.Set(k, v)
		}
	}

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		http.Error(w, `{"error":{"message":"upstream request failed","type":"server_error"}}`, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	statusCode = resp.StatusCode

	// Copy response headers
	for key, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(key, v)
		}
	}
	w.WriteHeader(statusCode)

	// Extract model from (possibly transformed) request body
	var bodyParsed struct {
		Model string `json:"model"`
	}
	_ = json.Unmarshal(body, &bodyParsed)

	var inputTok, outputTok int
	var respBodyStr string

	isStream := strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream")
	if isStream {
		cw := adapter.NewCapturingWriter(w)
		_, _ = io.Copy(cw, resp.Body)
		respBodyStr = string(cw.Buf())
		if u := adapter.ParseStreamUsage(cw.Buf()); u != nil {
			inputTok = u.InputTokens
			outputTok = u.OutputTokens
		}
	} else {
		respBody, _ := io.ReadAll(resp.Body)
		_, _ = w.Write(respBody)
		respBodyStr = string(respBody)
		// Parse Anthropic non-streaming response usage format
		var anthropicResp struct {
			Usage struct {
				InputTokens              int `json:"input_tokens"`
				OutputTokens             int `json:"output_tokens"`
				CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
				CacheReadInputTokens     int `json:"cache_read_input_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(respBody, &anthropicResp); err == nil {
			outputTok = anthropicResp.Usage.OutputTokens
			inputTok = anthropicResp.Usage.InputTokens +
				anthropicResp.Usage.CacheCreationInputTokens +
				anthropicResp.Usage.CacheReadInputTokens
		}
	}

	duration := int(time.Since(start).Milliseconds())
	model := bodyParsed.Model

	// Extract preview from first user message in Anthropic format
	var preview string
	var anthropicBody struct {
		Messages []struct {
			Role    string `json:"role"`
			Content any    `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(body, &anthropicBody); err == nil {
		for _, msg := range anthropicBody.Messages {
			if msg.Role == "user" {
				content := fmt.Sprintf("%v", msg.Content)
				if len(content) > 200 {
					content = content[:200] + "..."
				}
				preview = content
				break
			}
		}
	}

	go func() {
		bgCtx := context.Background()
		log := &usage.Log{
			TokenID:        tok.ID,
			ChannelID:      ch.ID,
			Model:          model,
			RequestCount:   1,
			InputTokens:    inputTok,
			OutputTokens:   outputTok,
			IsStream:       isStream,
			RequestPreview: preview,
			RequestBody:    string(body),
			ResponseBody:   respBodyStr,
			Duration:       duration,
			StatusCode:     statusCode,
			IP:             ip,
			UserAgent:      userAgent,
		}
		_ = s.usageRepo.Save(bgCtx, log)
		_ = s.tokenRepo.IncrStats(bgCtx, tok.ID, 1, int64(inputTok), int64(outputTok))
		_ = s.channelRepo.IncrStats(bgCtx, ch.ID, 1, int64(inputTok), int64(outputTok))
	}()
}

func supportsModel(ch *channel.Channel, model string) bool {
	if len(ch.Models) == 0 {
		return true
	}
	for _, m := range ch.Models {
		if m == model {
			return true
		}
	}
	return false
}

// weightedRandom selects a channel using weighted random selection
func weightedRandom(channels []*channel.Channel) *channel.Channel {
	totalWeight := 0
	for _, ch := range channels {
		w := ch.Weight
		if w <= 0 {
			w = 1
		}
		totalWeight += w
	}

	r := rand.Intn(totalWeight)
	for _, ch := range channels {
		w := ch.Weight
		if w <= 0 {
			w = 1
		}
		r -= w
		if r < 0 {
			return ch
		}
	}
	return channels[0]
}
