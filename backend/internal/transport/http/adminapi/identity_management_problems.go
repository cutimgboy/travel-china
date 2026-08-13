package adminapi

import (
	"context"
	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"net/http"
)

func managementListAdminsProblem(ctx context.Context, e error) generated.ListAdminsResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 400:
		return generated.ListAdmins400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 401:
		return generated.ListAdmins401ApplicationProblemPlusJSONResponse(b)
	case 403:
		return generated.ListAdmins403ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.ListAdmins503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementGetAdminProblem(ctx context.Context, e error) generated.GetAdminResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.GetAdmin401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.GetAdmin403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.GetAdmin404ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.GetAdmin503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementCreateAdminProblem(ctx context.Context, e error) generated.CreateAdminResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.CreateAdmin401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.CreateAdmin403ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.CreateAdmin409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.CreateAdmin422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.CreateAdmin503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementUpdateAdminProblem(ctx context.Context, e error) generated.UpdateAdminResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.UpdateAdmin401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.UpdateAdmin403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.UpdateAdmin404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.UpdateAdmin409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.UpdateAdmin422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.UpdateAdmin503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementDisableAdminProblem(ctx context.Context, e error) generated.DisableAdminResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.DisableAdmin401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.DisableAdmin403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.DisableAdmin404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.DisableAdmin409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.DisableAdmin422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.DisableAdmin503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementEnableAdminProblem(ctx context.Context, e error) generated.EnableAdminResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.EnableAdmin401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.EnableAdmin403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.EnableAdmin404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.EnableAdmin409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.EnableAdmin422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.EnableAdmin503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementInvitationProblem(ctx context.Context, e error) generated.CreateAdminInvitationResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.CreateAdminInvitation401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.CreateAdminInvitation403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.CreateAdminInvitation404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.CreateAdminInvitation409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.CreateAdminInvitation422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.CreateAdminInvitation503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementPasswordResetProblem(ctx context.Context, e error) generated.CreateAdminPasswordResetResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.CreateAdminPasswordReset401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.CreateAdminPasswordReset403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.CreateAdminPasswordReset404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.CreateAdminPasswordReset409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.CreateAdminPasswordReset422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.CreateAdminPasswordReset503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementReplaceAdminRolesProblem(ctx context.Context, e error) generated.ReplaceAdminRolesResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.ReplaceAdminRoles401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.ReplaceAdminRoles403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.ReplaceAdminRoles404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.ReplaceAdminRoles409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.ReplaceAdminRoles422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.ReplaceAdminRoles503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementListPermissionsProblem(ctx context.Context, e error) generated.ListPermissionsResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 400:
		return generated.ListPermissions400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 401:
		return generated.ListPermissions401ApplicationProblemPlusJSONResponse(b)
	case 403:
		return generated.ListPermissions403ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.ListPermissions503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementListRolesProblem(ctx context.Context, e error) generated.ListRolesResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 400:
		return generated.ListRoles400ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 401:
		return generated.ListRoles401ApplicationProblemPlusJSONResponse(b)
	case 403:
		return generated.ListRoles403ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.ListRoles503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementGetRoleProblem(ctx context.Context, e error) generated.GetRoleResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.GetRole401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.GetRole403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.GetRole404ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.GetRole503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementCreateRoleProblem(ctx context.Context, e error) generated.CreateRoleResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.CreateRole401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.CreateRole403ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.CreateRole409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.CreateRole422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.CreateRole503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementUpdateRoleProblem(ctx context.Context, e error) generated.UpdateRoleResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.UpdateRole401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.UpdateRole403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.UpdateRole404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.UpdateRole409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.UpdateRole422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.UpdateRole503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementDisableRoleProblem(ctx context.Context, e error) generated.DisableRoleResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.DisableRole401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.DisableRole403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.DisableRole404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.DisableRole409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.DisableRole422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.DisableRole503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementEnableRoleProblem(ctx context.Context, e error) generated.EnableRoleResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.EnableRole401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.EnableRole403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.EnableRole404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.EnableRole409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.EnableRole422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.EnableRole503ApplicationProblemPlusJSONResponse(b)
	}
}
func managementReplaceRolePermissionsProblem(ctx context.Context, e error) generated.ReplaceRolePermissionsResponseObject {
	s, b := managementProblem(ctx, e)
	switch s {
	case 401:
		return generated.ReplaceRolePermissions401ApplicationProblemPlusJSONResponse{ApiErrorApplicationProblemPlusJSONResponse: generated.ApiErrorApplicationProblemPlusJSONResponse(b)}
	case 403:
		return generated.ReplaceRolePermissions403ApplicationProblemPlusJSONResponse(b)
	case 404:
		return generated.ReplaceRolePermissions404ApplicationProblemPlusJSONResponse(b)
	case 409:
		return generated.ReplaceRolePermissions409ApplicationProblemPlusJSONResponse(b)
	case 422:
		return generated.ReplaceRolePermissions422ApplicationProblemPlusJSONResponse(b)
	default:
		return generated.ReplaceRolePermissions503ApplicationProblemPlusJSONResponse(b)
	}
}

var _ = http.StatusOK
