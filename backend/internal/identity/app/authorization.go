package app

import (
	"context"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

type Authentication interface {
	Login(context.Context, LoginCommand) (SessionGrant, error)
	ResolveSession(context.Context, secret.SessionToken, RequestMetadata) (domain.AdminPrincipal, SessionView, error)
	CurrentSession(context.Context, domain.AdminPrincipal) (SessionView, error)
	ListOwnSessions(context.Context, domain.AdminPrincipal) ([]SessionView, error)
	RevokeOwnSession(context.Context, domain.AdminPrincipal, uuid.UUID, RequestMetadata) (RevokeResult, error)
	RevokeAllOwnSessions(context.Context, domain.AdminPrincipal, RequestMetadata) error
	ChangePassword(context.Context, domain.AdminPrincipal, ChangePasswordCommand) error
	Activate(context.Context, ActivateCommand) error
	ResetPassword(context.Context, ResetPasswordCommand) error
}

type Authorization interface {
	Resolve(context.Context, secret.SessionToken, RequestMetadata) (domain.AdminPrincipal, SessionView, error)
	RecordDenied(context.Context, domain.AdminPrincipal, domain.PermissionCode, RequestMetadata) error
}

type AuthorizationService struct {
	service  *Service
	observer UnexpectedObserver
}

func (s *Service) Authorization(observer UnexpectedObserver) *AuthorizationService {
	return &AuthorizationService{service: s, observer: observer}
}
func (a *AuthorizationService) Resolve(ctx context.Context, token secret.SessionToken, metadata RequestMetadata) (domain.AdminPrincipal, SessionView, error) {
	return a.service.ResolveSession(ctx, token, metadata)
}
func (a *AuthorizationService) RecordDenied(ctx context.Context, principal domain.AdminPrincipal, permission domain.PermissionCode, metadata RequestMetadata) error {
	if err := a.service.store.RecordDenied(ctx, DeniedEvent{AdminID: principal.AdminID, SessionID: principal.SessionID, Permission: permission, Now: a.service.now(), Metadata: metadata}); err != nil && a.observer != nil {
		a.observer.ObserveUnexpected(context.Background(), UnexpectedSecurityEventWrite)
	}
	return nil
}

var _ Authentication = (*Service)(nil)
var _ Authorization = (*AuthorizationService)(nil)
