package http

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	channelapp "github.com/longkeyy/coding-plan-admin/internal/application/channel"
	proxyapp "github.com/longkeyy/coding-plan-admin/internal/application/proxy"
	statsapp "github.com/longkeyy/coding-plan-admin/internal/application/stats"
	tokenapp "github.com/longkeyy/coding-plan-admin/internal/application/token"
	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"github.com/longkeyy/coding-plan-admin/internal/domain/user"
	"github.com/longkeyy/coding-plan-admin/internal/interfaces/http/admin"
	"github.com/longkeyy/coding-plan-admin/internal/interfaces/http/middleware"
	proxyhttp "github.com/longkeyy/coding-plan-admin/internal/interfaces/http/proxy"
)

type Router struct {
	engine      *gin.Engine
	jwtSecret   string
	userRepo    user.Repository
	channelRepo channel.Repository
	channelSvc  *channelapp.Service
	tokenSvc    *tokenapp.Service
	statsSvc    *statsapp.Service
	proxySvc    *proxyapp.Service
}

func NewRouter(
	jwtSecret string,
	userRepo user.Repository,
	channelRepo channel.Repository,
	channelSvc *channelapp.Service,
	tokenSvc *tokenapp.Service,
	statsSvc *statsapp.Service,
	proxySvc *proxyapp.Service,
	webFS embed.FS,
) *gin.Engine {
	r := gin.Default()

	// Handlers
	userHandler := admin.NewUserHandler(userRepo, jwtSecret)
	channelHandler := admin.NewChannelHandler(channelSvc)
	tokenHandler := admin.NewTokenHandler(tokenSvc)
	statsHandler := admin.NewStatsHandler(statsSvc, proxySvc)
	proxyHandler := proxyhttp.NewHandler(proxySvc, channelRepo)
	anthropicHandler := proxyhttp.NewAnthropicHandler(proxySvc)

	// Public auth routes
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", userHandler.Login)
	}

	// Admin routes (JWT protected)
	api := r.Group("/api")
	api.Use(middleware.JWTAuth(jwtSecret))
	{
		api.GET("/auth/me", userHandler.Me)
		api.PUT("/auth/password", userHandler.ChangePassword)

		// Users
		users := api.Group("/users")
		{
			users.GET("", userHandler.List)
			users.POST("", userHandler.Create)
			users.DELETE("/:id", userHandler.Delete)
		}

		// Channels (providers)
		channels := api.Group("/channels")
		{
			channels.GET("", channelHandler.List)
			channels.POST("", channelHandler.Create)
			channels.PUT("/:id", channelHandler.Update)
			channels.DELETE("/:id", channelHandler.Delete)
			channels.PATCH("/:id/status", channelHandler.SetStatus)
			channels.POST("/:id/test", channelHandler.Test)
		}

		// Tokens (virtual keys)
		tokens := api.Group("/tokens")
		{
			tokens.GET("", tokenHandler.List)
			tokens.POST("", tokenHandler.Create)
			tokens.PUT("/:id", tokenHandler.Update)
			tokens.DELETE("/:id", tokenHandler.Delete)
		}

		// Stats
		statsGroup := api.Group("/stats")
		{
			statsGroup.GET("/inflight", statsHandler.Inflight)
			statsGroup.GET("/overview", statsHandler.Overview)
			statsGroup.GET("/channels", statsHandler.ByChannel)
			statsGroup.GET("/tokens", statsHandler.ByToken)
			statsGroup.GET("/logs", statsHandler.Logs)
		}
	}

	// OpenAI-compatible proxy API (virtual key auth)
	v1 := r.Group("/v1")
	v1.Use(middleware.APIKeyAuth(tokenSvc))
	{
		v1.POST("/chat/completions", proxyHandler.ChatCompletion)
		v1.GET("/models", proxyHandler.ListModels)
		v1.POST("/messages", anthropicHandler.Messages)
		v1.POST("/messages/count_tokens", anthropicHandler.CountTokens)
	}

	// Anthropic-compatible proxy API (virtual key auth)
	anthropic := r.Group("/anthropic")
	anthropic.Use(middleware.APIKeyAuth(tokenSvc))
	{
		anthropic.POST("/v1/messages", anthropicHandler.Messages)
		anthropic.POST("/v1/messages/count_tokens", anthropicHandler.CountTokens)
	}

	// Serve embedded web UI
	subFS, err := fs.Sub(webFS, "web")
	if err == nil {
		r.StaticFS("/ui", http.FS(subFS))
		r.GET("/", func(c *gin.Context) {
			c.Redirect(http.StatusMovedPermanently, "/ui/")
		})
	}

	return r
}
