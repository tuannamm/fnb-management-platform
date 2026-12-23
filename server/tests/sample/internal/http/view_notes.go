package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
)

func (h handlers) listNotes(c *gin.Context) {
	notes, err := h.service.ListNotes(c, access.ActorOf(c))
	if err != nil {
		apierror.Write(c, err)
		return
	}
	items := make([]note, len(notes))
	for i, n := range notes {
		items[i] = note{n.ID, n.Title, n.Phone}
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

func (h handlers) getNote(c *gin.Context) {
	id, err := recordID(c)
	if err != nil {
		apierror.Write(c, err)
		return
	}
	n, err := h.service.GetNote(c, access.ActorOf(c), id)
	answerNote(c, http.StatusOK, n, err)
}
