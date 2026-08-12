package adminapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/cutimgboy/travel-china/backend/internal/transport/http/middleware"
	"github.com/google/uuid"
)

type IdentityAuthHandler struct {
	authentication identityapp.Authentication
	cookie         httpsecurity.CookiePolicy
	csrf           *httpsecurity.CSRF
}

func NewIdentityAuthHandler(authentication identityapp.Authentication, cookie httpsecurity.CookiePolicy, csrf *httpsecurity.CSRF) (*IdentityAuthHandler, error) {
	if authentication == nil || cookie.Name() == "" || csrf == nil {
		return nil, errors.New("invalid identity auth handler dependency")
	}
	return &IdentityAuthHandler{authentication: authentication, cookie: cookie, csrf: csrf}, nil
}

func (h *IdentityAuthHandler) Login(ctx context.Context, request generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	if request.Body == nil || request.Body.Password == nil {
		return generated.Login422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
	}
	password, err := secret.NewPassword(*request.Body.Password)
	if err != nil {
		return generated.Login422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
	}
	grant, err := h.authentication.Login(ctx, identityapp.LoginCommand{Email: string(request.Body.Email), Password: password, Metadata: metadataFromContext(ctx)})
	if err != nil {
		if domain.IsCode(err, domain.CodeInvalidCredentials) {
			return generated.Login401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeInvalidCredentials))}, nil
		}
		return nil, err
	}
	principal, _, err := h.authentication.ResolveSession(ctx, grant.Token, metadataFromContext(ctx))
	if err != nil {
		return nil, err
	}
	header := h.cookie.SetHeader(grant.Token)
	return generated.Login200JSONResponse{Body: sessionView(principal, grant.Session, h.csrf.Issue(grant.Token)), Headers: generated.Login200ResponseHeaders{SetCookie: &header}}, nil
}

func (h *IdentityAuthHandler) GetAdminSession(ctx context.Context, _ generated.GetAdminSessionRequestObject) (generated.GetAdminSessionResponseObject, error) {
	security, ok := httpsecurity.FromContext(ctx)
	if !ok {
		return generated.GetAdminSession401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeSessionInvalid))}, nil
	}
	current, err := h.authentication.CurrentSession(ctx, security.Principal)
	if err != nil {
		return nil, err
	}
	return generated.GetAdminSession200JSONResponse(sessionView(security.Principal, current, h.csrf.Issue(security.Bearer))), nil
}

func (h *IdentityAuthHandler) ListAdminSessions(ctx context.Context, request generated.ListAdminSessionsRequestObject) (generated.ListAdminSessionsResponseObject, error) {
	security, ok := httpsecurity.FromContext(ctx)
	if !ok {
		return generated.ListAdminSessions401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeSessionInvalid))}, nil
	}
	values, err := h.authentication.ListOwnSessions(ctx, security.Principal)
	if err != nil {
		return nil, err
	}
	limit := len(values)
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}
	items := make([]generated.AdminSession, len(values))
	for i, value := range values {
		items[i] = generated.AdminSession{Id: value.ID, Current: value.Current, IdleExpiresAt: value.IdleExpiresAt, AbsoluteExpiresAt: value.AbsoluteExpiresAt}
	}
	return generated.ListAdminSessions200JSONResponse{Items: items, Limit: limit}, nil
}

func (h *IdentityAuthHandler) RevokeAdminSession(ctx context.Context, request generated.RevokeAdminSessionRequestObject) (generated.RevokeAdminSessionResponseObject, error) {
	security, ok := httpsecurity.FromContext(ctx)
	if !ok {
		return generated.RevokeAdminSession401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeSessionInvalid))}, nil
	}
	result, err := h.authentication.RevokeOwnSession(ctx, security.Principal, uuid.UUID(request.SessionId))
	if err != nil {
		return nil, err
	}
	response := generated.RevokeAdminSession200Response{}
	if result.Current {
		clear := h.cookie.ClearHeader()
		response.Headers.SetCookie = &clear
	}
	return response, nil
}

func (h *IdentityAuthHandler) RevokeAllAdminSessions(ctx context.Context, _ generated.RevokeAllAdminSessionsRequestObject) (generated.RevokeAllAdminSessionsResponseObject, error) {
	security, ok := httpsecurity.FromContext(ctx)
	if !ok {
		return generated.RevokeAllAdminSessions401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeSessionInvalid))}, nil
	}
	if err := h.authentication.RevokeAllOwnSessions(ctx, security.Principal); err != nil {
		return nil, err
	}
	clear := h.cookie.ClearHeader()
	return generated.RevokeAllAdminSessions200Response{Headers: generated.RevokeAllAdminSessions200ResponseHeaders{SetCookie: &clear}}, nil
}

func (h *IdentityAuthHandler) ChangeAdminPassword(ctx context.Context, request generated.ChangeAdminPasswordRequestObject) (generated.ChangeAdminPasswordResponseObject, error) {
	security, ok := httpsecurity.FromContext(ctx)
	if !ok {
		return generated.ChangeAdminPassword401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeSessionInvalid))}, nil
	}
	if request.Body == nil || request.Body.CurrentPassword == nil || request.Body.NewPassword == nil {
		return generated.ChangeAdminPassword422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
	}
	current, currentErr := secret.NewPassword(*request.Body.CurrentPassword)
	next, nextErr := secret.NewPassword(*request.Body.NewPassword)
	if currentErr != nil || nextErr != nil {
		return generated.ChangeAdminPassword422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
	}
	if err := h.authentication.ChangePassword(ctx, security.Principal, identityapp.ChangePasswordCommand{CurrentPassword: current, NewPassword: next, Metadata: security.Metadata}); err != nil {
		if domain.IsCode(err, domain.CodeInvalidCredentials) {
			return generated.ChangeAdminPassword401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeInvalidCredentials))}, nil
		}
		if domain.IsCode(err, domain.CodePasswordPolicyViolation) {
			return generated.ChangeAdminPassword422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
		}
		return nil, err
	}
	clear := h.cookie.ClearHeader()
	return generated.ChangeAdminPassword200Response{Headers: generated.ChangeAdminPassword200ResponseHeaders{SetCookie: &clear}}, nil
}

