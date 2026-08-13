package adminapi

import (
	"context"
	"errors"
	"strconv"
	"time"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	identityapp "github.com/cutimgboy/travel-china/backend/internal/identity/app"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/httpsecurity"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type identityManagementHandler struct {
	app        identityapp.Administration
	authorizer AdminAuthorizer
	cursors    *ManagementCursorCodec
}

func NewIdentityManagementHandler(app identityapp.Administration, authorizer AdminAuthorizer, cursors *ManagementCursorCodec) (IdentityManagementStrictHandler, error) {
	if app == nil || authorizer == nil || cursors == nil {
		return nil, errors.New("identity management dependencies required")
	}
	return &identityManagementHandler{app, authorizer, cursors}, nil
}
func (h *identityManagementHandler) actor(ctx context.Context, permission domain.PermissionCode) (identityapp.ManagementActor, error) {
	if _, err := h.authorizer.Authorize(ctx, permission); err != nil {
		return identityapp.ManagementActor{}, err
	}
	security, ok := httpsecurity.FromContext(ctx)
	if !ok {
		return identityapp.ManagementActor{}, ErrUnauthorized
	}
	return identityapp.ManagementActor{Principal: security.Principal, Metadata: security.Metadata}, nil
}
func (h *identityManagementHandler) listInput(ctx context.Context, actor identityapp.ManagementActor, collection string, limit *int, cursor *string) (identityapp.ListInput, error) {
	in := identityapp.ListInput{Limit: 20}
	if limit != nil {
		in.Limit = *limit
	}
	if cursor != nil && *cursor != "" {
		value, err := h.cursors.Decode(*cursor, actor.Principal.AdminID, collection)
		if err != nil {
			return in, &domain.Error{Code: domain.CodeCursorInvalid, Field: "cursor"}
		}
		id, err := uuid.Parse(value)
		if err != nil {
			return in, &domain.Error{Code: domain.CodeCursorInvalid, Field: "cursor"}
		}
		in.AfterID = id
	}
	return in, nil
}

