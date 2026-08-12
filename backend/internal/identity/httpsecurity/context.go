package httpsecurity

import (
	"context"

	"github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
)

type contextKey struct{}

// Context contains the authenticated transport facts. Its context key is
// private so request headers and other packages cannot synthesize authority.
type Context struct {
	Principal domain.AdminPrincipal
	Session   app.SessionView
	Bearer    secret.SessionToken
	Metadata  app.RequestMetadata
}

func withContext(ctx context.Context, value Context) context.Context {
	return context.WithValue(ctx, contextKey{}, value)
}

func FromContext(ctx context.Context) (Context, bool) {
	value, ok := ctx.Value(contextKey{}).(Context)
	return value, ok
}
