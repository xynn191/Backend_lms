package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xynn191/Backend_lms/internal/config"
	"github.com/xynn191/Backend_lms/internal/service"
)

const AuthCookieName = "veyora_token"

type AuthHandler struct {
	svc          service.AuthService
	jwtExpiresIn time.Duration
	cookieSecure bool
}

func NewAuthHandler(svc service.AuthService, cfg *config.Config) *AuthHandler {
	exp := 24 * time.Hour
	secure := false
	if cfg != nil {
		if cfg.JWTExpiresIn > 0 {
			exp = cfg.JWTExpiresIn
		}
		secure = cfg.CookieSecure
	}
	return &AuthHandler{
		svc:          svc,
		jwtExpiresIn: exp,
		cookieSecure: secure,
	}
}

// POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.svc.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     AuthCookieName,
		Value:    result.Token,
		Path:     "/",
		MaxAge:   int(h.jwtExpiresIn.Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil",
		"data":    result,
	})
}

// POST /api/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     AuthCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout berhasil",
	})
}

// GET /api/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.svc.GetProfile(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role.Name,
		},
	})
}
