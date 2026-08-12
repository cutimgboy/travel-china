package adminapi

import (
	"context"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
)

// IdentityAuthStrictHandler owns authentication and session strict operations.
// Ticket 03 deliberately provides only an unavailable implementation.
type IdentityAuthStrictHandler interface {
	Activate(context.Context, generated.ActivateRequestObject) (generated.ActivateResponseObject, error)
	ChangeAdminPassword(context.Context, generated.ChangeAdminPasswordRequestObject) (generated.ChangeAdminPasswordResponseObject, error)
	Login(context.Context, generated.LoginRequestObject) (generated.LoginResponseObject, error)
	ResetPassword(context.Context, generated.ResetPasswordRequestObject) (generated.ResetPasswordResponseObject, error)
	GetAdminSession(context.Context, generated.GetAdminSessionRequestObject) (generated.GetAdminSessionResponseObject, error)
	RevokeAllAdminSessions(context.Context, generated.RevokeAllAdminSessionsRequestObject) (generated.RevokeAllAdminSessionsResponseObject, error)
	ListAdminSessions(context.Context, generated.ListAdminSessionsRequestObject) (generated.ListAdminSessionsResponseObject, error)
	RevokeAdminSession(context.Context, generated.RevokeAdminSessionRequestObject) (generated.RevokeAdminSessionResponseObject, error)
}

// IdentityManagementStrictHandler owns administrator, permission, and role
// strict operations. It remains independent from POI application behavior.
type IdentityManagementStrictHandler interface {
	ListAdmins(context.Context, generated.ListAdminsRequestObject) (generated.ListAdminsResponseObject, error)
	CreateAdmin(context.Context, generated.CreateAdminRequestObject) (generated.CreateAdminResponseObject, error)
	GetAdmin(context.Context, generated.GetAdminRequestObject) (generated.GetAdminResponseObject, error)
	UpdateAdmin(context.Context, generated.UpdateAdminRequestObject) (generated.UpdateAdminResponseObject, error)
	DisableAdmin(context.Context, generated.DisableAdminRequestObject) (generated.DisableAdminResponseObject, error)
	EnableAdmin(context.Context, generated.EnableAdminRequestObject) (generated.EnableAdminResponseObject, error)
	CreateAdminInvitation(context.Context, generated.CreateAdminInvitationRequestObject) (generated.CreateAdminInvitationResponseObject, error)
	CreateAdminPasswordReset(context.Context, generated.CreateAdminPasswordResetRequestObject) (generated.CreateAdminPasswordResetResponseObject, error)
	ReplaceAdminRoles(context.Context, generated.ReplaceAdminRolesRequestObject) (generated.ReplaceAdminRolesResponseObject, error)
	ListPermissions(context.Context, generated.ListPermissionsRequestObject) (generated.ListPermissionsResponseObject, error)
	ListRoles(context.Context, generated.ListRolesRequestObject) (generated.ListRolesResponseObject, error)
	CreateRole(context.Context, generated.CreateRoleRequestObject) (generated.CreateRoleResponseObject, error)
	GetRole(context.Context, generated.GetRoleRequestObject) (generated.GetRoleResponseObject, error)
	UpdateRole(context.Context, generated.UpdateRoleRequestObject) (generated.UpdateRoleResponseObject, error)
	DisableRole(context.Context, generated.DisableRoleRequestObject) (generated.DisableRoleResponseObject, error)
	EnableRole(context.Context, generated.EnableRoleRequestObject) (generated.EnableRoleResponseObject, error)
	ReplaceRolePermissions(context.Context, generated.ReplaceRolePermissionsRequestObject) (generated.ReplaceRolePermissionsResponseObject, error)
}
