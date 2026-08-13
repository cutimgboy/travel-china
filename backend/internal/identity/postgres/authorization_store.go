package postgres

import (
	"context"

	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/postgres/dbgen"
)

func (s *Store) RecordDenied(ctx context.Context, in identityapp.DeniedEvent) error {
	return insertSecurityEvent(ctx, dbgen.New(s.pool), securityEvent{Kind: "identity.authorization.denied", Result: "denied", Reason: "PERMISSION_DENIED", At: in.Now, Target: in.AdminID, Actor: in.AdminID, Session: in.SessionID, Metadata: in.Metadata})
}
