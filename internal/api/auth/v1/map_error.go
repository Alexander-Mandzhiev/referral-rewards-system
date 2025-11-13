package v1

import (
	"errors"
	"net/http"

	"referral-rewards-system/internal/model"

	"github.com/gin-gonic/gin"
)

func (a *API) mapError(err error) (int, string) {
	if err == nil {
		return http.StatusInternalServerError, "Internal server error"
	}

	switch {
	case errors.Is(err, model.ErrUserNotFound):
		return http.StatusNotFound, "User not found"
	case errors.Is(err, model.ErrUserAlreadyExists), errors.Is(err, model.ErrUsernameAlreadyExists), errors.Is(err, model.ErrEmailAlreadyExists):
		return http.StatusConflict, err.Error()
	case errors.Is(err, model.ErrInvalidInput), errors.Is(err, model.ErrInvalidUserID):
		return http.StatusBadRequest, "Invalid input"
	default:
		if err.Error() == "invalid credentials" || err.Error() == "Invalid credentials" {
			return http.StatusUnauthorized, "Invalid credentials"
		}
		return http.StatusInternalServerError, "Internal server error"
	}
}

func (a *API) writeError(c *gin.Context, err error) {
	statusCode, message := a.mapError(err)
	c.JSON(statusCode, gin.H{"error": message})
}
