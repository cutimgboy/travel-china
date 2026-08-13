package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"sort"
	"time"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool     *pgxpool.Pool
	observer identityapp.UnexpectedObserver
}

func NewStore(pool *pgxpool.Pool, observers ...identityapp.UnexpectedObserver) *Store {
	store := &Store{pool: pool}
	if len(observers) != 0 {
		store.observer = observers[0]
	}
	return store
}

func pgUUID(value uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: value, Valid: value != uuid.Nil} }
func pgText(value string) pgtype.Text    { return pgtype.Text{String: value, Valid: value != ""} }
func pgTime(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}
func nullableAddr(value netip.Addr) *netip.Addr {
	if !value.IsValid() {
		return nil
	}
	result := value
	return &result
}

func (s *Store) tx(ctx context.Context, work func(pgx.Tx) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := work(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type securityEvent struct {
	Kind, Result, Reason   string
	At                     time.Time
	Target, Actor, Session uuid.UUID
	Metadata               identityapp.RequestMetadata
	Fingerprint            []byte
}

func insertSecurityEvent(ctx context.Context, q *dbgen.Queries, event securityEvent) error {
	return q.InsertSecurityEvent(ctx, dbgen.InsertSecurityEventParams{ID: pgUUID(uuid.New()), EventKind: event.Kind, OccurredAt: pgTime(event.At), Result: event.Result, ReasonCode: pgText(event.Reason), TargetAdminID: pgUUID(event.Target), ActorAdminID: pgUUID(event.Actor), SessionID: pgUUID(event.Session), RequestID: pgText(event.Metadata.RequestID), ClientIp: nullableAddr(event.Metadata.ClientIP), UserAgent: event.Metadata.UserAgent, SubjectFingerprint: event.Fingerprint, Metadata: json.RawMessage(`{}`)})
}

type authenticationAudit struct {
	Action, Result, FailureCode, ObjectKind string
	ObjectID                                uuid.UUID
	Actor                                   *domain.AdminPrincipal
	Metadata                                identityapp.RequestMetadata
	Summary                                 map[string]any
	At                                      time.Time
}

func insertAuthenticationAudit(ctx context.Context, tx pgx.Tx, audit authenticationAudit) error {
	if audit.Summary == nil {
		audit.Summary = map[string]any{}
	}
	var actorID, actorName, sessionID any
	roles := []string{}
	if audit.Actor != nil {
		actorID = nullableUUID(audit.Actor.AdminID)
		actorName = audit.Actor.DisplayName
		sessionID = nullableUUID(audit.Actor.SessionID)
		roles = append(roles, audit.Actor.RoleCodes...)
		sort.Strings(roles)
	}
	var failureCode any
	if audit.FailureCode != "" {
		failureCode = audit.FailureCode
	}
	_, err := tx.Exec(ctx, `INSERT INTO platform.audit_log(id,actor_id,actor_name,session_id,role_codes,module,action,result,failure_code,object_kind,object_id,query_summary,request_id,client_ip,user_agent,occurred_at)VALUES($1,$2,$3,$4,$5,'identity',$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`, uuid.New(), actorID, actorName, sessionID, roles, audit.Action, audit.Result, failureCode, audit.ObjectKind, nullableUUID(audit.ObjectID), audit.Summary, audit.Metadata.RequestID, nullableAddr(audit.Metadata.ClientIP), audit.Metadata.UserAgent, audit.At)
	return err
}

func sessionInvalid() error     { return &domain.Error{Code: domain.CodeSessionInvalid} }
func tokenInvalid() error       { return &domain.Error{Code: domain.CodeOneTimeTokenInvalid} }
func credentialsInvalid() error { return &domain.Error{Code: domain.CodeInvalidCredentials} }

var _ identityapp.Store = (*Store)(nil)
var _ = errors.Is
