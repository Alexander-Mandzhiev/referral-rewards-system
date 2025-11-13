package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"referral-rewards-system/internal/api/dto/auth"
)

func (a *API) Register(c *gin.Context) {
	var req auth.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := a.authService.Register(c.Request.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		a.writeError(c, err)
		return
	}

	response := auth.AuthResponse{
		Token: token,
	}

	c.JSON(http.StatusCreated, response)
}
