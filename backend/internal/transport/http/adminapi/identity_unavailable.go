package adminapi

import (
	"context"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
)

type unavailableIdentityAuth struct{}

func unavailableIdentityProblem(ctx context.Context) generated.ErrorResponse {
	return generated.ErrorResponse{RequestId: requestIDFromContext(ctx), Code: "IDENTITY_UNAVAILABLE", MessageKey: "errors.identityUnavailable", FieldErrors: []generated.FieldError{}, Retryable: true}
}

func (unavailableIdentityAuth) Activate(ctx context.Context, _ generated.ActivateRequestObject) (generated.ActivateResponseObject, error) {
	return generated.Activate503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityAuth) ChangeAdminPassword(ctx context.Context, _ generated.ChangeAdminPasswordRequestObject) (generated.ChangeAdminPasswordResponseObject, error) {
	return generated.ChangeAdminPassword503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityAuth) Login(ctx context.Context, _ generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	return generated.Login503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityAuth) ResetPassword(ctx context.Context, _ generated.ResetPasswordRequestObject) (generated.ResetPasswordResponseObject, error) {
	return generated.ResetPassword503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityAuth) GetAdminSession(ctx context.Context, _ generated.GetAdminSessionRequestObject) (generated.GetAdminSessionResponseObject, error) {
	return generated.GetAdminSession503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityAuth) RevokeAllAdminSessions(ctx context.Context, _ generated.RevokeAllAdminSessionsRequestObject) (generated.RevokeAllAdminSessionsResponseObject, error) {
	return generated.RevokeAllAdminSessions503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityAuth) ListAdminSessions(ctx context.Context, _ generated.ListAdminSessionsRequestObject) (generated.ListAdminSessionsResponseObject, error) {
	return generated.ListAdminSessions503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityAuth) RevokeAdminSession(ctx context.Context, _ generated.RevokeAdminSessionRequestObject) (generated.RevokeAdminSessionResponseObject, error) {
	return generated.RevokeAdminSession503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}

type unavailableIdentityManagement struct{}

func (unavailableIdentityManagement) ListAdmins(ctx context.Context, _ generated.ListAdminsRequestObject) (generated.ListAdminsResponseObject, error) {
	return generated.ListAdmins503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) CreateAdmin(ctx context.Context, _ generated.CreateAdminRequestObject) (generated.CreateAdminResponseObject, error) {
	return generated.CreateAdmin503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) GetAdmin(ctx context.Context, _ generated.GetAdminRequestObject) (generated.GetAdminResponseObject, error) {
	return generated.GetAdmin503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) UpdateAdmin(ctx context.Context, _ generated.UpdateAdminRequestObject) (generated.UpdateAdminResponseObject, error) {
	return generated.UpdateAdmin503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) DisableAdmin(ctx context.Context, _ generated.DisableAdminRequestObject) (generated.DisableAdminResponseObject, error) {
	return generated.DisableAdmin503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) EnableAdmin(ctx context.Context, _ generated.EnableAdminRequestObject) (generated.EnableAdminResponseObject, error) {
	return generated.EnableAdmin503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) CreateAdminInvitation(ctx context.Context, _ generated.CreateAdminInvitationRequestObject) (generated.CreateAdminInvitationResponseObject, error) {
	return generated.CreateAdminInvitation503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) CreateAdminPasswordReset(ctx context.Context, _ generated.CreateAdminPasswordResetRequestObject) (generated.CreateAdminPasswordResetResponseObject, error) {
	return generated.CreateAdminPasswordReset503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) ReplaceAdminRoles(ctx context.Context, _ generated.ReplaceAdminRolesRequestObject) (generated.ReplaceAdminRolesResponseObject, error) {
	return generated.ReplaceAdminRoles503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) ListPermissions(ctx context.Context, _ generated.ListPermissionsRequestObject) (generated.ListPermissionsResponseObject, error) {
	return generated.ListPermissions503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) ListRoles(ctx context.Context, _ generated.ListRolesRequestObject) (generated.ListRolesResponseObject, error) {
	return generated.ListRoles503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) CreateRole(ctx context.Context, _ generated.CreateRoleRequestObject) (generated.CreateRoleResponseObject, error) {
	return generated.CreateRole503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) GetRole(ctx context.Context, _ generated.GetRoleRequestObject) (generated.GetRoleResponseObject, error) {
	return generated.GetRole503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) UpdateRole(ctx context.Context, _ generated.UpdateRoleRequestObject) (generated.UpdateRoleResponseObject, error) {
	return generated.UpdateRole503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) DisableRole(ctx context.Context, _ generated.DisableRoleRequestObject) (generated.DisableRoleResponseObject, error) {
	return generated.DisableRole503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) EnableRole(ctx context.Context, _ generated.EnableRoleRequestObject) (generated.EnableRoleResponseObject, error) {
	return generated.EnableRole503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}
func (unavailableIdentityManagement) ReplaceRolePermissions(ctx context.Context, _ generated.ReplaceRolePermissionsRequestObject) (generated.ReplaceRolePermissionsResponseObject, error) {
	return generated.ReplaceRolePermissions503ApplicationProblemPlusJSONResponse(unavailableIdentityProblem(ctx)), nil
}

var _ IdentityAuthStrictHandler = unavailableIdentityAuth{}
var _ IdentityManagementStrictHandler = unavailableIdentityManagement{}
