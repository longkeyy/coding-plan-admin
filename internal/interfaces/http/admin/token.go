package admin

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	tokenapp "github.com/longkeyy/coding-plan-admin/internal/application/token"
	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
)

type TokenHandler struct {
	svc *tokenapp.Service
}

func NewTokenHandler(svc *tokenapp.Service) *TokenHandler {
	return &TokenHandler{svc: svc}
}

// tokenView is the JSON response DTO with snake_case keys
type tokenView struct {
	ID              uint       `json:"id"`
	CreatedAt       time.Time  `json:"created_at"`
	Name            string     `json:"name"`
	Key             string     `json:"key"`
	QuotaRPM        int        `json:"quota_rpm"`
	QuotaMonthly    int64      `json:"quota_monthly"`
	UsedCalls       int64      `json:"used_calls"`
	UsedInputTok    int64      `json:"used_input_tok"`
	UsedOutputTok   int64      `json:"used_output_tok"`
	AllowedChannels token.IntSlice `json:"allowed_channels"`
	Status          int        `json:"status"`
	ExpiredAt       *time.Time `json:"expired_at"`
}

func toTokenView(t *token.Token) tokenView {
	return tokenView{
		ID:              t.ID,
		CreatedAt:       t.CreatedAt,
		Name:            t.Name,
		Key:             t.Key,
		QuotaRPM:        t.QuotaRPM,
		QuotaMonthly:    t.QuotaMonthly,
		UsedCalls:       t.UsedCalls,
		UsedInputTok:    t.UsedInputTok,
		UsedOutputTok:   t.UsedOutputTok,
		AllowedChannels: t.AllowedChannels,
		Status:          t.Status,
		ExpiredAt:       t.ExpiredAt,
	}
}

func (h *TokenHandler) List(c *gin.Context) {
	tokens, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	views := make([]tokenView, len(tokens))
	for i, t := range tokens {
		views[i] = toTokenView(t)
	}
	c.JSON(http.StatusOK, gin.H{"data": views})
}

func (h *TokenHandler) Create(c *gin.Context) {
	var req struct {
		Name            string  `json:"name" binding:"required"`
		QuotaRPM        int     `json:"quota_rpm"`
		QuotaMonthly    int64   `json:"quota_monthly"`
		AllowedChannels []uint  `json:"allowed_channels"`
		ExpiredAt       *string `json:"expired_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var expiredAt *time.Time
	if req.ExpiredAt != nil && *req.ExpiredAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiredAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expired_at format, use RFC3339"})
			return
		}
		expiredAt = &t
	}

	tok, err := h.svc.Create(c.Request.Context(), tokenapp.CreateInput{
		Name:            req.Name,
		QuotaRPM:        req.QuotaRPM,
		QuotaMonthly:    req.QuotaMonthly,
		AllowedChannels: req.AllowedChannels,
		ExpiredAt:       expiredAt,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, toTokenView(tok))
}

func (h *TokenHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		Name            string  `json:"name" binding:"required"`
		QuotaRPM        int     `json:"quota_rpm"`
		QuotaMonthly    int64   `json:"quota_monthly"`
		AllowedChannels []uint  `json:"allowed_channels"`
		ExpiredAt       *string `json:"expired_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var expiredAt *time.Time
	if req.ExpiredAt != nil && *req.ExpiredAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiredAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expired_at format"})
			return
		}
		expiredAt = &t
	}

	tok, err := h.svc.Update(c.Request.Context(), uint(id), tokenapp.CreateInput{
		Name:            req.Name,
		QuotaRPM:        req.QuotaRPM,
		QuotaMonthly:    req.QuotaMonthly,
		AllowedChannels: req.AllowedChannels,
		ExpiredAt:       expiredAt,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toTokenView(tok))
}

func (h *TokenHandler) Delete(c *gin.Context) {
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
