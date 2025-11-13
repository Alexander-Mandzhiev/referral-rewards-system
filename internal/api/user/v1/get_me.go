package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"referral-rewards-system/internal/api/dto/auth"
	"referral-rewards-system/pkg/middleware"

	"github.com/google/uuid"
)

func (a *API) GetMe(c *gin.Context) {
	userIDStr := middleware.GetUserID(c.Request.Context())
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := a.userService.GetBy(c.Request.Context(), userID)
	if err != nil {
		a.writeError(c, err)
		return
	}

	response := auth.UserResponse{
		ID:           user.ID.String(),
		Username:     user.Username,
		Email:        user.Email,
		Balance:      user.Balance,
		ReferralCode: user.ReferralCode,
	}

	c.JSON(http.StatusOK, response)
}
