package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/mail"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

const OneTimeTokenLifetime = 30 * time.Minute

type ManagementActor struct {
	Principal domain.AdminPrincipal
	Metadata  RequestMetadata
}

type ListInput struct {
	Limit     int
	AfterID   uuid.UUID
	AfterCode domain.PermissionCode
}

type AdminView struct {
	ID                   uuid.UUID
	Email                string
	DisplayName          string
	Status               domain.AccountStatus
	Locale               string
	Note                 string
	Roles                []RoleView
	EffectivePermissions []domain.PermissionCode
	LastLoginAt          *time.Time
	Version              int64
}

type AdminPage struct {
	Items []AdminView
	Next  *uuid.UUID
}

type RoleView struct {
	ID              uuid.UUID
	Code            string
	DisplayName     string
	Description     string
	Kind            domain.RoleKind
	Status          domain.RoleStatus
	Protected       bool
	PermissionCodes []domain.PermissionCode
	Version         int64
}

type RolePage struct {
	Items []RoleView
	Next  *uuid.UUID
}

type PermissionPage struct {
	Items []domain.Permission
	Next  *domain.PermissionCode
}

type IssuedToken struct {
	TokenID    []byte
	KeyVersion uint32
	Purpose    domain.TokenPurpose
	Context    string
	ExpiresAt  time.Time
}

type OneTimeGrant struct {
	Token     secret.OneTimeToken
	ExpiresAt time.Time
}

type AdminGrant struct {
	Admin AdminView
	OneTimeGrant
}

type CreateAdminCommand struct {
	Email, DisplayName, Locale, Note, IdempotencyKey string
	RoleIDs                                          []uuid.UUID
	Metadata                                         RequestMetadata
}

type CreateAdminInput struct {
	Actor, AdminID                   uuid.UUID
	ActorName                        string
	ActorSessionID                   uuid.UUID
	ActorRoleCodes                   []string
	Email, EmailNormalized           string
	DisplayName, Locale, Note        string
	RoleIDs                          []uuid.UUID
	Token                            IssuedToken
	TokenDigest                      [sha256.Size]byte
	IdempotencyDigest, RequestDigest [sha256.Size]byte
	IdempotencyKey                   string // deliberately always empty; protects the port boundary
	Now                              time.Time
	Metadata                         RequestMetadata
}

type CreateAdminResult struct {
	Admin AdminView
	Token IssuedToken
}

type AdminMutation string

const (
	AdminUpdateProfile AdminMutation = "update_profile"
	AdminReplaceRoles  AdminMutation = "replace_roles"
	AdminDisable       AdminMutation = "disable"
	AdminEnable        AdminMutation = "enable"
)

type AdminMutationInput struct {
	Actor                            ManagementActor
	Operation                        AdminMutation
	AdminID                          uuid.UUID
	ExpectedVersion                  int64
	DisplayName, Locale, Note        string
	RoleIDs                          []uuid.UUID
	IdempotencyDigest, RequestDigest [sha256.Size]byte
	Now                              time.Time
}

type IssueAdminTokenInput struct {
	Actor                            ManagementActor
	AdminID                          uuid.UUID
	ExpectedVersion                  int64
	Purpose                          domain.TokenPurpose
	Candidate                        IssuedToken
	TokenDigest                      [sha256.Size]byte
	IdempotencyDigest, RequestDigest [sha256.Size]byte
	Now                              time.Time
}

type CreateRoleInput struct {
	Actor                            ManagementActor
	RoleID                           uuid.UUID
	Code, DisplayName, Description   string
	PermissionCodes                  []domain.PermissionCode
	IdempotencyDigest, RequestDigest [sha256.Size]byte
	Now                              time.Time
}

type RoleMutation string

const (
	RoleUpdateProfile      RoleMutation = "update_profile"
	RoleReplacePermissions RoleMutation = "replace_permissions"
	RoleDisable            RoleMutation = "disable"
	RoleEnable             RoleMutation = "enable"
)

type RoleMutationInput struct {
	Actor                            ManagementActor
	Operation                        RoleMutation
	RoleID                           uuid.UUID
	ExpectedVersion                  int64
	DisplayName, Description         string
	PermissionCodes                  []domain.PermissionCode
	IdempotencyDigest, RequestDigest [sha256.Size]byte
	Now                              time.Time
}

