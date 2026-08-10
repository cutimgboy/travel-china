package adminapi

import "context"

type idempotencyKeyContextKey struct{}

// IdempotencyKeyFromContext exposes the generated write-header value to an
// application decorator without claiming replay or persistence semantics.
// Transactional deduplication belongs to the owning domain use case.
func IdempotencyKeyFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(idempotencyKeyContextKey{}).(string)
	return value, ok && value != ""
}

func withIdempotencyKey(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, idempotencyKeyContextKey{}, value)
}