func (h *identityManagementHandler) ListAdmins(ctx context.Context, r generated.ListAdminsRequestObject) (generated.ListAdminsResponseObject, error) {
	actor, err := h.actor(ctx, domain.PermissionAdminRead)
	if err != nil {
		return managementListAdminsProblem(ctx, err), nil
	}
	in, err := h.listInput(ctx, actor, "admins", r.Params.Limit, r.Params.Cursor)
	if err != nil {
		return managementListAdminsProblem(ctx, err), nil
	}
	page, err := h.app.ListAdmins(ctx, actor, in)
	if err != nil {
		if unavailable := managementUnavailable(err); unavailable != nil {
			return nil, unavailable
		}
		return managementListAdminsProblem(ctx, err), nil
	}
	out := generated.AdminPage{Limit: in.Limit, Items: make([]generated.AdminProfile, len(page.Items))}
	for i, v := range page.Items {
		out.Items[i] = adminProfile(v)
	}
	if page.Next != nil {
		encoded, _ := h.cursors.Encode(actor.Principal.AdminID, "admins", page.Next.String())
		out.NextCursor = &encoded
	}
	return generated.ListAdmins200JSONResponse(out), nil
}
func (h *identityManagementHandler) GetAdmin(ctx context.Context, r generated.GetAdminRequestObject) (generated.GetAdminResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionAdminRead)
	if e != nil {
		return managementGetAdminProblem(ctx, e), nil
	}
	v, e := h.app.GetAdmin(ctx, a, uuid.UUID(r.AdminId))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementGetAdminProblem(ctx, e), nil
	}
	return generated.GetAdmin200JSONResponse(adminProfile(v)), nil
}
func (h *identityManagementHandler) CreateAdmin(ctx context.Context, r generated.CreateAdminRequestObject) (generated.CreateAdminResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionAdminManage)
	if e != nil {
		return managementCreateAdminProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementCreateAdminProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	roles := make([]uuid.UUID, len(r.Body.RoleIds))
	for i, id := range r.Body.RoleIds {
		roles[i] = uuid.UUID(id)
	}
	locale, note := "zh-CN", ""
	if r.Body.Locale != nil {
		locale = *r.Body.Locale
	}
	if r.Body.Note != nil {
		note = *r.Body.Note
	}
	v, e := h.app.CreateAdmin(ctx, a, identityapp.CreateAdminCommand{Email: string(r.Body.Email), DisplayName: r.Body.DisplayName, Locale: locale, Note: note, RoleIDs: roles, IdempotencyKey: string(r.Params.IdempotencyKey), Metadata: a.Metadata})
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementCreateAdminProblem(ctx, e), nil
	}
	token := v.Token.Expose()
	return generated.CreateAdmin201JSONResponse{Admin: adminProfile(v.Admin), Activation: generated.OneTimeTokenResponse{Token: &token, ExpiresAt: v.ExpiresAt}}, nil
}
func (h *identityManagementHandler) UpdateAdmin(ctx context.Context, r generated.UpdateAdminRequestObject) (generated.UpdateAdminResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionAdminManage)
	if e != nil {
		return managementUpdateAdminProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementUpdateAdminProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.UpdateAdmin(ctx, a, uuid.UUID(r.AdminId), r.Body.Version, r.Body.DisplayName, r.Body.Locale, r.Body.Note, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementUpdateAdminProblem(ctx, e), nil
	}
	return generated.UpdateAdmin200JSONResponse(adminProfile(v)), nil
}
func (h *identityManagementHandler) ReplaceAdminRoles(ctx context.Context, r generated.ReplaceAdminRolesRequestObject) (generated.ReplaceAdminRolesResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACManage)
	if e != nil {
		return managementReplaceAdminRolesProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementReplaceAdminRolesProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	ids := make([]uuid.UUID, len(r.Body.RoleIds))
	for i, id := range r.Body.RoleIds {
		ids[i] = uuid.UUID(id)
	}
	v, e := h.app.ReplaceAdminRoles(ctx, a, uuid.UUID(r.AdminId), r.Body.Version, ids, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementReplaceAdminRolesProblem(ctx, e), nil
	}
	return generated.ReplaceAdminRoles200JSONResponse(adminProfile(v)), nil
}
func (h *identityManagementHandler) DisableAdmin(ctx context.Context, r generated.DisableAdminRequestObject) (generated.DisableAdminResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionAdminManage)
	if e != nil {
		return managementDisableAdminProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementDisableAdminProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.DisableAdmin(ctx, a, uuid.UUID(r.AdminId), r.Body.Version, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementDisableAdminProblem(ctx, e), nil
	}
	return generated.DisableAdmin200JSONResponse(adminProfile(v)), nil
}
func (h *identityManagementHandler) EnableAdmin(ctx context.Context, r generated.EnableAdminRequestObject) (generated.EnableAdminResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionAdminManage)
	if e != nil {
		return managementEnableAdminProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementEnableAdminProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.EnableAdmin(ctx, a, uuid.UUID(r.AdminId), r.Body.Version, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementEnableAdminProblem(ctx, e), nil
	}
	return generated.EnableAdmin200JSONResponse(adminProfile(v)), nil
}
func (h *identityManagementHandler) CreateAdminInvitation(ctx context.Context, r generated.CreateAdminInvitationRequestObject) (generated.CreateAdminInvitationResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionAdminManage)
	if e != nil {
		return managementInvitationProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementInvitationProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.IssueInvitation(ctx, a, uuid.UUID(r.AdminId), r.Body.Version, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementInvitationProblem(ctx, e), nil
	}
	token := v.Token.Expose()
	return generated.CreateAdminInvitation200JSONResponse{Token: &token, ExpiresAt: v.ExpiresAt}, nil
}
func (h *identityManagementHandler) CreateAdminPasswordReset(ctx context.Context, r generated.CreateAdminPasswordResetRequestObject) (generated.CreateAdminPasswordResetResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionAdminManage)
	if e != nil {
		return managementPasswordResetProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementPasswordResetProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.IssuePasswordReset(ctx, a, uuid.UUID(r.AdminId), r.Body.Version, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementPasswordResetProblem(ctx, e), nil
	}
	token := v.Token.Expose()
	return generated.CreateAdminPasswordReset200JSONResponse{Token: &token, ExpiresAt: v.ExpiresAt}, nil
}