type AdministrationStore interface {
	ListAdmins(context.Context, ListInput, ManagementActor) (AdminPage, error)
	GetAdmin(context.Context, uuid.UUID, ManagementActor) (AdminView, error)
	ListPermissions(context.Context, ListInput, ManagementActor) (PermissionPage, error)
	ListRoles(context.Context, ListInput, ManagementActor) (RolePage, error)
	GetRole(context.Context, uuid.UUID, ManagementActor) (RoleView, error)
	CreateAdmin(context.Context, CreateAdminInput) (CreateAdminResult, error)
	MutateAdmin(context.Context, AdminMutationInput) (AdminView, error)
	IssueAdminToken(context.Context, IssueAdminTokenInput) (IssuedToken, error)
	CreateRole(context.Context, CreateRoleInput) (RoleView, error)
	MutateRole(context.Context, RoleMutationInput) (RoleView, error)
}

type Administration interface {
	ListAdmins(context.Context, ManagementActor, ListInput) (AdminPage, error)
	GetAdmin(context.Context, ManagementActor, uuid.UUID) (AdminView, error)
	CreateAdmin(context.Context, ManagementActor, CreateAdminCommand) (AdminGrant, error)
	UpdateAdmin(context.Context, ManagementActor, uuid.UUID, int64, string, string, string, string) (AdminView, error)
	ReplaceAdminRoles(context.Context, ManagementActor, uuid.UUID, int64, []uuid.UUID, string) (AdminView, error)
	DisableAdmin(context.Context, ManagementActor, uuid.UUID, int64, string) (AdminView, error)
	EnableAdmin(context.Context, ManagementActor, uuid.UUID, int64, string) (AdminView, error)
	IssueInvitation(context.Context, ManagementActor, uuid.UUID, int64, string) (OneTimeGrant, error)
	IssuePasswordReset(context.Context, ManagementActor, uuid.UUID, int64, string) (OneTimeGrant, error)
	ListPermissions(context.Context, ManagementActor, ListInput) (PermissionPage, error)
	ListRoles(context.Context, ManagementActor, ListInput) (RolePage, error)
	GetRole(context.Context, ManagementActor, uuid.UUID) (RoleView, error)
	CreateRole(context.Context, ManagementActor, CreateRoleCommand) (RoleView, error)
	UpdateRole(context.Context, ManagementActor, uuid.UUID, int64, string, string, string) (RoleView, error)
	ReplaceRolePermissions(context.Context, ManagementActor, uuid.UUID, int64, []domain.PermissionCode, string) (RoleView, error)
	DisableRole(context.Context, ManagementActor, uuid.UUID, int64, string) (RoleView, error)
	EnableRole(context.Context, ManagementActor, uuid.UUID, int64, string) (RoleView, error)
}

type administrationService struct {
	store          AdministrationStore
	codec          *secret.OneTimeTokenCodec
	idempotencyKey []byte
	now            Clock
	newID          IDGenerator
}

func NewAdministration(store AdministrationStore, codec *secret.OneTimeTokenCodec, idempotencyKey []byte, now Clock, newID IDGenerator) (Administration, error) {
	if store == nil || codec == nil || len(idempotencyKey) < 32 || now == nil || newID == nil {
		return nil, errors.New("invalid administration dependency")
	}
	return &administrationService{store: store, codec: codec, idempotencyKey: append([]byte(nil), idempotencyKey...), now: now, newID: newID}, nil
}

func (s *administrationService) ListAdmins(ctx context.Context, actor ManagementActor, in ListInput) (AdminPage, error) {
	return s.store.ListAdmins(ctx, normalizeList(in), actor)
}
func (s *administrationService) GetAdmin(ctx context.Context, actor ManagementActor, id uuid.UUID) (AdminView, error) {
	return s.store.GetAdmin(ctx, id, actor)
}
func (s *administrationService) ListPermissions(ctx context.Context, actor ManagementActor, in ListInput) (PermissionPage, error) {
	return s.store.ListPermissions(ctx, normalizeList(in), actor)
}
func (s *administrationService) ListRoles(ctx context.Context, actor ManagementActor, in ListInput) (RolePage, error) {
	return s.store.ListRoles(ctx, normalizeList(in), actor)
}
func (s *administrationService) GetRole(ctx context.Context, actor ManagementActor, id uuid.UUID) (RoleView, error) {
	return s.store.GetRole(ctx, id, actor)
}

func normalizeList(in ListInput) ListInput {
	if in.Limit <= 0 || in.Limit > 100 {
		in.Limit = 20
	}
	return in
}

