package v1

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/middleware"

	"github.com/google/uuid"
)

func (a *API) GetUserStatus(c *gin.Context) {
	userIDParam := c.Param("id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	requestUserID := middleware.GetUserID(c.Request.Context())
	if requestUserID != userID.String() {
		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
		return
	}

	limit := model.TransactionsLimit
	page := 1

	if limitStr := c.Query("limit"); limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil || parsedLimit <= 0 || parsedLimit > model.MaxTransactionsLimit {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid limit parameter (must be between 1 and %d)", model.MaxTransactionsLimit)})
			return
		}
		limit = parsedLimit
	}

	if pageStr := c.Query("page"); pageStr != "" {
		parsedPage, err := strconv.Atoi(pageStr)
		if err != nil || parsedPage < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page parameter (must be >= 1)"})
			return
		}
		page = parsedPage
	}

	offset := (page - 1) * limit

	status, err := a.userService.GetUserStatus(c.Request.Context(), userID, limit, offset)
	if err != nil {
		a.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, status)
}
