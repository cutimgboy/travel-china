package domain

import (
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

type RoleKind string
type RoleStatus string

const (
	RoleSystemAdministrator      RoleKind   = "system_administrator"
	RoleDefaultAdministrator     RoleKind   = "default_administrator"
	RoleCustom                   RoleKind   = "custom"
	RoleActive                   RoleStatus = "active"
	RoleDisabled                 RoleStatus = "disabled"
	SystemAdministratorRoleCode             = "system_administrator"
	DefaultAdministratorRoleCode            = "default_administrator"
)

type Role struct {
	ID          uuid.UUID
	Code        string
	DisplayName string
	Kind        RoleKind
	Status      RoleStatus
	Protected   bool
	Version     int64
	DisabledAt  *time.Time
}

func NewRole(id uuid.UUID, code, displayName string, kind RoleKind, status RoleStatus, protected bool, version int64) (Role, error) {
	if id == uuid.Nil || strings.TrimSpace(code) == "" || strings.TrimSpace(displayName) == "" || version <= 0 ||
		(kind != RoleSystemAdministrator && kind != RoleDefaultAdministrator && kind != RoleCustom) ||
		(status != RoleActive && status != RoleDisabled) {
		return Role{}, invalid()
	}
	if kind == RoleSystemAdministrator && (code != SystemAdministratorRoleCode || !protected || status != RoleActive) ||
		kind == RoleDefaultAdministrator && (code != DefaultAdministratorRoleCode || !protected || status != RoleActive) ||
		kind == RoleCustom && protected {
		return Role{}, &Error{Code: CodeRoleProtected}
	}
	return Role{ID: id, Code: code, DisplayName: displayName, Kind: kind, Status: status, Protected: protected, Version: version}, nil
}

func (r *Role) Disable(at time.Time) error {
	if r.Protected {
		return &Error{Code: CodeRoleProtected}
	}
	if r.Status != RoleActive {
		return invalid()
	}
	r.Status, r.DisabledAt = RoleDisabled, &at
	r.Version++
	return nil
}

func (r *Role) Enable(_ time.Time) error {
	if r.Protected {
		return &Error{Code: CodeRoleProtected}
	}
	if r.Status != RoleDisabled {
		return invalid()
	}
	r.Status, r.DisabledAt = RoleActive, nil
	r.Version++
	return nil
}

type RoleGrant struct {
	ID          uuid.UUID
	Code        string
	Kind        RoleKind
	Status      RoleStatus
	Permissions []PermissionCode
}

type AdminPrincipal struct {
	AdminID     uuid.UUID
	DisplayName string
	SessionID   uuid.UUID
	AuthVersion int64
	RoleIDs     []uuid.UUID
	RoleCodes   []string
	Permissions []PermissionCode
}

func NewAdminPrincipal(adminID uuid.UUID, displayName string, sessionID uuid.UUID, authVersion int64, grants []RoleGrant, catalog PermissionCatalog) (AdminPrincipal, error) {
	if adminID == uuid.Nil || sessionID == uuid.Nil || strings.TrimSpace(displayName) == "" || authVersion <= 0 {
		return AdminPrincipal{}, invalid()
	}
	seenRoles := make(map[uuid.UUID]struct{}, len(grants))
	seenRoleCodes := make(map[string]struct{}, len(grants))
	active := make([]RoleGrant, 0, len(grants))
	system := false
	for _, grant := range grants {
		if grant.ID == uuid.Nil || strings.TrimSpace(grant.Code) == "" {
			return AdminPrincipal{}, invalid()
		}
		if grant.Status != RoleActive && grant.Status != RoleDisabled {
			return AdminPrincipal{}, invalid()
		}
		if _, exists := seenRoles[grant.ID]; exists {
			return AdminPrincipal{}, invalid()
		}
		if _, exists := seenRoleCodes[grant.Code]; exists {
			return AdminPrincipal{}, invalid()
		}
		seenRoles[grant.ID] = struct{}{}
		seenRoleCodes[grant.Code] = struct{}{}
		if grant.Status != RoleActive {
			continue
		}
		active = append(active, grant)
		if grant.Kind == RoleSystemAdministrator && grant.Code == SystemAdministratorRoleCode {
			system = true
		}
	}
	sort.Slice(active, func(i, j int) bool { return active[i].Code < active[j].Code })
	principal := AdminPrincipal{AdminID: adminID, DisplayName: displayName, SessionID: sessionID, AuthVersion: authVersion}
	permissionSet := make(map[PermissionCode]struct{})
	for _, grant := range active {
		principal.RoleIDs = append(principal.RoleIDs, grant.ID)
		principal.RoleCodes = append(principal.RoleCodes, grant.Code)
		if system {
			continue
		}
		seenPermissions := make(map[PermissionCode]struct{}, len(grant.Permissions))
		for _, code := range grant.Permissions {
			if _, exists := seenPermissions[code]; exists {
				return AdminPrincipal{}, invalid()
			}
			seenPermissions[code] = struct{}{}
			permission, ok := catalog.Lookup(code)
			if ok && permission.Status == PermissionActive && permission.DelegationPolicy == DelegationAssignable {
				permissionSet[code] = struct{}{}
			}
		}
	}
	if system {
		principal.Permissions = catalog.ActiveCodes()
		return principal, nil
	}
	for code := range permissionSet {
		principal.Permissions = append(principal.Permissions, code)
	}
	sort.Slice(principal.Permissions, func(i, j int) bool { return principal.Permissions[i] < principal.Permissions[j] })
	return principal, nil
}

func (p AdminPrincipal) Allows(code PermissionCode) bool {
	i := sort.Search(len(p.Permissions), func(i int) bool { return p.Permissions[i] >= code })
	return i < len(p.Permissions) && p.Permissions[i] == code
}
