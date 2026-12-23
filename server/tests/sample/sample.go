// Package sample is a small business module that uses the shared parts as a real module does. It exists only for tests.
package sample

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/app"
	"fnb/server/internal/core/access"
	"fnb/server/internal/core/actionid"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/audit"
	"fnb/server/internal/core/crypto"
	"fnb/server/internal/core/db"
	"fnb/server/internal/core/mask"
)

//go:embed openapi.yaml
var specFile []byte

const phonePlace = "sample.notes.phone/"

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

type module struct {
	db   *db.DB
	keys *crypto.Keyring
}

// New builds the complete server with this module instead of the real ones.
func New(database *db.DB, keys *crypto.Keyring, actors access.ActorReader) (http.Handler, error) {
	spec, err := openapi3.NewLoader().LoadFromData(specFile)
	if err != nil {
		return nil, err
	}
	m := module{database, keys}
	return app.NewEngine(spec, database, actors, func(r *gin.Engine) {
		g := r.Group(app.Prefix)
		g.GET("/notes", m.list)
		g.POST("/notes", m.add)
		g.GET("/notes/:id", m.get)
		g.PATCH("/notes/:id", m.edit)
		g.POST("/notes/:id/approve", m.approve)
	})
}

// Note is the answer of the module. Phone is masked unless the actor holds notes.phone.
type Note struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Phone string    `json:"phone"`
	unit  access.Unit
	phone []byte
}

type input struct {
	Title    string      `json:"title"`
	Phone    string      `json:"phone"`
	UnitKind access.Kind `json:"unit_kind"`
	UnitID   uuid.UUID   `json:"unit_id"`
}

func (m module) show(actor access.Actor, n *Note) error {
	if n.phone == nil {
		return nil
	}
	phone, err := m.keys.Decrypt(phonePlace+n.ID.String(), n.phone)
	if err != nil {
		return err
	}
	if actor.Check("notes.phone", n.unit) != nil {
		phone = mask.Phone(phone)
	}
	n.Phone = phone
	return nil
}

func (m module) list(c *gin.Context) {
	actor, notes := access.ActorOf(c), []Note{}
	err := m.db.InOrganization(c, actor.OrganizationID, func(tx pgx.Tx) error {
		var all bool
		var units []uuid.UUID
		for _, u := range actor.Scopes("notes.view") {
			all = all || u.Kind == access.Organization
			units = append(units, u.ID)
		}
		rows, err := tx.Query(c, "SELECT id, title, unit_kind, unit_id, phone_enc FROM sample.notes WHERE $1 OR unit_id = ANY($2) ORDER BY id", all, units)
		if err != nil {
			return err
		}
		notes, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (n Note, err error) {
			return n, row.Scan(&n.ID, &n.Title, &n.unit.Kind, &n.unit.ID, &n.phone)
		})
		for i := range notes {
			err = errors.Join(err, m.show(actor, &notes[i]))
		}
		return err
	})
	if err != nil {
		apierror.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": notes, "total": len(notes)})
}

func (m module) read(c *gin.Context, tx pgx.Tx, actor access.Actor, id uuid.UUID) (Note, error) {
	n := Note{ID: id}
	err := tx.QueryRow(c, "SELECT title, unit_kind, unit_id, phone_enc FROM sample.notes WHERE id = $1", id).Scan(&n.Title, &n.unit.Kind, &n.unit.ID, &n.phone)
	if errors.Is(err, pgx.ErrNoRows) {
		return n, apierror.NotFound
	}
	if err != nil {
		return n, err
	}
	return n, m.show(actor, &n)
}

// change checks the permission for the note, then runs do once for each action identifier together with its log entry.
func (m module) change(c *gin.Context, p access.Permission, do func(tx pgx.Tx, id uuid.UUID, in input) error) {
	actor := access.ActorOf(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apierror.Write(c, apierror.NotFound)
		return
	}
	var in input
	body, err := io.ReadAll(c.Request.Body)
	action, ok := m.action(c, actor, body)
	if err != nil || !ok || (len(body) > 0 && json.Unmarshal(body, &in) != nil) {
		apierror.Write(c, apierror.InvalidInput)
		return
	}
	m.answer(c, func(tx pgx.Tx) (n Note, status int, err error) {
		if n, err = m.read(c, tx, actor, id); err != nil {
			return n, 0, err
		}
		if err := actor.Check(p, n.unit); err != nil {
			return n, 0, err
		}
		result, err := actionid.Run(c, tx, action, func() (actionid.Result, error) {
			if err := do(tx, id, in); err != nil {
				return actionid.Result{}, err
			}
			return actionid.Result{Status: http.StatusOK, RecordID: id}, writeEntry(c, tx, actor, p, n.unit, id, audit.RecordChanged)
		})
		if err != nil {
			return n, 0, err
		}
		n, err = m.read(c, tx, actor, result.RecordID)
		return n, result.Status, err
	})
}

