package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)
func NewRouter(h *WordHandler, collections *CollectionHandler, explain *ExplainHandler, user *AuthHandler, log *slog.Logger, corsOrigin string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), requestLogger(log), cors(corsOrigin))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		api.GET("/words", h.List)
		api.GET("/words/:id",h.Get)
		api.POST("/words", h.Create)
		api.PUT("/words/:id", h.Update)
		api.PUT("/words/:id/favorite", h.SetFavorite)
		api.DELETE("/words/:id", h.Delete)
		api.POST("/words/import", h.Import)
		api.POST("/ai/explain", explain.Explain)

		api.GET("/collections", collections.List)
		api.POST("/collections", collections.Create)
		api.PUT("/collections/:id", collections.Update)
		api.DELETE("/collections/:id", collections.Delete)

		api.POST("/auth/signup", user.SignUp)
		api.POST("/auth/signin", user.SignIn)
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