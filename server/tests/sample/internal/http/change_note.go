package http

import (
	"github.com/gin-gonic/gin"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
)

func (h handlers) editNote(c *gin.Context) {
	id, err := recordID(c)
	if err != nil {
		apierror.Write(c, err)
		return
	}
	var input struct {
		Title string `json:"title"`
	}
	action, err := readAction(c, &input)
	if err != nil {
		apierror.Write(c, err)
		return
	}
	n, status, err := h.service.EditNote(c, access.ActorOf(c), action, id, input.Title)
	answerNote(c, status, n, err)
}

func (h handlers) approveNote(c *gin.Context) {
	id, err := recordID(c)
	if err != nil {
		apierror.Write(c, err)
		return
	}
	action, err := readAction(c, nil)
	if err != nil {
		apierror.Write(c, err)
		return
	}
	n, status, err := h.service.ApproveNote(c, access.ActorOf(c), action, id)
	answerNote(c, status, n, err)
}
