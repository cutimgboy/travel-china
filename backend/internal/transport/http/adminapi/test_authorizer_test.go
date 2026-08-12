package adminapi

import (
	"context"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
)

// AllowAllAdminAuthorizer is an explicit test-only fixture. Production code has
// no allow-all authorizer type or constructor.
type AllowAllAdminAuthorizer struct{ Actor poi.Actor }

func (a AllowAllAdminAuthorizer) Authorize(context.Context, domain.PermissionCode) (poi.Actor, error) {
	return a.Actor, nil
}

type AdminAction = domain.PermissionCode

const (
	ActionRead  = domain.PermissionPOIRead
	ActionWrite = domain.PermissionPOIWrite
)
