package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"referral-rewards-system/internal/model"
)

func (a *API) mapError(err error) (int, string) {
	if err == nil {
		return http.StatusInternalServerError, "Internal server error"
	}

	switch {
	case errors.Is(err, model.ErrUserNotFound):
		return http.StatusNotFound, "User not found"
	case errors.Is(err, model.ErrInvalidInput), errors.Is(err, model.ErrInvalidUserID):
		return http.StatusBadRequest, "Invalid input"
	case errors.Is(err, model.ErrInternal):
		return http.StatusInternalServerError, "Internal server error"
	default:
		return http.StatusInternalServerError, "Internal server error"
	}
}

func (a *API) writeError(c *gin.Context, err error) {
	statusCode, message := a.mapError(err)
	c.JSON(statusCode, gin.H{"error": message})
}
