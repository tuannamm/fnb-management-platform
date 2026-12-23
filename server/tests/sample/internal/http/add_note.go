package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/tests/sample/internal/service"
)

func (h handlers) addNote(c *gin.Context) {
	var input struct {
		Title    string      `json:"title"`
		Phone    string      `json:"phone"`
		UnitKind access.Kind `json:"unit_kind"`
		UnitID   uuid.UUID   `json:"unit_id"`
	}
	action, err := readAction(c, &input)
	if err != nil {
		apierror.Write(c, err)
		return
	}
	n, status, err := h.service.AddNote(c, access.ActorOf(c), action, service.NewNote{
		Title: input.Title, Phone: input.Phone, Unit: access.Unit{Kind: input.UnitKind, ID: input.UnitID},
	})
	answerNote(c, status, n, err)
}
