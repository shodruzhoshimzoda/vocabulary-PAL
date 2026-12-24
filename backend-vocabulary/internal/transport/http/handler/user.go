package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

const (
	sessionCookie  = "session"
	userContextKey = "user"
)

type AuthService interface {
	Register(ctx context.Context, email, password, userAgent string) (domain.User, string, error)
	Login(ctx context.Context, email, password, userAgent string) (domain.User, string, error)
	Logout(ctx context.Context, token string) error
	Authenticate(ctx context.Context, token string) (domain.User, error)
}

type AuthHandler struct {
	auth         AuthService
	log          *slog.Logger
	cookieSecure bool
	sessionTTL   time.Duration
	limiter      *rateLimiter
}

// rateLimit -  how many login/register attempts from one address per minute. 0 = no limit.
func NewAuthHandler(auth AuthService, log *slog.Logger, cookieSecure bool, sessionTTL time.Duration, rateLimit int) *AuthHandler {
	return &AuthHandler{
		auth:         auth,
		log:          log,
		cookieSecure: cookieSecure,
		sessionTTL:   sessionTTL,
		limiter:      newRateLimiter(rateLimit, time.Minute),
	}
}

// CredentialsRequest - body of POST /api/auth/register and POST /api/auth/login.
type CredentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UserResponse - the signed-in user. Token is set only for clients that ask for it
// with the header "X-Auth-Mode: token" (mobile app, browser extension); the website uses a cookie.
type UserResponse struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Token string    `json:"token,omitempty"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var in CredentialsRequest
	if !bindJSON(c, &in) {
		return
	}
	user, token, err := h.auth.Register(c.Request.Context(), in.Email, in.Password, userAgent(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.respond(c, http.StatusCreated, user, token)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var in CredentialsRequest
	if !bindJSON(c, &in) {
		return
	}
	user, token, err := h.auth.Login(c.Request.Context(), in.Email, in.Password, userAgent(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	h.respond(c, http.StatusOK, user, token)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if token := tokenFromRequest(c); token != "" {
		if err := h.auth.Logout(c.Request.Context(), token); err != nil {
			h.log.Error("logout", "err", err)
		}
	}
	h.setCookie(c, "", -1) // delete cookie in browser
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, _ := CurrentUser(c)
	c.JSON(http.StatusOK, UserResponse{ID: user.ID, Email: user.Email})
}

// Require is a middleware: lets only signed-in users through and remembers who they are.
func (h *AuthHandler) Require() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := tokenFromRequest(c)
		if token == "" {
			unauthorized(c)
			return
		}

		user, err := h.auth.Authenticate(c.Request.Context(), token)
		if errors.Is(err, domain.ErrUnauthorized) {
			unauthorized(c)
			return
		}
		if err != nil {
			h.log.Error("authenticate", "err", err)
			errorJSON(c, http.StatusInternalServerError, "internal", "internal error")
			c.Abort()
			return
		}

		c.Set(userContextKey, user)
		c.Next()
	}
}

// RateLimit is a middleware that limits login and registration attempts from one address.
func (h *AuthHandler) RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !h.limiter.allow(c.ClientIP() + "|" + c.FullPath()) {
			c.Header("Retry-After", strconv.Itoa(int(h.limiter.window.Seconds())))
			errorJSON(c, http.StatusTooManyRequests, "too_many_requests", "Слишком много попыток, подожди минуту")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CurrentUser returns the user that Require put into the request.
func CurrentUser(c *gin.Context) (domain.User, bool) {
	value, ok := c.Get(userContextKey)
	if !ok {
		return domain.User{}, false
	}
	user, ok := value.(domain.User)
	return user, ok
}

// currentUserID returns the id of the signed-in user. Use it only in handlers behind the Require middleware.
func currentUserID(c *gin.Context) uuid.UUID {
	user, _ := CurrentUser(c)
	return user.ID
}

func (h *AuthHandler) respond(c *gin.Context, status int, user domain.User, token string) {
	resp := UserResponse{ID: user.ID, Email: user.Email}
	if c.GetHeader("X-Auth-Mode") == "token" {
		resp.Token = token
	} else {
		h.setCookie(c, token, int(h.sessionTTL.Seconds()))
	}
	c.JSON(status, resp)
}

// HttpOnly: cookie is not accessible to JavaScript, so it can't be stolen by XSS.
func (h *AuthHandler) setCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) fail(c *gin.Context, err error) {
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
			"code":    "validation",
			"message": "invalid data",
			"fields":  ve.Fields,
		}})
	case errors.Is(err, domain.ErrInvalidCredentials):
		errorJSON(c, http.StatusUnauthorized, "invalid_credentials", "Неверный email или пароль")
	case errors.Is(err, domain.ErrEmailTaken):
		errorJSON(c, http.StatusConflict, "email_taken", "Этот email уже зарегистрирован")
	case errors.Is(err, domain.ErrRegistrationClosed):
		errorJSON(c, http.StatusForbidden, "registration_closed", "Регистрация закрыта")
	default:
		h.log.Error("auth error", "err", err)
		errorJSON(c, http.StatusInternalServerError, "internal", "internal error")
	}
}

func unauthorized(c *gin.Context) {
	errorJSON(c, http.StatusUnauthorized, "unauthorized", "Нужно войти в аккаунт")
	c.Abort()
}

// tokenFromRequest: first looks for "Authorization: Bearer ..."
func tokenFromRequest(c *gin.Context) string {
	if header := c.GetHeader("Authorization"); strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	if cookie, err := c.Cookie(sessionCookie); err == nil {
		return cookie
	}
	return ""
}

func userAgent(c *gin.Context) string {
	runes := []rune(c.Request.UserAgent())
	if len(runes) > 255 {
		runes = runes[:255]
	}
	return string(runes)
}

// sameOrigin is a middleware that rejects requests from other sites (CSRF protection).
func sameOrigin(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		origin := c.GetHeader("Origin")
		if origin == "" || origin == allowedOrigin {
			c.Next()
			return
		}
		if u, err := url.Parse(origin); err == nil && u.Host == c.Request.Host {
			c.Next()
			return
		}

		errorJSON(c, http.StatusForbidden, "forbidden_origin", "Запрос отклонён: он пришёл с другого сайта")
		c.Abort()
	}
}

// rateLimiter limits how many requests from one address are allowed per time window.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*bucket
}

type bucket struct {
	count   int
	resetAt time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{limit: limit, window: window, hits: map[string]*bucket{}}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if len(l.hits) > 10000 { // clean up old entries to avoid memory leak
		for k, b := range l.hits {
			if now.After(b.resetAt) {
				delete(l.hits, k)
			}
		}
	}

	b := l.hits[key]
	if b == nil || now.After(b.resetAt) {
		l.hits[key] = &bucket{count: 1, resetAt: now.Add(l.window)}
		return true
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	return true
}
