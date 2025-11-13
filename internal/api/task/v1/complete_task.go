package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"referral-rewards-system/internal/api/dto/task"
	"referral-rewards-system/pkg/middleware"

	"github.com/google/uuid"
)

func (a *API) CompleteTask(c *gin.Context) {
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

	var req task.CompleteTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	taskID, err := uuid.Parse(req.TaskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	if err := a.taskService.CompleteTask(c.Request.Context(), userID, taskID); err != nil {
		a.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task completed successfully"})
}
