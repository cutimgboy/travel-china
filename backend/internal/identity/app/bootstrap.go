package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/password"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

type BootstrapCommand struct {
	Email, DisplayName string
	Password           secret.Password
	Metadata           RequestMetadata
}
type BootstrapInput struct {
	AdminID, CredentialID                             uuid.UUID
	Email, EmailNormalized, DisplayName, PasswordHash string
	Now                                               time.Time
	Metadata                                          RequestMetadata
}
type BootstrapStore interface {
	Bootstrap(context.Context, BootstrapInput) (AdminView, error)
}
type BootstrapHasher interface{ Hash(string) (string, error) }
type Bootstrap interface {
	Run(context.Context, BootstrapCommand) (AdminView, error)
}
type bootstrapService struct {
	store  BootstrapStore
	hasher BootstrapHasher
	now    Clock
	newID  IDGenerator
}

func NewBootstrap(store BootstrapStore, hasher BootstrapHasher, now Clock, newID IDGenerator) (Bootstrap, error) {
	if store == nil || hasher == nil || now == nil || newID == nil {
		return nil, errors.New("invalid bootstrap dependency")
	}
	return &bootstrapService{store, hasher, now, newID}, nil
}
func (s *bootstrapService) Run(ctx context.Context, c BootstrapCommand) (AdminView, error) {
	normalized, ok := normalizeAdminEmail(c.Email)
	if !ok || strings.TrimSpace(c.DisplayName) == "" {
		return AdminView{}, errors.New("invalid bootstrap identity")
	}
	if err := password.Validate(c.Password.Expose(), normalized); err != nil {
		return AdminView{}, err
	}
	hash, err := s.hasher.Hash(c.Password.Expose())
	if err != nil {
		return AdminView{}, err
	}
	return s.store.Bootstrap(ctx, BootstrapInput{AdminID: s.newID(), CredentialID: s.newID(), Email: strings.TrimSpace(c.Email), EmailNormalized: normalized, DisplayName: strings.TrimSpace(c.DisplayName), PasswordHash: hash, Now: s.now().UTC(), Metadata: c.Metadata})
}

var _ Bootstrap = (*bootstrapService)(nil)