func (s *administrationService) CreateAdmin(ctx context.Context, actor ManagementActor, command CreateAdminCommand) (AdminGrant, error) {
	normalized, ok := normalizeAdminEmail(command.Email)
	displayName := strings.TrimSpace(command.DisplayName)
	locale := command.Locale
	if strings.TrimSpace(locale) == "" {
		locale = "zh-CN"
	}
	locale = strings.TrimSpace(locale)
	note := command.Note
	if !ok || !validUnicodeLength(displayName, 1, 200) || !validLocale(locale) || !validUnicodeLength(note, 0, 2000) || duplicateUUIDs(command.RoleIDs) || command.IdempotencyKey == "" {
		return AdminGrant{}, &domain.Error{Code: domain.CodeIdentityInvalid}
	}
	adminID := s.newID()
	now := s.now().UTC()
	request := requestDigest("admin.create", struct {
		Email, Name, Locale, Note string
		Roles                     []uuid.UUID
	}{normalized, displayName, locale, note, sortedUUIDs(command.RoleIDs)})
	idem := s.idempotencyDigest(actor.Principal.AdminID, "admin.create", command.IdempotencyKey)
	contextValue := tokenContext(domain.TokenActivation, actor.Principal.AdminID, adminID, "admin.create", idem, request)
	token, err := s.codec.Issue(string(domain.TokenActivation), contextValue)
	if err != nil {
		return AdminGrant{}, err
	}
	issued := IssuedToken{TokenID: token.TokenID(), KeyVersion: token.KeyVersion(), Purpose: domain.TokenActivation, Context: contextValue, ExpiresAt: now.Add(OneTimeTokenLifetime)}
	result, err := s.store.CreateAdmin(ctx, CreateAdminInput{Actor: actor.Principal.AdminID, AdminID: adminID, ActorName: actor.Principal.DisplayName, ActorSessionID: actor.Principal.SessionID, ActorRoleCodes: sortedStrings(actor.Principal.RoleCodes), Email: strings.TrimSpace(command.Email), EmailNormalized: normalized, DisplayName: displayName, Locale: locale, Note: note, RoleIDs: sortedUUIDs(command.RoleIDs), Token: issued, TokenDigest: token.Digest(), IdempotencyDigest: idem, RequestDigest: request, Now: now, Metadata: command.Metadata})
	if err != nil {
		return AdminGrant{}, err
	}
	reconstructed, err := s.reconstruct(result.Token)
	if err != nil {
		return AdminGrant{}, err
	}
	return AdminGrant{Admin: result.Admin, OneTimeGrant: OneTimeGrant{Token: reconstructed, ExpiresAt: result.Token.ExpiresAt}}, nil
}

func (s *administrationService) mutateAdmin(ctx context.Context, actor ManagementActor, operation AdminMutation, id uuid.UUID, version int64, name, locale, note string, roles []uuid.UUID, key string) (AdminView, error) {
	name, locale = strings.TrimSpace(name), strings.TrimSpace(locale)
	if id == uuid.Nil || version <= 0 || key == "" || duplicateUUIDs(roles) || operation == AdminUpdateProfile && (!validUnicodeLength(name, 1, 200) || !validLocale(locale) || !validUnicodeLength(note, 0, 2000)) {
		return AdminView{}, &domain.Error{Code: domain.CodeIdentityInvalid}
	}
	request := requestDigest("admin."+string(operation), struct {
		ID                 uuid.UUID
		Version            int64
		Name, Locale, Note string
		Roles              []uuid.UUID
	}{id, version, name, locale, note, sortedUUIDs(roles)})
	return s.store.MutateAdmin(ctx, AdminMutationInput{Actor: actor, Operation: operation, AdminID: id, ExpectedVersion: version, DisplayName: name, Locale: locale, Note: note, RoleIDs: sortedUUIDs(roles), IdempotencyDigest: s.idempotencyDigest(actor.Principal.AdminID, "admin."+string(operation), key), RequestDigest: request, Now: s.now().UTC()})
}
func (s *administrationService) UpdateAdmin(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, name, locale, note, key string) (AdminView, error) {
	return s.mutateAdmin(ctx, a, AdminUpdateProfile, id, v, name, locale, note, nil, key)
}
func (s *administrationService) ReplaceAdminRoles(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, roles []uuid.UUID, key string) (AdminView, error) {
	return s.mutateAdmin(ctx, a, AdminReplaceRoles, id, v, "", "", "", roles, key)
}
func (s *administrationService) DisableAdmin(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, key string) (AdminView, error) {
	return s.mutateAdmin(ctx, a, AdminDisable, id, v, "", "", "", nil, key)
}
func (s *administrationService) EnableAdmin(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, key string) (AdminView, error) {
	return s.mutateAdmin(ctx, a, AdminEnable, id, v, "", "", "", nil, key)
}

