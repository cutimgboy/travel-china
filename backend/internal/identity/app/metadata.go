package app

import (
	"context"
	"net/netip"
)

type RequestMetadata struct {
	RequestID string
	ClientIP  netip.Addr
	UserAgent string
}

type UnexpectedCode string

const UnexpectedSecurityEventWrite UnexpectedCode = "IDENTITY_SECURITY_EVENT_WRITE_FAILED"

const (
	UnexpectedOrphanRoleRelation        UnexpectedCode = "IDENTITY_ORPHAN_ROLE_RELATION"
	UnexpectedIllegalPermissionRelation UnexpectedCode = "IDENTITY_ILLEGAL_PERMISSION_RELATION"
	UnexpectedCredentialData            UnexpectedCode = "IDENTITY_CREDENTIAL_DATA_INVALID"
)

type UnexpectedObserver interface {
	ObserveUnexpected(context.Context, UnexpectedCode)
}
