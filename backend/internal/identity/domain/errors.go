package domain

import "errors"

type ErrorCode string

const (
	CodeIdentityInvalid         ErrorCode = "IDENTITY_INVALID"
	CodeInvalidCredentials      ErrorCode = "INVALID_CREDENTIALS"
	CodeSessionInvalid          ErrorCode = "SESSION_INVALID"
	CodePermissionDenied        ErrorCode = "PERMISSION_DENIED"
	CodeOneTimeTokenInvalid     ErrorCode = "ONE_TIME_TOKEN_INVALID"
	CodePasswordPolicyViolation ErrorCode = "PASSWORD_POLICY_VIOLATION"
	CodeAdminEmailExists        ErrorCode = "ADMIN_EMAIL_EXISTS"
	CodeRolePermissionInvalid   ErrorCode = "ROLE_PERMISSION_INVALID"
	CodeRoleProtected           ErrorCode = "ROLE_PROTECTED"
	CodeLastSystemAdminRequired ErrorCode = "LAST_SYSTEM_ADMIN_REQUIRED"
	CodeVersionConflict         ErrorCode = "VERSION_CONFLICT"
	CodeCursorInvalid           ErrorCode = "CURSOR_INVALID"
	CodeNotFound                ErrorCode = "IDENTITY_NOT_FOUND"
)

type Error struct {
	Code  ErrorCode
	Field string
}

func (e *Error) Error() string { return string(e.Code) }

func IsCode(err error, code ErrorCode) bool {
	var target *Error
	return errors.As(err, &target) && target.Code == code
}

func invalid() error { return &Error{Code: CodeIdentityInvalid} }