func (h *identityManagementHandler) ListPermissions(ctx context.Context, r generated.ListPermissionsRequestObject) (generated.ListPermissionsResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACRead)
	if e != nil {
		return managementListPermissionsProblem(ctx, e), nil
	}
	in := identityapp.ListInput{Limit: 20}
	if r.Params.Limit != nil {
		in.Limit = *r.Params.Limit
	}
	if r.Params.Cursor != nil && *r.Params.Cursor != "" {
		value, err := h.cursors.Decode(*r.Params.Cursor, a.Principal.AdminID, "permissions")
		if err != nil {
			return managementListPermissionsProblem(ctx, &domain.Error{Code: domain.CodeCursorInvalid, Field: "cursor"}), nil
		}
		in.AfterCode = domain.PermissionCode(value)
	}
	page, e := h.app.ListPermissions(ctx, a, in)
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementListPermissionsProblem(ctx, e), nil
	}
	out := generated.PermissionPage{Limit: in.Limit, Items: make([]generated.Permission, len(page.Items))}
	for i, p := range page.Items {
		out.Items[i] = generated.Permission{Code: string(p.Code), Description: p.Description, Active: p.Status == domain.PermissionActive, Assignable: p.DelegationPolicy == domain.DelegationAssignable}
	}
	if page.Next != nil {
		encoded, _ := h.cursors.Encode(a.Principal.AdminID, "permissions", string(*page.Next))
		out.NextCursor = &encoded
	}
	return generated.ListPermissions200JSONResponse(out), nil
}
func (h *identityManagementHandler) ListRoles(ctx context.Context, r generated.ListRolesRequestObject) (generated.ListRolesResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACRead)
	if e != nil {
		return managementListRolesProblem(ctx, e), nil
	}
	in, e := h.listInput(ctx, a, "roles", r.Params.Limit, r.Params.Cursor)
	if e != nil {
		return managementListRolesProblem(ctx, e), nil
	}
	page, e := h.app.ListRoles(ctx, a, in)
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementListRolesProblem(ctx, e), nil
	}
	out := generated.RolePage{Limit: in.Limit, Items: make([]generated.Role, len(page.Items))}
	for i, v := range page.Items {
		out.Items[i] = roleProfile(v)
	}
	if page.Next != nil {
		encoded, _ := h.cursors.Encode(a.Principal.AdminID, "roles", page.Next.String())
		out.NextCursor = &encoded
	}
	return generated.ListRoles200JSONResponse(out), nil
}
func (h *identityManagementHandler) GetRole(ctx context.Context, r generated.GetRoleRequestObject) (generated.GetRoleResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACRead)
	if e != nil {
		return managementGetRoleProblem(ctx, e), nil
	}
	v, e := h.app.GetRole(ctx, a, uuid.UUID(r.RoleId))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementGetRoleProblem(ctx, e), nil
	}
	return generated.GetRole200JSONResponse(roleProfile(v)), nil
}
func (h *identityManagementHandler) CreateRole(ctx context.Context, r generated.CreateRoleRequestObject) (generated.CreateRoleResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACManage)
	if e != nil {
		return managementCreateRoleProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementCreateRoleProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	codes := permissionCodes(r.Body.PermissionCodes)
	v, e := h.app.CreateRole(ctx, a, identityapp.CreateRoleCommand{Code: r.Body.Code, DisplayName: r.Body.Name, Description: r.Body.Description, PermissionCodes: codes, IdempotencyKey: string(r.Params.IdempotencyKey)})
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementCreateRoleProblem(ctx, e), nil
	}
	return generated.CreateRole201JSONResponse(roleProfile(v)), nil
}
func (h *identityManagementHandler) UpdateRole(ctx context.Context, r generated.UpdateRoleRequestObject) (generated.UpdateRoleResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACManage)
	if e != nil {
		return managementUpdateRoleProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementUpdateRoleProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.UpdateRole(ctx, a, uuid.UUID(r.RoleId), r.Body.Version, r.Body.Name, r.Body.Description, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementUpdateRoleProblem(ctx, e), nil
	}
	return generated.UpdateRole200JSONResponse(roleProfile(v)), nil
}
func (h *identityManagementHandler) ReplaceRolePermissions(ctx context.Context, r generated.ReplaceRolePermissionsRequestObject) (generated.ReplaceRolePermissionsResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACManage)
	if e != nil {
		return managementReplaceRolePermissionsProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementReplaceRolePermissionsProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.ReplaceRolePermissions(ctx, a, uuid.UUID(r.RoleId), r.Body.Version, permissionCodes(r.Body.PermissionCodes), string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementReplaceRolePermissionsProblem(ctx, e), nil
	}
	return generated.ReplaceRolePermissions200JSONResponse(roleProfile(v)), nil
}
func (h *identityManagementHandler) DisableRole(ctx context.Context, r generated.DisableRoleRequestObject) (generated.DisableRoleResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACManage)
	if e != nil {
		return managementDisableRoleProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementDisableRoleProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.DisableRole(ctx, a, uuid.UUID(r.RoleId), r.Body.Version, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementDisableRoleProblem(ctx, e), nil
	}
	return generated.DisableRole200JSONResponse(roleProfile(v)), nil
}
func (h *identityManagementHandler) EnableRole(ctx context.Context, r generated.EnableRoleRequestObject) (generated.EnableRoleResponseObject, error) {
	a, e := h.actor(ctx, domain.PermissionRBACManage)
	if e != nil {
		return managementEnableRoleProblem(ctx, e), nil
	}
	if r.Body == nil {
		return managementEnableRoleProblem(ctx, &domain.Error{Code: domain.CodeIdentityInvalid}), nil
	}
	v, e := h.app.EnableRole(ctx, a, uuid.UUID(r.RoleId), r.Body.Version, string(r.Params.IdempotencyKey))
	if e != nil {
		if unavailable := managementUnavailable(e); unavailable != nil {
			return nil, unavailable
		}
		return managementEnableRoleProblem(ctx, e), nil
	}
	return generated.EnableRole200JSONResponse(roleProfile(v)), nil
}

