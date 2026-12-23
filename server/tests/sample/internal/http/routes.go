// Package http reads requests, calls the service and writes answers. It holds no business rule and no SQL.
package http

import (
	"encoding/json"
	"io"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/actionid"
	"fnb/server/internal/core/apierror"
	"fnb/server/tests/sample/internal/service"
)

type handlers struct{ service *service.Service }

// Register is the list of all routes of the module.
func Register(routes gin.IRoutes, s *service.Service) {
	h := handlers{s}
	routes.GET("/notes", h.listNotes)
	routes.GET("/notes/:id", h.getNote)
	routes.POST("/notes", h.addNote)
	routes.PATCH("/notes/:id", h.editNote)
	routes.POST("/notes/:id/approve", h.approveNote)
}

// note is the answer about one note.
type note struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Phone string    `json:"phone"`
}

func answerNote(c *gin.Context, status int, n service.Note, err error) {
	if err != nil {
		apierror.Write(c, err)
		return
	}
	c.JSON(status, note{n.ID, n.Title, n.Phone})
}

// recordID reads the id in the path. A malformed one gets the same answer as a missing record.
func recordID(c *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return id, apierror.NotFound
	}
	return id, nil
}

// readAction reads the body into input and describes the request for actionid.Run.
func readAction(c *gin.Context, input any) (actionid.Action, error) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return actionid.Action{}, apierror.InvalidInput
	}
	id, err := uuid.Parse(c.GetHeader("X-Action-Id"))
	if err != nil {
		return actionid.Action{}, apierror.InvalidInput
	}
	if input != nil && json.Unmarshal(body, input) != nil {
		return actionid.Action{}, apierror.InvalidInput
	}
	actor := access.ActorOf(c)
	return actionid.Action{ID: id, OrganizationID: actor.OrganizationID, AccountID: actor.AccountID, Operation: c.Request.Method + " " + c.Request.URL.Path, Content: body}, nil
}