func (s *administrationService) issue(ctx context.Context, actor ManagementActor, id uuid.UUID, version int64, purpose domain.TokenPurpose, key string) (OneTimeGrant, error) {
	if id == uuid.Nil || version <= 0 || key == "" {
		return OneTimeGrant{}, &domain.Error{Code: domain.CodeIdentityInvalid}
	}
	op := "admin.invitation"
	if purpose == domain.TokenPasswordReset {
		op = "admin.password_reset"
	}
	request := requestDigest(op, struct {
		ID      uuid.UUID
		Version int64
	}{id, version})
	idem := s.idempotencyDigest(actor.Principal.AdminID, op, key)
	contextValue := tokenContext(purpose, actor.Principal.AdminID, id, op, idem, request)
	token, err := s.codec.Issue(string(purpose), contextValue)
	if err != nil {
		return OneTimeGrant{}, err
	}
	now := s.now().UTC()
	candidate := IssuedToken{TokenID: token.TokenID(), KeyVersion: token.KeyVersion(), Purpose: purpose, Context: contextValue, ExpiresAt: now.Add(OneTimeTokenLifetime)}
	issued, err := s.store.IssueAdminToken(ctx, IssueAdminTokenInput{Actor: actor, AdminID: id, ExpectedVersion: version, Purpose: purpose, Candidate: candidate, TokenDigest: token.Digest(), IdempotencyDigest: idem, RequestDigest: request, Now: now})
	if err != nil {
		return OneTimeGrant{}, err
	}
	rebuilt, err := s.reconstruct(issued)
	if err != nil {
		return OneTimeGrant{}, err
	}
	return OneTimeGrant{Token: rebuilt, ExpiresAt: issued.ExpiresAt}, nil
}
func (s *administrationService) IssueInvitation(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, key string) (OneTimeGrant, error) {
	return s.issue(ctx, a, id, v, domain.TokenActivation, key)
}
func (s *administrationService) IssuePasswordReset(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, key string) (OneTimeGrant, error) {
	return s.issue(ctx, a, id, v, domain.TokenPasswordReset, key)
}

type CreateRoleCommand struct {
	Code, DisplayName, Description, IdempotencyKey string
	PermissionCodes                                []domain.PermissionCode
}

func (s *administrationService) CreateRole(ctx context.Context, actor ManagementActor, c CreateRoleCommand) (RoleView, error) {
	code := strings.ToLower(strings.TrimSpace(c.Code))
	displayName := strings.TrimSpace(c.DisplayName)
	if !validRoleCode(code) || !validUnicodeLength(displayName, 1, 200) || !validUnicodeLength(c.Description, 0, 1000) || c.IdempotencyKey == "" || !assignablePermissions(c.PermissionCodes) {
		return RoleView{}, &domain.Error{Code: domain.CodeRolePermissionInvalid}
	}
	permissions := sortedPermissions(c.PermissionCodes)
	request := requestDigest("role.create", struct {
		Code, Name, Description string
		Permissions             []domain.PermissionCode
	}{code, displayName, c.Description, permissions})
	return s.store.CreateRole(ctx, CreateRoleInput{Actor: actor, RoleID: s.newID(), Code: code, DisplayName: displayName, Description: c.Description, PermissionCodes: permissions, IdempotencyDigest: s.idempotencyDigest(actor.Principal.AdminID, "role.create", c.IdempotencyKey), RequestDigest: request, Now: s.now().UTC()})
}
func (s *administrationService) mutateRole(ctx context.Context, a ManagementActor, op RoleMutation, id uuid.UUID, v int64, name, desc string, codes []domain.PermissionCode, key string) (RoleView, error) {
	name = strings.TrimSpace(name)
	if id == uuid.Nil || v <= 0 || key == "" || op == RoleUpdateProfile && (!validUnicodeLength(name, 1, 200) || !validUnicodeLength(desc, 0, 1000)) || op == RoleReplacePermissions && !assignablePermissions(codes) {
		return RoleView{}, &domain.Error{Code: domain.CodeRolePermissionInvalid}
	}
	codes = sortedPermissions(codes)
	request := requestDigest("role."+string(op), struct {
		ID                uuid.UUID
		Version           int64
		Name, Description string
		Permissions       []domain.PermissionCode
	}{id, v, name, desc, codes})
	return s.store.MutateRole(ctx, RoleMutationInput{Actor: a, Operation: op, RoleID: id, ExpectedVersion: v, DisplayName: name, Description: desc, PermissionCodes: codes, IdempotencyDigest: s.idempotencyDigest(a.Principal.AdminID, "role."+string(op), key), RequestDigest: request, Now: s.now().UTC()})
}
func (s *administrationService) UpdateRole(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, name, desc, key string) (RoleView, error) {
	return s.mutateRole(ctx, a, RoleUpdateProfile, id, v, name, desc, nil, key)
}
func (s *administrationService) ReplaceRolePermissions(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, c []domain.PermissionCode, key string) (RoleView, error) {
	return s.mutateRole(ctx, a, RoleReplacePermissions, id, v, "", "", c, key)
}
func (s *administrationService) DisableRole(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, key string) (RoleView, error) {
	return s.mutateRole(ctx, a, RoleDisable, id, v, "", "", nil, key)
}
func (s *administrationService) EnableRole(ctx context.Context, a ManagementActor, id uuid.UUID, v int64, key string) (RoleView, error) {
	return s.mutateRole(ctx, a, RoleEnable, id, v, "", "", nil, key)
}

