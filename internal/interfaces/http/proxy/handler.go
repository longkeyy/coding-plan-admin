package proxy

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	proxyapp "github.com/longkeyy/coding-plan-admin/internal/application/proxy"
	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
	"github.com/longkeyy/coding-plan-admin/internal/infrastructure/adapter"
	"github.com/longkeyy/coding-plan-admin/internal/interfaces/http/middleware"
)

type Handler struct {
	proxySvc    *proxyapp.Service
	channelRepo channel.Repository
}

func NewHandler(proxySvc *proxyapp.Service, channelRepo channel.Repository) *Handler {
	return &Handler{proxySvc: proxySvc, channelRepo: channelRepo}
}

func (h *Handler) ChatCompletion(c *gin.Context) {
	tok, _ := c.Get(middleware.TokenKey)
	t, ok := tok.(*token.Token)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"message": "unauthorized", "type": "invalid_request_error"}})
		return
	}

	var req adapter.ChatCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	ch, err := h.proxySvc.Route(c.Request.Context(), t, req.Model)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	// Set streaming headers before forwarding
	if req.Stream {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")
	}

	h.proxySvc.Forward(
		c.Request.Context(),
		t, ch, &req,
		c.Writer,
		c.Request.Header,
		c.ClientIP(),
		c.Request.UserAgent(),
	)
}

func (h *Handler) ListModels(c *gin.Context) {
	tok, _ := c.Get(middleware.TokenKey)
	t, _ := tok.(*token.Token)

	channels, err := h.channelRepo.ListEnabled(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Collect unique models from enabled channels that the token is allowed to use
	modelSet := make(map[string]bool)
	for _, ch := range channels {
		if t != nil && !t.CanUseChannel(ch.ID) {
			continue
		}
		for _, m := range ch.Models {
			modelSet[m] = true
		}
	}

	type ModelObj struct {
		ID      string `json:"id"`
		Object  string `json:"object"`
		Created int64  `json:"created"`
		OwnedBy string `json:"owned_by"`
	}
	models := make([]ModelObj, 0, len(modelSet))
	for m := range modelSet {
		models = append(models, ModelObj{
			ID:      m,
			Object:  "model",
			Created: 0,
			OwnedBy: "system",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"object": "list",
		"data":   models,
	})
}

// extractTokenUsageFromSSE is a helper for streaming responses that tries
// to parse usage from the final SSE data chunk.
func extractTokenUsageFromSSE(data []byte) (inputTok, outputTok int) {
	var resp struct {
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return 0, 0
	}
	return resp.Usage.PromptTokens, resp.Usage.CompletionTokens
}
