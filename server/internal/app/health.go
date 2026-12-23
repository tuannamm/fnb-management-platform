package app

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"fnb/server/internal/app/api"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/db"
)

type handlers struct{ db *db.DB }

func (h handlers) GetHealth(c *gin.Context) {
	if err := h.db.Ping(c.Request.Context()); err != nil {
		apierror.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, api.Health{Status: "ok", Time: time.Now().UTC()})
}
