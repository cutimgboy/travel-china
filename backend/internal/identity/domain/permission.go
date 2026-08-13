package domain

import (
	"sort"
	"strings"
)

type PermissionCode string
type DelegationPolicy string
type PermissionStatus string

const (
	PermissionPOIRead     PermissionCode = "content.poi.read"
	PermissionPOIWrite    PermissionCode = "content.poi.write"
	PermissionPOIPublish  PermissionCode = "content.poi.publish"
	PermissionPOIImport   PermissionCode = "content.poi.import"
	PermissionAdminRead   PermissionCode = "identity.admin.read"
	PermissionAdminManage PermissionCode = "identity.admin.manage"
	PermissionRBACRead    PermissionCode = "identity.rbac.read"
	PermissionRBACManage  PermissionCode = "identity.rbac.manage"

	DelegationAssignable DelegationPolicy = "assignable"
	DelegationSystemOnly DelegationPolicy = "system_only"

	PermissionActive  PermissionStatus = "active"
	PermissionRetired PermissionStatus = "retired"
)

type Permission struct {
	Code             PermissionCode
	Module           string
	Description      string
	DelegationPolicy DelegationPolicy
	Status           PermissionStatus
}

type PermissionCatalog struct{ byCode map[PermissionCode]Permission }

func NewPermissionCatalog(permissions []Permission) (PermissionCatalog, error) {
	catalog := PermissionCatalog{byCode: make(map[PermissionCode]Permission, len(permissions))}
	for _, permission := range permissions {
		if permission.Code == "" || strings.TrimSpace(permission.Module) == "" ||
			(permission.DelegationPolicy != DelegationAssignable && permission.DelegationPolicy != DelegationSystemOnly) ||
			(permission.Status != PermissionActive && permission.Status != PermissionRetired) {
			return PermissionCatalog{}, &Error{Code: CodeRolePermissionInvalid}
		}
		if _, exists := catalog.byCode[permission.Code]; exists {
			return PermissionCatalog{}, &Error{Code: CodeRolePermissionInvalid}
		}
		catalog.byCode[permission.Code] = permission
	}
	return catalog, nil
}

func DefaultPermissionCatalog() (PermissionCatalog, error) {
	return NewPermissionCatalog([]Permission{
		{PermissionPOIRead, "content", "Read POI content", DelegationAssignable, PermissionActive},
		{PermissionPOIWrite, "content", "Create and edit POI content", DelegationAssignable, PermissionActive},
		{PermissionPOIPublish, "content", "Publish and offline POI content", DelegationAssignable, PermissionActive},
		{PermissionPOIImport, "content", "Import and reconcile POI content", DelegationAssignable, PermissionActive},
		{PermissionAdminRead, "identity", "Read administrator accounts", DelegationSystemOnly, PermissionActive},
		{PermissionAdminManage, "identity", "Manage administrator accounts", DelegationSystemOnly, PermissionActive},
		{PermissionRBACRead, "identity", "Read roles and permissions", DelegationSystemOnly, PermissionActive},
		{PermissionRBACManage, "identity", "Manage roles and assignments", DelegationSystemOnly, PermissionActive},
	})
}

func (c PermissionCatalog) Lookup(code PermissionCode) (Permission, bool) {
	permission, ok := c.byCode[code]
	return permission, ok
}

func (c PermissionCatalog) ActiveCodes() []PermissionCode {
	codes := make([]PermissionCode, 0, len(c.byCode))
	for code, permission := range c.byCode {
		if permission.Status == PermissionActive {
			codes = append(codes, code)
		}
	}
	sort.Slice(codes, func(i, j int) bool { return codes[i] < codes[j] })
	return codes
}
