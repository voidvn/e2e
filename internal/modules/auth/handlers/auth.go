package handlers

import (
	"net/http"

	"s4s-backend/internal/modules/auth/dto"
	"s4s-backend/internal/modules/auth/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": 400})
		return
	}

	resp, err := h.authService.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": 400})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": 400})
		return
	}

	resp, err := h.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error(), "code": 401})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   resp,
		"status": "success",
	})
	//c.JSON(http.StatusOK, resp)
}

//func (h *AuthHandler) RefreshToken(c *gin.Context) {
//	var req struct {
//		RefreshToken string `json:"refresh_token" binding:"required"`
//	}
//
//	if err := c.ShouldBindJSON(&req); err != nil {
//		c.JSON(http.StatusBadRequest, gin.H{
//			"message": "refresh_token is required",
//			"code":    400,
//		})
//		return
//	}
//
//	// 2. Передаём в сервис — он проверит валидность, срок, чёрный список и т.д.
//	tokens, err := h.authService.RefreshToken(req.RefreshToken)
//	if err != nil {
//		// Сервис возвращает понятные ошибки
//		c.JSON(http.StatusUnauthorized, gin.H{
//			"message": err.Error(),
//			"code":    401,
//		})
//		return
//	}
//
//	// 3. Успешно — возвращаем новые токены
//	c.JSON(http.StatusOK, gin.H{
//		"status": "success",
//		"data": gin.H{
//			"access_token":  tokens.AccessToken,
//			"refresh_token": tokens.RefreshToken, // можно не возвращать, если не хочешь
//			"expires_in":    tokens.ExpiresIn,    // секунды до истечения access-токена
//			"token_type":    "Bearer",
//		},
//	})
//}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": 400})
		return
	}

	err := h.authService.ForgotPassword(&req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error(), "code": 404})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reset link sent to email"})
}
