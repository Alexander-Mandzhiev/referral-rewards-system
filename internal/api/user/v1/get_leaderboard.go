package v1

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"referral-rewards-system/internal/model"
)

func (a *API) GetLeaderboard(c *gin.Context) {
	limit := 10
	page := 1

	if limitStr := c.Query("limit"); limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil || parsedLimit <= 0 || parsedLimit > model.MaxLeaderboardLimit {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid limit parameter (must be between 1 and %d)", model.MaxLeaderboardLimit)})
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

	users, err := a.userService.GetLeaderboard(c.Request.Context(), limit, offset)
	if err != nil {
		a.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, users)
}
