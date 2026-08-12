package observability

import (
	"context"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
)

type Result string
type Reason string

const (
	ResultDenied       Result = "denied"
	ResultUnexpected   Result = "unexpected"
	ReasonEventFailure Reason = "security_event_write_failed"
)

// Observer accepts only code-defined bounded values. Arbitrary identifiers,
// headers, role names and secrets are deliberately absent from this boundary.
type Observer interface {
	ObserveAuthorization(context.Context, Result, Reason, domain.PermissionCode, time.Duration)
}
