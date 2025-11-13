package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (a *API) GetActive(c *gin.Context) {
	tasks, err := a.taskService.GetActive(c.Request.Context())
	if err != nil {
		a.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, tasks)
}
