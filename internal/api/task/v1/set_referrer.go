package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"referral-rewards-system/internal/api/dto/task"
	"referral-rewards-system/pkg/middleware"

	"github.com/google/uuid"
)

func (a *API) SetReferrer(c *gin.Context) {
	requestUserID := middleware.GetUserID(c.Request.Context())
	if requestUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userID, err := uuid.Parse(requestUserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req task.SetReferrerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := a.referralService.SetReferrer(c.Request.Context(), userID, req.ReferralCode); err != nil {
		a.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Referrer set successfully"})
}
