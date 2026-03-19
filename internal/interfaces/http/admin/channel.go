package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	channelapp "github.com/longkeyy/coding-plan-admin/internal/application/channel"
	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
)

type ChannelHandler struct {
	svc *channelapp.Service
}

func NewChannelHandler(svc *channelapp.Service) *ChannelHandler {
	return &ChannelHandler{svc: svc}
}

func (h *ChannelHandler) List(c *gin.Context) {
	channels, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Mask API keys in response
	type ChannelView struct {
		ID               uint                 `json:"id"`
		Name             string               `json:"name"`
		Type             channel.ProviderType `json:"type"`
		TypeName         string               `json:"type_name"`
		BaseURL          string               `json:"base_url"`
		AnthropicBaseURL string               `json:"anthropic_base_url"`
		Models           channel.StringSlice  `json:"models"`
		ExtraHeaders     channel.HeaderMap    `json:"extra_headers"`
		ForceModel       string               `json:"force_model"`
		ForceUserID      string               `json:"force_user_id"`
		Priority         int                  `json:"priority"`
		Weight           int                  `json:"weight"`
		Status           int                  `json:"status"`
		TotalCalls       int64                `json:"total_calls"`
		TotalInputTok    int64                `json:"total_input_tok"`
		TotalOutputTok   int64                `json:"total_output_tok"`
	}
	views := make([]ChannelView, len(channels))
	for i, ch := range channels {
		views[i] = ChannelView{
			ID:               ch.ID,
			Name:             ch.Name,
			Type:             ch.Type,
			TypeName:         ch.Type.Name(),
			BaseURL:          ch.BaseURL,
			AnthropicBaseURL: ch.AnthropicBaseURL,
			Models:           ch.Models,
			ExtraHeaders:     ch.ExtraHeaders,
			ForceModel:       ch.ForceModel,
			ForceUserID:      ch.ForceUserID,
			Priority:         ch.Priority,
			Weight:           ch.Weight,
			Status:           ch.Status,
			TotalCalls:       ch.TotalCalls,
			TotalInputTok:    ch.TotalInputTok,
			TotalOutputTok:   ch.TotalOutputTok,
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": views})
}

func (h *ChannelHandler) Create(c *gin.Context) {
	var req struct {
		Name             string               `json:"name" binding:"required"`
		Type             channel.ProviderType `json:"type" binding:"required"`
		BaseURL          string               `json:"base_url"`
		AnthropicBaseURL string               `json:"anthropic_base_url"`
		APIKey           string               `json:"api_key" binding:"required"`
		Models           []string             `json:"models"`
		ExtraHeaders     map[string]string    `json:"extra_headers"`
		ForceModel       string               `json:"force_model"`
		ForceUserID      string               `json:"force_user_id"`
		Priority         int                  `json:"priority"`
		Weight           int                  `json:"weight"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ch, err := h.svc.Create(c.Request.Context(), channelapp.CreateInput{
		Name:             req.Name,
		Type:             req.Type,
		BaseURL:          req.BaseURL,
		AnthropicBaseURL: req.AnthropicBaseURL,
		APIKey:           req.APIKey,
		Models:           req.Models,
		ExtraHeaders:     req.ExtraHeaders,
		ForceModel:       req.ForceModel,
		ForceUserID:      req.ForceUserID,
		Priority:         req.Priority,
		Weight:           req.Weight,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": ch.ID, "name": ch.Name})
}

func (h *ChannelHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		Name             string               `json:"name" binding:"required"`
		Type             channel.ProviderType `json:"type" binding:"required"`
		BaseURL          string               `json:"base_url"`
		AnthropicBaseURL string               `json:"anthropic_base_url"`
		APIKey           string               `json:"api_key"`
		Models           []string             `json:"models"`
		ExtraHeaders     map[string]string    `json:"extra_headers"`
		ForceModel       string               `json:"force_model"`
		ForceUserID      string               `json:"force_user_id"`
		Priority         int                  `json:"priority"`
		Weight           int                  `json:"weight"`
		Status           *int                 `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ch, err := h.svc.Update(c.Request.Context(), uint(id), channelapp.CreateInput{
		Name:             req.Name,
		Type:             req.Type,
		BaseURL:          req.BaseURL,
		AnthropicBaseURL: req.AnthropicBaseURL,
		APIKey:           req.APIKey,
		Models:           req.Models,
		ExtraHeaders:     req.ExtraHeaders,
		ForceModel:       req.ForceModel,
		ForceUserID:      req.ForceUserID,
		Priority:         req.Priority,
		Weight:           req.Weight,
		Status:           req.Status,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": ch.ID, "name": ch.Name})
}

func (h *ChannelHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// SetStatus enables or disables a channel.
// PATCH /api/channels/:id/status  body: {"status": 0} or {"status": 1}
func (h *ChannelHandler) SetStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Status int `json:"status" binding:"oneof=0 1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.SetStatus(c.Request.Context(), uint(id), req.Status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (h *ChannelHandler) Test(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Test(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