func (s *administrationService) reconstruct(in IssuedToken) (secret.OneTimeToken, error) {
	if in.ExpiresAt.IsZero() || !s.now().Before(in.ExpiresAt) || len(in.TokenID) != secret.TokenBytes {
		return secret.OneTimeToken{}, &domain.Error{Code: domain.CodeOneTimeTokenInvalid}
	}
	return s.codec.Reconstruct(in.TokenID, in.KeyVersion, string(in.Purpose), in.Context)
}
func (s *administrationService) idempotencyDigest(actor uuid.UUID, operation, key string) [sha256.Size]byte {
	mac := hmac.New(sha256.New, s.idempotencyKey)
	mac.Write([]byte("travel-china/admin-management-idempotency/v1\x00"))
	mac.Write(actor[:])
	mac.Write([]byte("\x00" + operation + "\x00" + key))
	var out [sha256.Size]byte
	copy(out[:], mac.Sum(nil))
	return out
}
func requestDigest(operation string, value any) [sha256.Size]byte {
	raw, _ := json.Marshal(value)
	return sha256.Sum256(append([]byte(operation+"\x00"), raw...))
}
func tokenContext(p domain.TokenPurpose, actor, target uuid.UUID, op string, idem, request [sha256.Size]byte) string {
	return string(p) + "|" + actor.String() + "|" + target.String() + "|" + op + "|" + hex.EncodeToString(idem[:]) + "|" + hex.EncodeToString(request[:])
}
func normalizeAdminEmail(v string) (string, bool) {
	n := strings.ToLower(strings.TrimSpace(v))
	a, e := mail.ParseAddress(n)
	return n, e == nil && a.Address == n && len(n) <= 320
}
func duplicateUUIDs(v []uuid.UUID) bool {
	seen := map[uuid.UUID]struct{}{}
	for _, id := range v {
		if id == uuid.Nil {
			return true
		}
		if _, ok := seen[id]; ok {
			return true
		}
		seen[id] = struct{}{}
	}
	return false
}
func sortedUUIDs(v []uuid.UUID) []uuid.UUID {
	out := append([]uuid.UUID(nil), v...)
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}
func sortedStrings(v []string) []string {
	out := append([]string(nil), v...)
	sort.Strings(out)
	return out
}
func sortedPermissions(v []domain.PermissionCode) []domain.PermissionCode {
	out := append([]domain.PermissionCode(nil), v...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
func assignablePermissions(codes []domain.PermissionCode) bool {
	catalog, _ := domain.DefaultPermissionCatalog()
	seen := map[domain.PermissionCode]struct{}{}
	for _, code := range codes {
		p, ok := catalog.Lookup(code)
		if !ok || p.Status != domain.PermissionActive || p.DelegationPolicy != domain.DelegationAssignable {
			return false
		}
		if _, ok := seen[code]; ok {
			return false
		}
		seen[code] = struct{}{}
	}
	return true
}
func validRoleCode(v string) bool {
	if len(v) < 3 || len(v) > 100 {
		return false
	}
	for i, r := range v {
		if !(r >= 'a' && r <= 'z' || i > 0 && (r >= '0' && r <= '9' || r == '_')) {
			return false
		}
	}
	return true
}

func validLocale(value string) bool {
	return validUnicodeLength(value, 2, 35) && strings.TrimSpace(value) == value
}

func validUnicodeLength(value string, minimum, maximum int) bool {
	if !utf8.ValidString(value) {
		return false
	}
	length := utf8.RuneCountInString(value)
	return length >= minimum && length <= maximum
}

var _ Administration = (*administrationService)(nil)
