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
	case errors.Is(err, model.ErrTaskNotFound):
		return http.StatusNotFound, "Task not found"
	case errors.Is(err, model.ErrReferrerNotFound):
		return http.StatusNotFound, "Referrer not found"
	case errors.Is(err, model.ErrTaskNotActive):
		return http.StatusBadRequest, "Task is not active"
	case errors.Is(err, model.ErrTaskWaitingVerification):
		return http.StatusBadRequest, "Task waiting for verification"
	case errors.Is(err, model.ErrUserCannotBeOwnReferrer):
		return http.StatusBadRequest, "User cannot be their own referrer"
	case errors.Is(err, model.ErrCircularReferralLink):
		return http.StatusBadRequest, "Circular referral link detected"
	case errors.Is(err, model.ErrInvalidInput), errors.Is(err, model.ErrInvalidAmount), errors.Is(err, model.ErrInvalidUserID):
		return http.StatusBadRequest, "Invalid input"
	case errors.Is(err, model.ErrTaskAlreadyCompleted):
		return http.StatusConflict, "Task already completed"
	case errors.Is(err, model.ErrUserAlreadyHasReferrer):
		return http.StatusConflict, "User already has a referrer"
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
