package proxy

import (
	"context"
	"errors"
	"math/rand"
	"net/http"
	"time"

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

	adpt := adapter.NewAdapter(&chCopy)
	result, err := adpt.ChatCompletion(ctx, req, w)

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

	// Async usage logging
	go func() {
		bgCtx := context.Background()
		log := &usage.Log{
			TokenID:      tok.ID,
			ChannelID:    ch.ID,
			Model:        req.Model,
			RequestCount: 1,
			InputTokens:  inputTok,
			OutputTokens: outputTok,
			Duration:     duration,
			StatusCode:   statusCode,
			Error:        errMsg,
			IP:           ip,
			UserAgent:    userAgent,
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