func (h *IdentityAuthHandler) Activate(ctx context.Context, request generated.ActivateRequestObject) (generated.ActivateResponseObject, error) {
	if request.Body == nil || request.Body.Token == nil || request.Body.Password == nil {
		return generated.Activate422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
	}
	value, err := secret.ParseOneTimeToken(*request.Body.Token)
	password, passwordErr := secret.NewPassword(*request.Body.Password)
	if err != nil || passwordErr != nil {
		return generated.Activate401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeOneTimeTokenInvalid))}, nil
	}
	if err := h.authentication.Activate(ctx, identityapp.ActivateCommand{Token: value, Password: password, Metadata: metadataFromContext(ctx)}); err != nil {
		return h.activateError(ctx, err)
	}
	return generated.Activate200Response{}, nil
}

func (h *IdentityAuthHandler) ResetPassword(ctx context.Context, request generated.ResetPasswordRequestObject) (generated.ResetPasswordResponseObject, error) {
	if request.Body == nil || request.Body.Token == nil || request.Body.Password == nil {
		return generated.ResetPassword422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
	}
	value, err := secret.ParseOneTimeToken(*request.Body.Token)
	password, passwordErr := secret.NewPassword(*request.Body.Password)
	if err != nil || passwordErr != nil {
		return generated.ResetPassword401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeOneTimeTokenInvalid))}, nil
	}
	if err := h.authentication.ResetPassword(ctx, identityapp.ResetPasswordCommand{Token: value, Password: password, Metadata: metadataFromContext(ctx)}); err != nil {
		if domain.IsCode(err, domain.CodeOneTimeTokenInvalid) {
			return generated.ResetPassword401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeOneTimeTokenInvalid))}, nil
		}
		if domain.IsCode(err, domain.CodePasswordPolicyViolation) {
			return generated.ResetPassword422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
		}
		return nil, err
	}
	return generated.ResetPassword200Response{}, nil
}

func (h *IdentityAuthHandler) activateError(ctx context.Context, err error) (generated.ActivateResponseObject, error) {
	if domain.IsCode(err, domain.CodeOneTimeTokenInvalid) {
		return generated.Activate401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodeOneTimeTokenInvalid))}, nil
	}
	if domain.IsCode(err, domain.CodePasswordPolicyViolation) {
		return generated.Activate422ApplicationProblemPlusJSONResponse(identityProblem(ctx, domain.CodePasswordPolicyViolation)), nil
	}
	return nil, err
}

func sessionView(principal domain.AdminPrincipal, session identityapp.SessionView, csrf string) generated.AdminSessionView {
	permissions := make([]string, len(principal.Permissions))
	for i, code := range principal.Permissions {
		permissions[i] = string(code)
	}
	return generated.AdminSessionView{
		Admin:     generated.AdminSessionPrincipal{Id: principal.AdminID, DisplayName: principal.DisplayName, AuthVersion: principal.AuthVersion, RoleIds: append([]uuid.UUID(nil), principal.RoleIDs...), RoleCodes: append([]string(nil), principal.RoleCodes...)},
		SessionId: principal.SessionID, IdleExpiresAt: session.IdleExpiresAt, AbsoluteExpiresAt: session.AbsoluteExpiresAt, CsrfToken: csrf, Permissions: permissions,
	}
}

func identityProblem(ctx context.Context, code domain.ErrorCode) generated.ErrorResponse {
	messageKey := "errors.internalError"
	switch code {
	case domain.CodeInvalidCredentials:
		messageKey = "errors.invalidCredentials"
	case domain.CodeSessionInvalid:
		messageKey = "errors.sessionInvalid"
	case domain.CodeOneTimeTokenInvalid:
		messageKey = "errors.oneTimeTokenInvalid"
	case domain.CodePasswordPolicyViolation:
		messageKey = "errors.passwordPolicyViolation"
	}
	return generated.ErrorResponse{RequestId: requestIDFromContext(ctx), Code: string(code), MessageKey: messageKey, FieldErrors: []generated.FieldError{}, Retryable: false}
}

func metadataFromContext(ctx context.Context) identityapp.RequestMetadata {
	if security, ok := httpsecurity.FromContext(ctx); ok {
		return security.Metadata
	}
	return identityapp.RequestMetadata{}
}

func RequestMetadata(request *http.Request) identityapp.RequestMetadata {
	requestID, _ := middleware.RequestIDFromContext(request.Context())
	clientIP, _ := middleware.ClientIPFromContext(request.Context())
	userAgent := strings.ToValidUTF8(request.UserAgent(), "")
	for len(userAgent) > 512 {
		_, size := utf8.DecodeLastRuneInString(userAgent)
		userAgent = userAgent[:len(userAgent)-size]
	}
	return identityapp.RequestMetadata{RequestID: requestID, ClientIP: clientIP, UserAgent: userAgent}
}

var _ IdentityAuthStrictHandler = (*IdentityAuthHandler)(nil)
