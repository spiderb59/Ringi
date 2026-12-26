package store

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// fakeStoreDB is an in-memory transactional implementation of storeQueries for fast unit tests.
// Every withTx call clones state and commits ONLY when fn returns nil, proving atomic rollback semantics.
type fakeStoreDB struct {
	now         time.Time
	meta        map[string]dbgen.SystemMetum
	departments map[pgtype.UUID]dbgen.Department
	users       map[pgtype.UUID]dbgen.User
	permissions map[string]dbgen.Permission
	roles       map[pgtype.UUID]dbgen.Role
	rolePerms   map[pgtype.UUID]map[string]struct{}
	userRoles   map[pgtype.UUID]map[pgtype.UUID]dbgen.UserRole
	passkeys    map[pgtype.UUID]dbgen.WebauthnCredential
	challenges  map[pgtype.UUID]dbgen.AuthChallenge
	sessions    map[pgtype.UUID]dbgen.Session
	audits      []dbgen.AuditEvent
	failNextOp  string
	injectedErr error
}

func newFakeStoreDB(now time.Time) *fakeStoreDB {
	return &fakeStoreDB{
		now:         now,
		meta:        make(map[string]dbgen.SystemMetum),
		departments: make(map[pgtype.UUID]dbgen.Department),
		users:       make(map[pgtype.UUID]dbgen.User),
		permissions: make(map[string]dbgen.Permission),
		roles:       make(map[pgtype.UUID]dbgen.Role),
		rolePerms:   make(map[pgtype.UUID]map[string]struct{}),
		userRoles:   make(map[pgtype.UUID]map[pgtype.UUID]dbgen.UserRole),
		passkeys:    make(map[pgtype.UUID]dbgen.WebauthnCredential),
		challenges:  make(map[pgtype.UUID]dbgen.AuthChallenge),
		sessions:    make(map[pgtype.UUID]dbgen.Session),
	}
}

func (db *fakeStoreDB) clone() *fakeStoreDB {
	cp := &fakeStoreDB{
		now:         db.now,
		meta:        maps.Clone(db.meta),
		departments: maps.Clone(db.departments),
		users:       maps.Clone(db.users),
		permissions: maps.Clone(db.permissions),
		roles:       maps.Clone(db.roles),
		rolePerms:   make(map[pgtype.UUID]map[string]struct{}, len(db.rolePerms)),
		userRoles:   make(map[pgtype.UUID]map[pgtype.UUID]dbgen.UserRole, len(db.userRoles)),
		passkeys:    make(map[pgtype.UUID]dbgen.WebauthnCredential, len(db.passkeys)),
		challenges:  make(map[pgtype.UUID]dbgen.AuthChallenge, len(db.challenges)),
		sessions:    make(map[pgtype.UUID]dbgen.Session, len(db.sessions)),
		audits:      slices.Clone(db.audits),
		failNextOp:  db.failNextOp,
		injectedErr: db.injectedErr,
	}
	for k, v := range db.rolePerms {
		cp.rolePerms[k] = maps.Clone(v)
	}
	for k, v := range db.userRoles {
		cp.userRoles[k] = maps.Clone(v)
	}
	for k, v := range db.passkeys {
		v.CredentialID = slices.Clone(v.CredentialID)
		v.PublicKey = slices.Clone(v.PublicKey)
		v.Transports = slices.Clone(v.Transports)
		cp.passkeys[k] = v
	}
	for k, v := range db.challenges {
		v.TokenHash = slices.Clone(v.TokenHash)
		v.OtpHash = slices.Clone(v.OtpHash)
		v.CeremonyData = slices.Clone(v.CeremonyData)
		cp.challenges[k] = v
	}
	for k, v := range db.sessions {
		v.TokenHash = slices.Clone(v.TokenHash)
		cp.sessions[k] = v
	}
	return cp
}

func (db *fakeStoreDB) withTx(ctx context.Context, fn func(q storeQueries) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	txCopy := db.clone()
	// One-shot fault injection applies only to this transaction attempt, not subsequent retries after rollback.
	db.failNextOp = ""
	db.injectedErr = nil
	if err := fn(txCopy); err != nil {
		return err
	}
	*db = *txCopy
	return nil
}

func (db *fakeStoreDB) maybeFail(op string) error {
	if db.failNextOp == op {
		err := db.injectedErr
		if err == nil {
			err = errors.New("simulated failure on " + op)
		}
		db.failNextOp = ""
		return err
	}
	return nil
}

func (db *fakeStoreDB) ts(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func (db *fakeStoreDB) InsertAuditEvent(_ context.Context, arg dbgen.InsertAuditEventParams) (dbgen.AuditEvent, error) {
	if err := db.maybeFail("InsertAuditEvent"); err != nil {
		return dbgen.AuditEvent{}, err
	}
	ev := dbgen.AuditEvent{
		ID:           int64(len(db.audits) + 1),
		PublicID:     arg.PublicID,
		OccurredAt:   db.ts(db.now),
		ActorKind:    arg.ActorKind,
		ActorID:      arg.ActorID,
		OnBehalfOfID: arg.OnBehalfOfID,
		DepartmentID: arg.DepartmentID,
		EventType:    arg.EventType,
		EntityType:   arg.EntityType,
		EntityID:     arg.EntityID,
		RequestID:    arg.RequestID,
		Metadata:     slices.Clone(arg.Metadata),
	}
	db.audits = append(db.audits, ev)
	return ev, nil
}

func (db *fakeStoreDB) GetSystemMetaValue(_ context.Context, key string) (string, error) {
	m, ok := db.meta[key]
	if !ok {
		return "", pgx.ErrNoRows
	}
	return m.Value, nil
}

func (db *fakeStoreDB) InsertSystemMetaIfAbsent(_ context.Context, arg dbgen.InsertSystemMetaIfAbsentParams) error {
	if _, ok := db.meta[arg.Key]; ok {
		return nil
	}
	db.meta[arg.Key] = dbgen.SystemMetum{Key: arg.Key, Value: arg.Value, UpdatedAt: db.ts(db.now)}
	return nil
}

func (db *fakeStoreDB) GetSystemMetaValueForUpdate(ctx context.Context, key string) (string, error) {
	return db.GetSystemMetaValue(ctx, key)
}

func (db *fakeStoreDB) UpsertSystemMetaValue(_ context.Context, arg dbgen.UpsertSystemMetaValueParams) (dbgen.SystemMetum, error) {
	if err := db.maybeFail("UpsertSystemMetaValue"); err != nil {
		return dbgen.SystemMetum{}, err
	}
	m := dbgen.SystemMetum{Key: arg.Key, Value: arg.Value, UpdatedAt: db.ts(db.now)}
	db.meta[arg.Key] = m
	return m, nil
}

func (db *fakeStoreDB) DeleteSystemMetaValue(_ context.Context, key string) (int64, error) {
	if _, ok := db.meta[key]; !ok {
		return 0, nil
	}
	delete(db.meta, key)
	return 1, nil
}
func newTestStores(t *testing.T) (*fakeStoreDB, *OrgStore, *AuthStore) {
	t.Helper()
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	db := newFakeStoreDB(now)
	clock := func() time.Time { return db.now }
	return db, newOrgStoreWithQueries(db, db.withTx), newAuthStoreWithQueries(db, db.withTx, clock)
}
