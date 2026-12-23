// Package access is the single permission check (T1-Q02.2). Every route names its permission in the OpenAPI file.
package access

import (
	"context"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Permission is "resource.action", such as "orders.view" (BR-481, BR-483).
type Permission string

// Public marks a route that needs no sign-in.
const Public Permission = "public"

type Kind string

const (
	Organization Kind = "organization"
	Brand        Kind = "brand"
	Branch       Kind = "branch"
	Warehouse    Kind = "warehouse"
)

// Unit is one organization, brand, branch or warehouse. It is both the scope of a grant and the managing unit of a record (BR-522).
type Unit struct {
	Kind Kind
	ID   uuid.UUID
}

// Grant is one active role assignment. Grants are never merged with each other (BR-471).
type Grant struct {
	Role        string
	Permissions []Permission
	Scope       Unit
}

// Actor is the signed-in person in the selected organization.
type Actor struct {
	AccountID      uuid.UUID
	OrganizationID uuid.UUID
	Grants         []Grant
}

// ActorReader reads the actor of a request from the database on every call, so a revoked right ends at the next request.
type ActorReader interface {
	Actor(ctx context.Context, c *gin.Context) (Actor, error)
}

// Refusal describes a refused request for the log (BR-515).
type Refusal struct {
	Actor      Actor
	Permission Permission
	Reason     string
	RequestID  string
}

// Table maps "METHOD /path/:id" to the permission of that route.
type Table map[string]Permission

// FromSpec reads x-permission of every operation. It fails and names the route when one is missing.
func FromSpec(spec *openapi3.T, prefix string) (Table, error) {
	return Table{}, nil // stub
}

// CheckRoutes fails and names the route when the engine serves one that is not in the table.
func CheckRoutes(routes gin.RoutesInfo, table Table) error {
	return nil // stub
}

// Guard refuses a request unless the actor holds the permission of the route in some scope.
func Guard(table Table, actors ActorReader, onRefusal func(context.Context, Refusal)) gin.HandlerFunc {
	return func(c *gin.Context) { // stub: lets everything through
		if actor, err := actors.Actor(c.Request.Context(), c); err == nil {
			c.Set(actorKey, actor)
		}
		c.Next()
	}
}

const actorKey = "actor"

// ActorOf returns the actor that Guard checked.
func ActorOf(c *gin.Context) Actor {
	actor, _ := c.Get(actorKey)
	a, _ := actor.(Actor)
	return a
}

// Scopes returns the units in which the actor holds the permission.
func (a Actor) Scopes(p Permission) []Unit {
	return nil // stub
}

// Check decides about one record: nil when allowed, not_allowed when the actor may only see it, not_found otherwise.
func (a Actor) Check(p Permission, managing Unit) error {
	return nil // stub
}
