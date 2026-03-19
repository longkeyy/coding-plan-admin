package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	proxyapp "github.com/longkeyy/coding-plan-admin/internal/application/proxy"
	"github.com/longkeyy/coding-plan-admin/internal/application/stats"
	"github.com/longkeyy/coding-plan-admin/internal/domain/usage"
)

type StatsHandler struct {
	svc      *stats.Service
	proxySvc *proxyapp.Service
}

func NewStatsHandler(svc *stats.Service, proxySvc *proxyapp.Service) *StatsHandler {
	return &StatsHandler{svc: svc, proxySvc: proxySvc}
}

func (h *StatsHandler) Overview(c *gin.Context) {
	s, err := h.svc.Overview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *StatsHandler) ByChannel(c *gin.Context) {
	s, err := h.svc.ByChannel(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": s})
}

func (h *StatsHandler) ByToken(c *gin.Context) {
	s, err := h.svc.ByToken(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": s})
}

func (h *StatsHandler) Inflight(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"inflight": h.proxySvc.Inflight()})
}

func (h *StatsHandler) Logs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	tokenID, _ := strconv.ParseUint(c.Query("token_id"), 10, 64)
	channelID, _ := strconv.ParseUint(c.Query("channel_id"), 10, 64)

	logs, total, err := h.svc.Logs(c.Request.Context(), usage.ListOptions{
		TokenID:   uint(tokenID),
		ChannelID: uint(channelID),
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":      logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