func permissionCodes(v []string) []domain.PermissionCode {
	out := make([]domain.PermissionCode, len(v))
	for i, s := range v {
		out[i] = domain.PermissionCode(s)
	}
	return out
}
func adminProfile(v identityapp.AdminView) generated.AdminProfile {
	roles := make([]generated.Role, len(v.Roles))
	for i, r := range v.Roles {
		roles[i] = roleProfile(r)
	}
	permissions := make([]string, len(v.EffectivePermissions))
	for i, code := range v.EffectivePermissions {
		permissions[i] = string(code)
	}
	return generated.AdminProfile{Id: v.ID, Email: openapi_types.Email(v.Email), DisplayName: v.DisplayName, Status: generated.AdminProfileStatus(v.Status), Locale: v.Locale, Note: v.Note, Roles: roles, EffectivePermissions: permissions, LastLoginAt: v.LastLoginAt, Version: v.Version}
}
func roleProfile(v identityapp.RoleView) generated.Role {
	codes := make([]string, len(v.PermissionCodes))
	for i, c := range v.PermissionCodes {
		codes[i] = string(c)
	}
	return generated.Role{Id: v.ID, Code: v.Code, Name: v.DisplayName, Description: v.Description, Kind: generated.RoleKind(v.Kind), Status: generated.RoleStatus(v.Status), Protected: v.Protected, Permissions: codes, Version: v.Version}
}
func managementProblem(ctx context.Context, err error) (int, generated.ErrorResponse) {
	response := problemBody(ctx, err)
	if errors.Is(err, ErrUnauthorized) {
		return 401, response
	}
	if errors.Is(err, ErrPermissionDenied) {
		return 403, response
	}
	var d *domain.Error
	if errors.As(err, &d) {
		response.Code = string(d.Code)
		response.MessageKey = "errors." + string(d.Code)
		if d.Field != "" {
			response.FieldErrors = []generated.FieldError{{Field: d.Field, Code: string(d.Code)}}
		}
		switch d.Code {
		case domain.CodeCursorInvalid:
			return 400, response
		case domain.CodeNotFound:
			return 404, response
		case domain.CodeVersionConflict, domain.CodeAdminEmailExists, domain.CodeLastSystemAdminRequired, domain.CodeOneTimeTokenInvalid:
			return 409, response
		case domain.CodeIdentityInvalid, domain.CodeRolePermissionInvalid, domain.CodeRoleProtected:
			return 422, response
		}
	}
	return 503, response
}

var _ = strconv.Itoa
var _ = time.Time{}
