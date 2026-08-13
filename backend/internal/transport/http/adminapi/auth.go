package adminapi

import (
	"context"
	"errors"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/identity/observability"
)

var ErrUnauthorized = errors.New("admin authorization required")
var ErrForbidden = errors.New("admin action forbidden")
var ErrPermissionDenied = errors.New("admin permission denied")

// AdminAuthorizer is deliberately independent of HTTP request parsing. Identity
// may later supply an adapter without turning headers into credentials.
type AdminAuthorizer interface {
	Authorize(context.Context, domain.PermissionCode) (poi.Actor, error)
}

type DenyAllAdminAuthorizer struct{}

func (DenyAllAdminAuthorizer) Authorize(context.Context, domain.PermissionCode) (poi.Actor, error) {
	return poi.Actor{}, ErrUnauthorized
}

type PrincipalAuthorizer struct {
	authorization identityapp.Authorization
	observer      observability.Observer
	now           func() time.Time
}

func NewPrincipalAuthorizer(authorization identityapp.Authorization, observer observability.Observer) (*PrincipalAuthorizer, error) {
	if authorization == nil {
		return nil, errors.New("identity authorization is required")
	}
	return &PrincipalAuthorizer{authorization: authorization, observer: observer, now: time.Now}, nil
}

func (a *PrincipalAuthorizer) Authorize(ctx context.Context, permission domain.PermissionCode) (poi.Actor, error) {
	security, ok := httpsecurity.FromContext(ctx)
	if !ok {
		return poi.Actor{}, ErrUnauthorized
	}
	if !security.Principal.Allows(permission) {
		started := a.now()
		recordErr := a.authorization.RecordDenied(ctx, security.Principal, permission, security.Metadata)
		if a.observer != nil {
			if recordErr != nil {
				a.observer.ObserveAuthorization(ctx, observability.ResultUnexpected, observability.ReasonEventFailure, permission, a.now().Sub(started))
			}
			a.observer.ObserveAuthorization(ctx, observability.ResultDenied, "", permission, a.now().Sub(started))
		}
		return poi.Actor{}, ErrPermissionDenied
	}
	return poi.Actor{ID: security.Principal.AdminID, Name: security.Principal.DisplayName}, nil
}
