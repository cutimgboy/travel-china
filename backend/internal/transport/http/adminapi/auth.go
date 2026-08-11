package adminapi

import (
	"context"
	"errors"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
)

type AdminAction string

const (
	ActionRead  AdminAction = "poi.read"
	ActionWrite AdminAction = "poi.write"
)

var ErrUnauthorized = errors.New("admin authorization required")
var ErrForbidden = errors.New("admin action forbidden")

// AdminAuthorizer is deliberately independent of HTTP request parsing. Identity
// may later supply an adapter without turning headers into credentials.
type AdminAuthorizer interface {
	Authorize(context.Context, AdminAction) (poi.Actor, error)
}

type DenyAllAdminAuthorizer struct{}

func (DenyAllAdminAuthorizer) Authorize(context.Context, AdminAction) (poi.Actor, error) {
	return poi.Actor{}, ErrUnauthorized
}

type AllowAllAdminAuthorizer struct{ Actor poi.Actor }

func (a AllowAllAdminAuthorizer) Authorize(context.Context, AdminAction) (poi.Actor, error) {
	return a.Actor, nil
}
