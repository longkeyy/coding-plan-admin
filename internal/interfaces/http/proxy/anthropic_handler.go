package proxy

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	proxyapp "github.com/longkeyy/coding-plan-admin/internal/application/proxy"
	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
	"github.com/longkeyy/coding-plan-admin/internal/interfaces/http/middleware"
)

type AnthropicHandler struct {
	proxySvc *proxyapp.Service
}

func NewAnthropicHandler(proxySvc *proxyapp.Service) *AnthropicHandler {
	return &AnthropicHandler{proxySvc: proxySvc}
}

// Messages handles POST /anthropic/v1/messages
// Accepts Anthropic Messages API protocol and forwards to the channel's Anthropic-compatible endpoint.
func (h *AnthropicHandler) Messages(c *gin.Context) {
	tok, _ := c.Get(middleware.TokenKey)
	t, ok := tok.(*token.Token)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"message": "unauthorized", "type": "invalid_request_error"}})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "read request body: " + err.Error(), "type": "invalid_request_error"}})
		return
	}

	// Extract model to route to the right channel
	var reqBody struct {
		Model string `json:"model"`
	}
	_ = json.Unmarshal(body, &reqBody)

	ch, err := h.proxySvc.Route(c.Request.Context(), t, reqBody.Model)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	if ch.EffectiveAnthropicBaseURL() == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{
			"message": "selected channel has no Anthropic base URL configured",
			"type":    "server_error",
		}})
		return
	}

	h.proxySvc.ForwardAnthropic(
		c.Request.Context(),
		t, ch,
		body,
		c.Request.Header,
		c.Writer,
		c.ClientIP(),
		c.Request.UserAgent(),
	)
}

// CountTokens handles POST /anthropic/v1/messages/count_tokens?beta=true
// Returns a simple token count based on body length (approximate: 1 token ≈ 4 bytes).
func (h *AnthropicHandler) CountTokens(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "read request body: " + err.Error(), "type": "invalid_request_error"}})
		return
	}

	// Simple approximation: 1 token ≈ 4 bytes (character-based estimate)
	// This is a rough estimate; for production, use a proper tokenizer.
	inputTokens := len(body) / 4
	if inputTokens < 1 && len(body) > 0 {
		inputTokens = 1
	}

	c.JSON(http.StatusOK, gin.H{"input_tokens": inputTokens})
}
