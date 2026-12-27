package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)
func NewRouter(h *WordHandler, collections *CollectionHandler, explain *ExplainHandler, auth *AuthHandler, log *slog.Logger, corsOrigin string) *gin.Engine {
	r := gin.New()
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"})
	r.Use(gin.Recovery(), requestLogger(log), cors(corsOrigin))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	api.Use(sameOrigin(corsOrigin))
	{
		
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", auth.RateLimit(), auth.Register)
			authGroup.POST("/login", auth.RateLimit(), auth.Login)
			authGroup.POST("/logout", auth.Logout)
			authGroup.GET("/me", auth.Require(), auth.Me)
		}

		
		private := api.Group("", auth.Require())
		{
			
		private.GET("/words", h.List)
		private.GET("/words/:id",h.Get)
		private.POST("/words", h.Create)
		private.PUT("/words/:id", h.Update)
		private.PUT("/words/:id/favorite", h.SetFavorite)
		private.DELETE("/words/:id", h.Delete)
		private.POST("/words/import", h.Import)
		private.POST("/words/sync", h.Sync)
		private.POST("/ai/explain", explain.Explain)

		private.GET("/collections", collections.List)
		private.POST("/collections", collections.Create)
		private.PUT("/collections/:id", collections.Update)
		private.DELETE("/collections/:id", collections.Delete)
		}
	}
	return r
}
func requestLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"ms", time.Since(start).Milliseconds(),
		)
	}
}

func cors(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}