package middleware

import (
	"errors"
	"net/http"
	"strings"

	"tameng-backend-go/internal/config"
	"tameng-backend-go/internal/services"

	"github.com/gin-gonic/gin"
)

func shouldUseSecureCookie(c *gin.Context, cfg *config.Config) bool {
	if cfg != nil && cfg.SessionCookieSecure {
		return true
	}
	if c.Request != nil && c.Request.TLS != nil {
		return true
	}
	return strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
}

func AuthRequired(authService *services.AuthService, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Prevent browser / proxy caching of authenticated responses (fixes BUG-002 / SEC-002)
		c.Header("Cache-Control", "no-store, no-cache, must-revalidate, private, max-age=0")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")

		var sessionToken string

		// 1. Check session cookie
		if cookie, err := c.Cookie(cfg.SessionCookieName); err == nil && cookie != "" {
			sessionToken = cookie
		}

		// 2. Check Authorization header (Bearer token)
		if sessionToken == "" {
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				sessionToken = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if sessionToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthenticated."})
			c.Abort()
			return
		}

		user, err := authService.GetUserBySession(c.Request.Context(), sessionToken)
		if err != nil || user == nil {
			if errors.Is(err, services.ErrAccountInactive) || errors.Is(err, services.ErrAccountLocked) {
				secure := shouldUseSecureCookie(c, cfg)
				c.SetCookie(cfg.SessionCookieName, "", -1, "/", "", secure, true)
				c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
				c.Abort()
				return
			}
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthenticated."})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Set("session_token", sessionToken)
		c.Next()
	}
}

// AuthOptional extracts user if session exists, but does not block unauthenticated requests.
func AuthOptional(authService *services.AuthService, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var sessionToken string
		if cookie, err := c.Cookie(cfg.SessionCookieName); err == nil && cookie != "" {
			sessionToken = cookie
		}
		if sessionToken == "" {
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				sessionToken = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}
		if sessionToken != "" {
			if user, err := authService.GetUserBySession(c.Request.Context(), sessionToken); err == nil && user != nil {
				c.Set("user", user)
				c.Set("session_token", sessionToken)
			}
		}
		c.Next()
	}
}
