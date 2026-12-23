package sample

import (
	"context"
	_ "embed"
	"net/http"
	"sync"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"fnb/server/internal/app"
	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/crypto"
	"fnb/server/internal/core/db"
)

// This file is for tests only. A real module has no such file, because app builds the server.

//go:embed openapi.yaml
var specFile []byte

// New builds the complete server with this module instead of the real ones.
func New(database *db.DB, keys *crypto.Keyring, actors access.ActorReader) (http.Handler, error) {
	spec, err := openapi3.NewLoader().LoadFromData(specFile)
	if err != nil {
		return nil, err
	}
	return app.NewEngine(spec, database, actors, func(r *gin.Engine) { Register(r.Group(app.Prefix), database, keys) })
}

// Actors is the list of signed-in people. The header X-Account names one. Tests may change grants at any time.
type Actors struct {
	mu     sync.Mutex
	people map[uuid.UUID]access.Actor
}

func (a *Actors) Set(actor access.Actor) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.people == nil {
		a.people = map[uuid.UUID]access.Actor{}
	}
	a.people[actor.AccountID] = actor
}

func (a *Actors) Actor(_ context.Context, c *gin.Context) (access.Actor, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id, _ := uuid.Parse(c.GetHeader("X-Account"))
	actor, ok := a.people[id]
	if !ok {
		return access.Actor{}, apierror.SignedOut
	}
	return actor, nil
}