func writeEntry(ctx context.Context, tx pgx.Tx, actor access.Actor, p access.Permission, unit access.Unit, id uuid.UUID, event audit.Event) error {
	grant, _ := actor.Using(p, unit)
	return audit.Write(ctx, tx, audit.Entry{
		OrganizationID: actor.OrganizationID, ActorID: actor.AccountID, ActorRole: grant.Role, Scope: grant.Scope.String(), Permission: string(p),
		Event: event, ObjectType: "note", ObjectID: id, Result: audit.Allowed,
	})
}

// answer runs work in the organization of the actor and writes its note or its error.
func (m module) answer(c *gin.Context, work func(tx pgx.Tx) (Note, int, error)) {
	var n Note
	var status int
	err := m.db.InOrganization(c, access.ActorOf(c).OrganizationID, func(tx pgx.Tx) (err error) {
		n, status, err = work(tx)
		return err
	})
	if err != nil {
		apierror.Write(c, err)
		return
	}
	c.JSON(status, n)
}

func (m module) get(c *gin.Context) {
	actor := access.ActorOf(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apierror.Write(c, apierror.NotFound)
		return
	}
	m.answer(c, func(tx pgx.Tx) (Note, int, error) {
		n, err := m.read(c, tx, actor, id)
		if err == nil {
			err = actor.Check("notes.view", n.unit)
		}
		return n, http.StatusOK, err
	})
}

func (m module) edit(c *gin.Context) {
	m.change(c, "notes.edit", func(tx pgx.Tx, id uuid.UUID, in input) error {
		_, err := tx.Exec(c, "UPDATE sample.notes SET title = $2 WHERE id = $1", id, in.Title)
		return err
	})
}

func (m module) approve(c *gin.Context) {
	m.change(c, "notes.approve", func(tx pgx.Tx, id uuid.UUID, _ input) error {
		_, err := tx.Exec(c, "UPDATE sample.notes SET approved = true WHERE id = $1", id)
		return err
	})
}

// action describes the request for actionid.Run. ok is false when the identifier is missing.
func (m module) action(c *gin.Context, actor access.Actor, body []byte) (a actionid.Action, ok bool) {
	id, err := uuid.Parse(c.GetHeader("X-Action-Id"))
	return actionid.Action{ID: id, OrganizationID: actor.OrganizationID, AccountID: actor.AccountID, Operation: c.Request.Method + " " + c.Request.URL.Path, Content: body}, err == nil
}

func (m module) add(c *gin.Context) {
	actor := access.ActorOf(c)
	body, _ := io.ReadAll(c.Request.Body)
	var in input
	action, ok := m.action(c, actor, body)
	if json.Unmarshal(body, &in) != nil || !ok {
		apierror.Write(c, apierror.InvalidInput)
		return
	}
	unit := access.Unit{Kind: in.UnitKind, ID: in.UnitID}
	if err := actor.Check("notes.edit", unit); err != nil {
		apierror.Write(c, err)
		return
	}
	m.answer(c, func(tx pgx.Tx) (Note, int, error) {
		result, err := actionid.Run(c, tx, action, func() (actionid.Result, error) {
			return AddNote(c, tx, m.keys, actor, in.Title, in.Phone, unit, audit.RecordChanged)
		})
		if err != nil {
			return Note{}, 0, err
		}
		n, err := m.read(c, tx, actor, result.RecordID)
		return n, result.Status, err
	})
}

// AddNote saves a note and its log entry in tx. Tests pass an unknown event to make the log entry fail.
func AddNote(ctx context.Context, tx pgx.Tx, keys *crypto.Keyring, actor access.Actor, title, phone string, unit access.Unit, event audit.Event) (actionid.Result, error) {
	id := uuid.Must(uuid.NewV7())
	sealed, err := keys.Encrypt(phonePlace+id.String(), phone)
	if err != nil {
		return actionid.Result{}, err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO sample.notes (id, organization_id, unit_kind, unit_id, title, phone_enc, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		id, actor.OrganizationID, unit.Kind, unit.ID, title, sealed, actor.AccountID); err != nil {
		return actionid.Result{}, err
	}
	return actionid.Result{Status: http.StatusCreated, RecordID: id}, writeEntry(ctx, tx, actor, "notes.edit", unit, id, event)
}
