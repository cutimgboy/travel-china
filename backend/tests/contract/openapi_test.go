package contract_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

var (
	fixedPoiCategories = []string{"attraction", "restaurant", "museum", "shopping", "experience", "embassy"}
	fixedLocales       = []string{"en", "zh", "zh-TW", "ja", "ko", "vi", "th", "ms", "fr", "it", "id", "ru", "pt"}
)

func TestContractsValidate(t *testing.T) {
	t.Parallel()

	for _, filename := range []string{"common.yaml", "admin-v1.yaml", "public-v1.yaml"} {
		contract := loadContract(t, filename)
		if err := contract.Validate(context.Background()); err != nil {
			t.Fatalf("validate %s: %v", filename, err)
		}
	}
}

func TestAdminIdempotencyKeyIsExactlyTwoHundredCharacters(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	parameter := admin.Components.Parameters["IdempotencyKey"]
	if parameter == nil || parameter.Value == nil || parameter.Value.Schema == nil || parameter.Value.Schema.Value == nil {
		t.Fatal("admin IdempotencyKey parameter schema is missing")
	}
	schema := parameter.Value.Schema.Value
	if schema.MinLength != 1 || schema.MaxLength == nil || *schema.MaxLength != 200 {
		t.Fatalf("IdempotencyKey bounds = min:%d max:%v, want 1..200 characters", schema.MinLength, schema.MaxLength)
	}
}

func TestPoiCategoryIsTheFixedSix(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	assertExactEnum(t, common, "PoiCategory", fixedPoiCategories)
	assertExactEnum(t, common, "Locale", fixedLocales)
}

func TestPoiOpeningPeriodsExposeCalendarValidity(t *testing.T) {
	t.Parallel()

	period := schemaValue(t, loadContract(t, "common.yaml"), "PoiOpeningPeriod")
	for _, field := range []string{"validFrom", "validUntil"} {
		property := period.Properties[field]
		if property == nil || property.Value == nil {
			t.Fatalf("PoiOpeningPeriod is missing optional %s", field)
		}
		if property.Value.Type == nil || !property.Value.Type.Is("string") || property.Value.Format != "date" {
			t.Fatalf("PoiOpeningPeriod.%s = %#v, want string date", field, property.Value)
		}
	}
	if got, want := period.Required, []string{"weekday", "opensAt", "closesAt", "crossesMidnight"}; !slices.Equal(got, want) {
		t.Fatalf("PoiOpeningPeriod required = %v, want %v", got, want)
	}
}

func TestPoiPrimaryPhoneContract(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	detail := schemaValue(t, common, "PoiDetail")
	if detail.Properties["phone"] == nil {
		t.Fatal("PoiDetail is missing public phone")
	}
	if schemaValue(t, common, "PoiSummary").Properties["phone"] != nil {
		t.Fatal("PoiSummary must not expose phone")
	}

	admin := loadContract(t, "admin-v1.yaml")
	if schemaValue(t, admin, "CreatePoiRequest").Properties["phone"] == nil {
		t.Fatal("CreatePoiRequest is missing phone")
	}
	updatePhone := schemaValue(t, admin, "UpdatePoiRequest").Properties["phone"]
	if updatePhone == nil || updatePhone.Value == nil || !updatePhone.Value.Nullable {
		t.Fatal("UpdatePoiRequest.phone must be nullable")
	}
	for name, schemaRef := range common.Components.Schemas {
		if schemaRef != nil && schemaRef.Value != nil && schemaRef.Value.Properties["phoneNormalized"] != nil {
			t.Fatalf("%s exposes private phoneNormalized", name)
		}
	}
	for name, schemaRef := range admin.Components.Schemas {
		if schemaRef != nil && schemaRef.Value != nil && schemaRef.Value.Properties["phoneNormalized"] != nil {
			t.Fatalf("%s exposes private phoneNormalized", name)
		}
	}
}

func TestPoiMediaUsesLocalizedMetadata(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	media := schemaValue(t, common, "PoiMedia")
	if got, want := media.Required, []string{"mediaAssetId", "purpose", "sortOrder", "translations"}; !slices.Equal(got, want) {
		t.Fatalf("PoiMedia required = %v, want %v", got, want)
	}
	if media.Properties["altText"] != nil {
		t.Fatal("PoiMedia must not contain scalar altText")
	}
	for _, field := range []string{"cropFocusX", "cropFocusY"} {
		property := media.Properties[field]
		if property == nil || property.Value == nil || property.Value.Min == nil || property.Value.Max == nil || *property.Value.Min != 0 || *property.Value.Max != 1 {
			t.Fatalf("PoiMedia.%s must be optional and bounded 0..1", field)
		}
	}
	translations := media.Properties["translations"]
	if translations == nil || translations.Value == nil || translations.Value.Items == nil || translations.Value.Items.Value == nil {
		t.Fatal("PoiMedia is missing localized translations")
	}
	translation := schemaValue(t, common, "PoiMediaTranslation")
	if got, want := translation.Required, []string{"locale", "altText"}; !slices.Equal(got, want) {
		t.Fatalf("PoiMediaTranslation required = %v, want %v", got, want)
	}
	if translation.Properties["locale"] == nil || translation.Properties["altText"] == nil || translation.Properties["title"] == nil {
		t.Fatal("PoiMediaTranslation must expose locale, altText and optional title")
	}
	if max := translation.Properties["altText"].Value.MaxLength; max == nil || *max != 500 {
		t.Fatalf("PoiMediaTranslation.altText maxLength = %v, want 500", max)
	}
	if max := translation.Properties["title"].Value.MaxLength; max == nil || *max != 300 {
		t.Fatalf("PoiMediaTranslation.title maxLength = %v, want 300", max)
	}
}

func TestPublicContractContainsNoAdminPaths(t *testing.T) {
	t.Parallel()

	public := loadContract(t, "public-v1.yaml")
	for path := range public.Paths.Map() {
		if len(path) >= len("/api/admin/") && path[:len("/api/admin/")] == "/api/admin/" {
			t.Fatalf("public contract exposes admin path %q", path)
		}
	}
	if public.Security != nil {
		t.Fatalf("public contract declares security %v", public.Security)
	}
}

func TestPublicPOIUsesDedicatedDeliverySchemas(t *testing.T) {
	contract := loadContract(t, "public-v1.yaml")
	list := contract.Paths.Value("/api/v1/pois").Get.Responses.Value("200").Value.Content.Get("application/json").Schema
	detail := contract.Paths.Value("/api/v1/pois/{poiId}").Get.Responses.Value("200").Value.Content.Get("application/json").Schema
	if list.Ref != "./common.yaml#/components/schemas/PoiSummaryPage" && list.Ref != "#/components/schemas/PublicPoiSummaryPage" {
		t.Fatalf("list response ref = %q", list.Ref)
	}
	if list.Ref != "#/components/schemas/PublicPoiSummaryPage" {
		t.Fatalf("list still uses shared Admin DTO: %q", list.Ref)
	}
	if detail.Ref != "#/components/schemas/PublicPoiDetail" {
		t.Fatalf("detail response ref = %q", detail.Ref)
	}
	for _, name := range []string{
		"PublicPoiSummary", "PublicPoiDetail", "PublicPoiMedia",
		"PublicCityReference", "PublicNamedReference",
	} {
		assertClosedObject(t, name, schemaValue(t, contract, name))
	}

	categoryDetails := schemaValue(t, contract, "PublicPoiCategoryDetails")
	if len(categoryDetails.OneOf) != len(fixedPoiCategories) {
		t.Fatalf("PublicPoiCategoryDetails variants = %d, want %d", len(categoryDetails.OneOf), len(fixedPoiCategories))
	}
	if categoryDetails.Discriminator == nil || categoryDetails.Discriminator.PropertyName != "category" {
		t.Fatalf("PublicPoiCategoryDetails discriminator = %#v, want category", categoryDetails.Discriminator)
	}
	if len(categoryDetails.Discriminator.Mapping) != len(fixedPoiCategories) {
		t.Fatalf("PublicPoiCategoryDetails discriminator mappings = %d, want %d", len(categoryDetails.Discriminator.Mapping), len(fixedPoiCategories))
	}
	for _, category := range fixedPoiCategories {
		if categoryDetails.Discriminator.Mapping[category].Ref == "" {
			t.Fatalf("PublicPoiCategoryDetails has no %q discriminator mapping", category)
		}
	}
	for _, name := range []string{
		"PublicAttractionPoiDetails",
		"PublicRestaurantPoiDetails",
		"PublicMuseumPoiDetails",
		"PublicShoppingPoiDetails",
		"PublicExperiencePoiDetails",
		"PublicEmbassyPoiDetails",
	} {
		assertClosedObject(t, name, schemaValue(t, contract, name))
	}

	media := schemaValue(t, contract, "PublicPoiMedia")
	for _, forbidden := range []string{"storageKey", "objectKey", "translations"} {
		if media.Properties[forbidden] != nil {
			t.Fatalf("PublicPoiMedia must not expose %q", forbidden)
		}
	}
}

func TestOperationIDsAreStable(t *testing.T) {
	t.Parallel()

	assertOperationIDs(t, loadContract(t, "admin-v1.yaml"), []string{
		"listAdminPois", "createPoi", "getAdminPoi", "updatePoi", "deletePoi",
		"replacePoiTranslations", "replacePoiMedia", "replacePoiFacilities",
		"listPoiStatusLog", "listPoiDictionaries", "listPoiEditorReferences", "publishPoi", "offlinePoi",
		"createPoiImport", "getPoiImport", "listPoiImportRecords", "resolvePoiImportRecord",
		"login", "activate", "resetPassword", "getAdminSession", "listAdminSessions",
		"revokeAdminSession", "revokeAllAdminSessions", "changeAdminPassword",
		"listAdmins", "createAdmin", "getAdmin", "updateAdmin", "replaceAdminRoles",
		"disableAdmin", "enableAdmin", "createAdminInvitation", "createAdminPasswordReset",
		"listPermissions", "listRoles", "createRole", "getRole", "updateRole",
		"replaceRolePermissions", "disableRole", "enableRole",
	})
	assertOperationIDs(t, loadContract(t, "public-v1.yaml"), []string{"listPois", "getPoi"})
}

func TestAdminIAMOperationContract(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	assertOperationIDs(t, admin, []string{
		"listAdminPois", "createPoi", "getAdminPoi", "updatePoi", "deletePoi",
		"replacePoiTranslations", "replacePoiMedia", "replacePoiFacilities",
		"listPoiStatusLog", "listPoiDictionaries", "listPoiEditorReferences", "publishPoi", "offlinePoi",
		"createPoiImport", "getPoiImport", "listPoiImportRecords", "resolvePoiImportRecord",
		"login", "activate", "resetPassword", "getAdminSession", "listAdminSessions",
		"revokeAdminSession", "revokeAllAdminSessions", "changeAdminPassword",
		"listAdmins", "createAdmin", "getAdmin", "updateAdmin", "replaceAdminRoles",
		"disableAdmin", "enableAdmin", "createAdminInvitation", "createAdminPasswordReset",
		"listPermissions", "listRoles", "createRole", "getRole", "updateRole",
		"replaceRolePermissions", "disableRole", "enableRole",
	})

	for _, operationID := range []string{"login", "activate", "resetPassword"} {
		operation := operationByID(t, admin, operationID)
		if operation.Security == nil || len(*operation.Security) != 0 {
			t.Fatalf("%s security = %#v, want explicit security: []", operationID, operation.Security)
		}
		if operation.Parameters.GetByInAndName("header", "X-CSRF-Token") != nil {
			t.Fatalf("anonymous %s must not require X-CSRF-Token", operationID)
		}
	}
	for path, item := range admin.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.Security != nil && len(*operation.Security) == 0 {
				continue
			}
			for _, status := range []string{"401", "403"} {
				if operation.Responses.Value(status) == nil {
					t.Errorf("%s %s (%s) must declare %s", method, path, operation.OperationID, status)
				}
			}
			if method == "POST" || method == "PUT" || method == "PATCH" || method == "DELETE" {
				if operation.Parameters.GetByInAndName("header", "X-CSRF-Token") == nil {
					t.Errorf("authenticated unsafe %s %s (%s) must require X-CSRF-Token", method, path, operation.OperationID)
				}
			}
		}
	}
	for _, operationID := range []string{"createAdmin", "updateAdmin", "replaceAdminRoles", "disableAdmin", "enableAdmin", "createAdminInvitation", "createAdminPasswordReset", "createRole", "updateRole", "replaceRolePermissions", "disableRole", "enableRole"} {
		operation := operationByID(t, admin, operationID)
		if operation.Parameters.GetByInAndName("header", "Idempotency-Key") == nil {
			t.Errorf("management write %s must require Idempotency-Key", operationID)
		}
		for _, status := range []string{"409", "422"} {
			if operation.Responses.Value(status) == nil {
				t.Errorf("management write %s must declare %s", operationID, status)
			}
		}
	}
}

func TestAdminIAMSecretSafeDTOs(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	for _, name := range []string{"Password", "CurrentPassword", "NewPassword"} {
		schema := schemaValue(t, admin, name)
		if !schema.WriteOnly || schema.MinLength != 15 || schema.MaxLength == nil || *schema.MaxLength != 128 {
			t.Fatalf("%s must be writeOnly with length 15..128", name)
		}
	}
	for _, operationID := range []string{"login", "changeAdminPassword", "revokeAdminSession", "revokeAllAdminSessions"} {
		if operationByID(t, admin, operationID).Responses.Value("200") == nil && operationByID(t, admin, operationID).Responses.Value("204") == nil {
			t.Fatalf("%s lacks success response", operationID)
		}
	}
	for _, operationID := range []string{"login", "changeAdminPassword", "revokeAdminSession", "revokeAllAdminSessions"} {
		operation := operationByID(t, admin, operationID)
		response := operation.Responses.Value("200")
		if response == nil {
			continue
		}
		if response.Value.Headers["Set-Cookie"] == nil {
			t.Errorf("%s successful response must declare Set-Cookie", operationID)
		}
	}
	if schemaValue(t, admin, "AdminSessionView").Properties["csrfToken"] == nil {
		t.Fatal("AdminSessionView must expose X-CSRF-Token response field")
	}
	assertOneTimeTokensAreSuccessBodyOnly(t, admin)
	for _, name := range []string{"AdminCredential", "AdminSessionView", "AdminProfile", "Role"} {
		schema := schemaValue(t, admin, name)
		for _, forbidden := range []string{"passwordHash", "tokenDigest", "authVersion", "lockReason"} {
			if schema.Properties[forbidden] != nil {
				t.Errorf("%s must not expose %s", name, forbidden)
			}
		}
	}
}

func TestAdminIAMManagementDTOsExposeCompleteV1Fields(t *testing.T) {
	t.Parallel()
	admin := loadContract(t, "admin-v1.yaml")
	assertRequiredFields(t, schemaValue(t, admin, "Role"), []string{"id", "code", "name", "description", "kind", "status", "protected", "version", "permissions"})
	assertRequiredFields(t, schemaValue(t, admin, "AdminProfile"), []string{"id", "email", "displayName", "status", "locale", "note", "version", "roles", "effectivePermissions"})
	assertRequiredFields(t, schemaValue(t, admin, "CreateAdminRequest"), []string{"email", "displayName", "roleIds"})
	assertRequiredFields(t, schemaValue(t, admin, "UpdateAdminRequest"), []string{"displayName", "locale", "note", "version"})
	assertRequiredFields(t, schemaValue(t, admin, "CreateRoleRequest"), []string{"code", "name", "description", "permissionCodes"})
	assertRequiredFields(t, schemaValue(t, admin, "UpdateRoleRequest"), []string{"name", "description", "version"})

	adminProfile := schemaValue(t, admin, "AdminProfile")
	if field := adminProfile.Properties["lastLoginAt"]; field == nil || field.Value == nil || field.Value.Format != "date-time" || slices.Contains(adminProfile.Required, "lastLoginAt") {
		t.Fatal("AdminProfile.lastLoginAt must be optional date-time")
	}
	for schemaName, bound := range map[string]struct {
		field string
		max   uint64
	}{
		"CreateAdminRequest.note":       {"note", 2000},
		"UpdateAdminRequest.note":       {"note", 2000},
		"CreateRoleRequest.description": {"description", 1000},
		"UpdateRoleRequest.description": {"description", 1000},
	} {
		parts := strings.SplitN(schemaName, ".", 2)
		property := schemaValue(t, admin, parts[0]).Properties[bound.field]
		if property == nil || property.Value == nil || property.Value.MaxLength == nil || *property.Value.MaxLength != bound.max {
			t.Fatalf("%s maxLength=%v, want %d", schemaName, property, bound.max)
		}
	}
	if got := schemaValue(t, admin, "CreateAdminRequest").Properties["locale"].Value.Default; got != "zh-CN" {
		t.Fatalf("CreateAdminRequest.locale default=%v, want zh-CN", got)
	}
	if got := schemaValue(t, admin, "CreateAdminRequest").Properties["note"].Value.Default; got != "" {
		t.Fatalf("CreateAdminRequest.note default=%v, want empty", got)
	}
}

func assertRequiredFields(t *testing.T, schema *openapi3.Schema, want []string) {
	t.Helper()
	for _, field := range want {
		if schema.Properties[field] == nil || !slices.Contains(schema.Required, field) {
			t.Errorf("schema missing required field %q (required=%v)", field, schema.Required)
		}
	}
}

func assertOneTimeTokensAreSuccessBodyOnly(t *testing.T, contract *openapi3.T) {
	t.Helper()
	tokenResponse := schemaValue(t, contract, "OneTimeTokenResponse")
	token := tokenResponse.Properties["token"]
	if token == nil || token.Value == nil || !token.Value.ReadOnly || token.Value.WriteOnly {
		t.Fatal("OneTimeTokenResponse.token must be readOnly and response-only")
	}
	for _, violation := range oneTimeTokenContractViolations(contract) {
		t.Error(violation)
	}
}

func TestAdminIAMBearerScannerRejectsNestedAndNonJSONResponseMutations(t *testing.T) {
	for _, mutation := range []struct {
		name   string
		mutate func(*openapi3.T)
	}{
		{"nested unapproved response", func(contract *openapi3.T) {
			operation := operationByID(t, contract, "listPermissions")
			operation.Responses.Value("200").Value.Content["application/json"].Schema = &openapi3.SchemaRef{Value: &openapi3.Schema{AllOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{AnyOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{OneOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{Properties: openapi3.Schemas{"items": {Value: &openapi3.Schema{Items: &openapi3.SchemaRef{Ref: "#/components/schemas/OneTimeTokenResponse", Value: contract.Components.Schemas["OneTimeTokenResponse"].Value}}}}}}}}}}}}}}}
		}},
		{"approved non-json response", func(contract *openapi3.T) {
			operation := operationByID(t, contract, "createAdminPasswordReset")
			operation.Responses.Value("200").Value.Content["text/plain"] = &openapi3.MediaType{Schema: &openapi3.SchemaRef{Ref: "#/components/schemas/OneTimeTokenResponse", Value: contract.Components.Schemas["OneTimeTokenResponse"].Value}}
		}},
		{"error response media", func(contract *openapi3.T) {
			operation := operationByID(t, contract, "createAdminPasswordReset")
			operation.Responses.Value("422").Value.Content["application/problem+json"] = &openapi3.MediaType{Schema: &openapi3.SchemaRef{Ref: "#/components/schemas/OneTimeTokenResponse", Value: contract.Components.Schemas["OneTimeTokenResponse"].Value}}
		}},
		{"path item parameter schema", func(contract *openapi3.T) {
			item := contract.Paths.Value("/api/admin/v1/permissions")
			item.Parameters = append(item.Parameters, &openapi3.ParameterRef{Value: &openapi3.Parameter{
				Name: "payload", In: openapi3.ParameterInQuery,
				Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{AllOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{Properties: openapi3.Schemas{"value": {Value: &openapi3.Schema{Items: &openapi3.SchemaRef{Ref: "#/components/schemas/OneTimeTokenResponse", Value: contract.Components.Schemas["OneTimeTokenResponse"].Value}}}}}}}}},
			}})
		}},
		{"operation parameter content", func(contract *openapi3.T) {
			operation := operationByID(t, contract, "listPermissions")
			operation.Parameters = append(operation.Parameters, &openapi3.ParameterRef{Value: &openapi3.Parameter{
				Name: "filter", In: openapi3.ParameterInQuery,
				Content: openapi3.Content{"application/json": &openapi3.MediaType{Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{AnyOf: openapi3.SchemaRefs{{Ref: "#/components/schemas/OneTimeTokenResponse", Value: contract.Components.Schemas["OneTimeTokenResponse"].Value}}}}}},
			}})
		}},
		{"csrf parameter schema", func(contract *openapi3.T) {
			operation := operationByID(t, contract, "listPermissions")
			operation.Parameters = append(operation.Parameters, &openapi3.ParameterRef{Value: &openapi3.Parameter{
				Name: "X-CSRF-Token", In: openapi3.ParameterInHeader,
				Schema: &openapi3.SchemaRef{Ref: "#/components/schemas/OneTimeTokenResponse", Value: contract.Components.Schemas["OneTimeTokenResponse"].Value},
			}})
		}},
		{"parameter additional properties schema", func(contract *openapi3.T) {
			operation := operationByID(t, contract, "listPermissions")
			operation.Parameters = append(operation.Parameters, &openapi3.ParameterRef{Value: &openapi3.Parameter{
				Name: "metadata", In: openapi3.ParameterInQuery,
				Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{AdditionalProperties: openapi3.AdditionalProperties{Schema: &openapi3.SchemaRef{Ref: "#/components/schemas/OneTimeTokenResponse", Value: contract.Components.Schemas["OneTimeTokenResponse"].Value}}}},
			}})
		}},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			contract := loadContract(t, "admin-v1.yaml")
			mutation.mutate(contract)
			if violations := oneTimeTokenContractViolations(contract); len(violations) == 0 {
				t.Fatal("mutated contract escaped one-time bearer scanner")
			}
		})
	}
}

func oneTimeTokenContractViolations(contract *openapi3.T) []string {
	var violations []string
	tokenSchema := contract.Components.Schemas["OneTimeTokenResponse"].Value
	for path, item := range contract.Paths.Map() {
		for _, parameter := range item.Parameters {
			if parameter.Value == nil {
				continue
			}
			if strings.Contains(strings.ToLower(parameter.Value.Name), "token") && !strings.EqualFold(parameter.Value.Name, "X-CSRF-Token") {
				violations = append(violations, "path item "+path+" exposes one-time token parameter "+parameter.Value.Name)
			}
			if parameterContainsOneTimeTokenSchema(parameter.Value, tokenSchema) {
				violations = append(violations, "path item "+path+" parameter "+parameter.Value.Name+" exposes OneTimeTokenResponse schema")
			}
		}
		for method, operation := range item.Operations() {
			approved := operation.OperationID == "createAdmin" || operation.OperationID == "createAdminInvitation" || operation.OperationID == "createAdminPasswordReset"
			foundApprovedSuccess := false
			if operation.RequestBody != nil && operation.RequestBody.Value != nil {
				for contentType, media := range operation.RequestBody.Value.Content {
					if media != nil && containsOneTimeTokenSchema(media.Schema, tokenSchema, map[*openapi3.Schema]bool{}) {
						violations = append(violations, method+" "+path+" exposes OneTimeTokenResponse in request body "+contentType)
					}
				}
			}
			for _, parameter := range operation.Parameters {
				if parameter.Value == nil {
					continue
				}
				if strings.Contains(strings.ToLower(parameter.Value.Name), "token") && !strings.EqualFold(parameter.Value.Name, "X-CSRF-Token") {
					violations = append(violations, method+" "+path+" exposes one-time token parameter "+parameter.Value.Name)
				}
				if parameterContainsOneTimeTokenSchema(parameter.Value, tokenSchema) {
					violations = append(violations, method+" "+path+" parameter "+parameter.Value.Name+" exposes OneTimeTokenResponse schema")
				}
			}
			for status, response := range operation.Responses.Map() {
				if response == nil || response.Value == nil {
					continue
				}
				for contentType, content := range response.Value.Content {
					if content == nil || !containsOneTimeTokenSchema(content.Schema, tokenSchema, map[*openapi3.Schema]bool{}) {
						continue
					}
					allowed := approved && status >= "200" && status < "300" && contentType == "application/json"
					if !allowed {
						violations = append(violations, method+" "+path+" exposes one-time token in forbidden "+status+" "+contentType+" response")
					}
					if allowed {
						foundApprovedSuccess = true
					}
				}
			}
			if approved && !foundApprovedSuccess {
				violations = append(violations, method+" "+path+" must expose OneTimeTokenResponse in a 2xx JSON body")
			}
		}
	}
	return violations
}

func parameterContainsOneTimeTokenSchema(parameter *openapi3.Parameter, tokenSchema *openapi3.Schema) bool {
	if parameter == nil {
		return false
	}
	if containsOneTimeTokenSchema(parameter.Schema, tokenSchema, map[*openapi3.Schema]bool{}) {
		return true
	}
	for _, media := range parameter.Content {
		if media != nil && containsOneTimeTokenSchema(media.Schema, tokenSchema, map[*openapi3.Schema]bool{}) {
			return true
		}
	}
	return false
}

func containsOneTimeTokenSchema(schema *openapi3.SchemaRef, tokenSchema *openapi3.Schema, visited map[*openapi3.Schema]bool) bool {
	if schema == nil {
		return false
	}
	if schema.Ref == "#/components/schemas/OneTimeTokenResponse" {
		return true
	}
	value := schema.Value
	if value == nil || visited[value] {
		return false
	}
	if value == tokenSchema {
		return true
	}
	visited[value] = true
	defer delete(visited, value)
	for _, nested := range []openapi3.SchemaRefs{value.AllOf, value.OneOf, value.AnyOf} {
		for _, child := range nested {
			if containsOneTimeTokenSchema(child, tokenSchema, visited) {
				return true
			}
		}
	}
	if containsOneTimeTokenSchema(value.Items, tokenSchema, visited) {
		return true
	}
	if containsOneTimeTokenSchema(value.AdditionalProperties.Schema, tokenSchema, visited) {
		return true
	}
	for _, child := range value.Properties {
		if containsOneTimeTokenSchema(child, tokenSchema, visited) {
			return true
		}
	}
	return false
}

func TestAdminProtectedOperationsDeclareForbidden(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	for path, item := range admin.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.Security != nil && len(*operation.Security) == 0 {
				continue
			}
			if operation.Responses.Value("403") == nil {
				t.Errorf("%s %s (%s) must declare 403", method, path, operation.OperationID)
			}
		}
	}
}

func TestAdminSecurityPaginationAndErrorResponse(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	errorResponse := common.Components.Schemas["ErrorResponse"]
	if errorResponse == nil || errorResponse.Value == nil {
		t.Fatal("common ErrorResponse schema is missing")
	}
	wantErrorProperties := []string{"code", "fieldErrors", "messageKey", "requestId", "retryAfterSeconds", "retryable"}
	if got := sortedKeys(errorResponse.Value.Properties); !slices.Equal(got, wantErrorProperties) {
		t.Fatalf("ErrorResponse properties = %v, want %v", got, wantErrorProperties)
	}
	wantRequired := []string{"requestId", "code", "messageKey", "fieldErrors", "retryable"}
	if got := errorResponse.Value.Required; !slices.Equal(got, wantRequired) {
		t.Fatalf("ErrorResponse required = %v, want %v", got, wantRequired)
	}
	if errorResponse.Value.AdditionalProperties.Has == nil || *errorResponse.Value.AdditionalProperties.Has {
		t.Fatal("ErrorResponse must set additionalProperties to false")
	}

	admin := loadContract(t, "admin-v1.yaml")
	if len(admin.Security) != 1 || admin.Security[0]["adminSession"] == nil {
		t.Fatalf("admin contract security = %v, want adminSession", admin.Security)
	}
	if admin.Components.SecuritySchemes["adminSession"] == nil {
		t.Fatal("adminSession security scheme is missing")
	}
	for path, item := range admin.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.OperationID == "" {
				t.Fatalf("%s %s has no operationId", method, path)
			}
			if operation.OperationID[:4] == "list" {
				assertCursorPagination(t, method, path, operation)
			}
		}
	}
	public := loadContract(t, "public-v1.yaml")
	for path, item := range public.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.OperationID == "listPois" {
				assertCursorPagination(t, method, path, operation)
			}
		}
	}
}

func TestAdminPOIListContractSupportsServerSideManagementFilters(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	operation := admin.Paths.Value("/api/admin/v1/pois").Get
	parameters := make(map[string]*openapi3.Parameter)
	for _, reference := range operation.Parameters {
		if reference != nil && reference.Value != nil {
			parameters[reference.Value.Name] = reference.Value
		}
	}
	for _, name := range []string{"keyword", "dictionaryId", "facilityId", "sort"} {
		if parameters[name] == nil {
			t.Fatalf("listAdminPois is missing %q query parameter", name)
		}
	}
	for _, name := range []string{"dictionaryId", "facilityId"} {
		if schema := parameters[name].Schema.Value; schema.Type == nil || !schema.Type.Is("string") || schema.Format != "uuid" {
			t.Fatalf("listAdminPois %s schema = %#v, want UUID string", name, schema)
		}
	}
	if got, want := stringEnum(parameters["sort"].Schema.Value.Enum), []string{"sortOrder", "updatedAt"}; !slices.Equal(got, want) {
		t.Fatalf("listAdminPois sort enum = %v, want %v", got, want)
	}

	response := schemaValue(t, admin, "AdminPoiSummaryPage")
	if got, want := response.Required, []string{"limit", "total", "overview", "items"}; !slices.Equal(got, want) {
		t.Fatalf("AdminPoiSummaryPage required = %v, want %v", got, want)
	}
	if response.Properties["nextCursor"] == nil || response.Properties["total"] == nil || response.Properties["overview"] == nil {
		t.Fatal("AdminPoiSummaryPage must expose nextCursor, total, and overview")
	}
	overview := schemaValue(t, admin, "AdminPoiListOverview")
	if got, want := overview.Required, []string{"all", "draft", "online", "offline", "translationMissing"}; !slices.Equal(got, want) {
		t.Fatalf("AdminPoiListOverview required = %v, want %v", got, want)
	}
}

func TestEveryAdminOperationDeclaresForbiddenResponse(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	for path, item := range admin.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.Responses.Value("403") == nil {
				t.Errorf("%s %s (%s) is missing declared 403 response", method, path, operation.OperationID)
			}
		}
	}
}

func TestPoiContractsModelSEOAndTypedCategoryDetails(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	translation := schemaValue(t, common, "PoiTranslation")
	for _, field := range []string{"seoTitle", "seoDescription"} {
		if translation.Properties[field] == nil {
			t.Fatalf("PoiTranslation is missing approved SEO field %q", field)
		}
	}

	categoryDetails := schemaValue(t, common, "PoiCategoryDetails")
	if len(categoryDetails.OneOf) != len(fixedPoiCategories) {
		t.Fatalf("PoiCategoryDetails variants = %d, want %d fixed POI categories", len(categoryDetails.OneOf), len(fixedPoiCategories))
	}
	for _, schemaName := range []string{
		"AttractionPoiDetails",
		"RestaurantPoiDetails",
		"MuseumPoiDetails",
		"ShoppingPoiDetails",
		"ExperiencePoiDetails",
		"EmbassyPoiDetails",
	} {
		assertClosedObject(t, schemaName, schemaValue(t, common, schemaName))
	}
	for _, field := range []string{"category", "cuisineId", "isHalal", "isVegetarian", "priceRange"} {
		if schemaValue(t, common, "RestaurantPoiDetails").Properties[field] == nil {
			t.Fatalf("RestaurantPoiDetails is missing %q", field)
		}
	}
	for _, field := range []string{"countryCode", "missionType", "phone", "emergencyPhone", "website", "email", "consularHours", "visaService", "visaAppointmentUrl"} {
		if schemaValue(t, common, "EmbassyPoiDetails").Properties[field] == nil {
			t.Fatalf("EmbassyPoiDetails is missing %q", field)
		}
	}
	for schemaName, field := range map[string]string{
		"AttractionPoiDetails": "typeId",
		"MuseumPoiDetails":     "typeId",
		"ShoppingPoiDetails":   "shoppingTypeId",
		"ExperiencePoiDetails": "categoryId",
	} {
		if schemaValue(t, common, schemaName).Properties[field] == nil {
			t.Fatalf("%s is missing controlled dictionary ID %q", schemaName, field)
		}
	}
	priceRange := schemaValue(t, common, "PriceRange")
	if priceRange.Min == nil || *priceRange.Min != 1 || priceRange.Max == nil || *priceRange.Max != 5 {
		t.Fatalf("PriceRange bounds = min %v max %v, want 1..5", priceRange.Min, priceRange.Max)
	}
	if schemaValue(t, common, "PoiDetail").Properties["categoryDetails"] == nil {
		t.Fatal("PoiDetail is missing typed categoryDetails")
	}

	admin := loadContract(t, "admin-v1.yaml")
	for _, requestName := range []string{"CreatePoiRequest", "UpdatePoiRequest"} {
		if schemaValue(t, admin, requestName).Properties["categoryDetails"] == nil {
			t.Fatalf("%s is missing typed categoryDetails", requestName)
		}
	}
}

func TestPoiLocalizedCategoryCopyLivesInTranslations(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	translation := schemaValue(t, common, "PoiTranslation")
	for _, field := range []string{"bestTimeToVisit", "tips", "freePolicy", "collectionHighlights"} {
		if translation.Properties[field] == nil {
			t.Fatalf("PoiTranslation is missing localized field %q", field)
		}
	}
	for schemaName, fields := range map[string][]string{
		"AttractionPoiDetails": {"bestTimeToVisit", "tips"},
		"MuseumPoiDetails":     {"freePolicy", "collectionHighlights"},
	} {
		for _, field := range fields {
			if schemaValue(t, common, schemaName).Properties[field] != nil {
				t.Fatalf("%s must not expose non-localized %q", schemaName, field)
			}
		}
	}
}

func TestAdminPoiSortOrderContract(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	for _, schemaName := range []string{"PoiSummary", "PoiDetail"} {
		schema := schemaValue(t, common, schemaName)
		property := schema.Properties["sortOrder"]
		if property == nil || property.Value == nil || property.Value.Type == nil || !property.Value.Type.Is("integer") {
			t.Fatalf("%s.sortOrder must be an integer", schemaName)
		}
		if !slices.Contains(schema.Required, "sortOrder") {
			t.Fatalf("%s.sortOrder must be required", schemaName)
		}
	}

	admin := loadContract(t, "admin-v1.yaml")
	for _, schemaName := range []string{"CreatePoiRequest", "UpdatePoiRequest"} {
		if schemaValue(t, admin, schemaName).Properties["sortOrder"] == nil {
			t.Fatalf("%s is missing sortOrder", schemaName)
		}
	}
}

func TestMoneyCNYMatchesDatabasePrecision(t *testing.T) {
	t.Parallel()

	amount := schemaValue(t, loadContract(t, "common.yaml"), "MoneyCNY").Properties["amount"].Value
	if amount.Pattern != `^-?(?:0|[1-9][0-9]{0,9})(?:\.[0-9]{1,2})?$` {
		t.Fatalf("MoneyCNY.amount pattern = %q", amount.Pattern)
	}
	if amount.MaxLength == nil || *amount.MaxLength != 14 {
		t.Fatalf("MoneyCNY.amount maxLength = %v, want 14", amount.MaxLength)
	}
}

func TestAdminReadCursorsDeclareMalformedRequestResponse(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	for _, path := range []string{
		"/api/admin/v1/pois",
		"/api/admin/v1/poi-dictionaries",
		"/api/admin/v1/pois/{poiId}/status-log",
	} {
		operation := admin.Paths.Value(path).Get
		if operation == nil || operation.Responses.Value("400") == nil {
			t.Fatalf("GET %s must declare a 400 malformed cursor response", path)
		}
	}
}

func TestEveryAdminOperationDeclaresSharedInternalErrorResponse(t *testing.T) {
	t.Parallel()

	admin := loadContract(t, "admin-v1.yaml")
	for path, item := range admin.Paths.Map() {
		for method, operation := range item.Operations() {
			response := operation.Responses.Value("500")
			if response == nil && operation.Responses.Value("503") != nil {
				response = operation.Responses.Value("503")
			}
			if response == nil {
				t.Errorf("%s %s (%s) has no shared 500 or 503 response", method, path, operation.OperationID)
				continue
			}
			if response.Ref != "#/components/responses/ApiError" {
				t.Errorf("%s %s (%s) 500 response ref = %q, want shared ApiError", method, path, operation.OperationID, response.Ref)
			}
			if response.Value == nil || response.Value.Content.Get("application/problem+json") == nil {
				t.Errorf("%s %s (%s) 500 response does not resolve to problem JSON", method, path, operation.OperationID)
			}
		}
	}
}

func TestEveryPublicOperationDeclaresSharedInternalErrorResponse(t *testing.T) {
	t.Parallel()

	public := loadContract(t, "public-v1.yaml")
	for path, item := range public.Paths.Map() {
		for method, operation := range item.Operations() {
			response := operation.Responses.Value("500")
			if response == nil {
				t.Errorf("%s %s (%s) has no 500 response", method, path, operation.OperationID)
				continue
			}
			if response.Ref != "#/components/responses/ApiError" {
				t.Errorf("%s %s (%s) 500 response ref = %q, want shared ApiError", method, path, operation.OperationID, response.Ref)
			}
			if response.Value == nil || response.Value.Content.Get("application/problem+json") == nil {
				t.Errorf("%s %s (%s) 500 response does not resolve to problem JSON", method, path, operation.OperationID)
			}
		}
	}
}

func TestClosedResponseSchemasAcceptRepresentativeInstances(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	poiSummary := representativePoiSummary()
	poiDetail := representativePoiDetail()
	assertSchemaAcceptsJSON(t, schemaValue(t, common, "PoiSummary"), poiSummary)
	assertSchemaAcceptsJSON(t, schemaValue(t, common, "PoiDetail"), poiDetail)
	assertSchemaAcceptsJSON(t, schemaValue(t, common, "PoiSummaryPage"), map[string]any{
		"limit": 20,
		"items": []any{poiSummary},
	})
	assertSchemaAcceptsJSON(t, schemaValue(t, common, "PoiStatusLogPage"), map[string]any{
		"limit": 20,
		"items": []any{map[string]any{
			"id":            "00000000-0000-4000-8000-000000000003",
			"poiId":         "00000000-0000-4000-8000-000000000001",
			"actorName":     "管理员",
			"action":        "created",
			"beforeVersion": 0,
			"afterVersion":  1,
			"afterStatus":   "draft",
			"requestId":     "req_123",
			"occurredAt":    "2026-08-10T00:00:00Z",
		}},
	})
	admin := loadContract(t, "admin-v1.yaml")
	assertSchemaAcceptsJSON(t, schemaValue(t, admin, "PoiDictionaryPage"), map[string]any{
		"limit": 20,
		"items": []any{map[string]any{
			"id":                   "00000000-0000-4000-8000-000000000005",
			"kind":                 "cuisine",
			"code":                 "cantonese",
			"name":                 "Cantonese",
			"active":               true,
			"applicableCategories": []any{"restaurant"},
		}},
	})
}

func TestContractRootsHaveOneCanonicalAPIPrefix(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		filename string
		path     string
	}{
		{filename: "admin-v1.yaml", path: "/api/admin/v1/pois"},
		{filename: "public-v1.yaml", path: "/api/v1/pois"},
	} {
		t.Run(testCase.filename, func(t *testing.T) {
			contract := loadContract(t, testCase.filename)
			if len(contract.Servers) != 1 || contract.Servers[0].URL != "/" {
				t.Fatalf("%s servers = %#v, want one root server /", testCase.filename, contract.Servers)
			}
			if contract.Paths.Value(testCase.path) == nil {
				t.Fatalf("%s lacks canonical path %s", testCase.filename, testCase.path)
			}
		})
	}
}

func loadContract(t *testing.T, filename string) *openapi3.T {
	t.Helper()
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	contract, err := loader.LoadFromFile(filepath.Join("..", "..", "..", "contracts", "openapi", filename))
	if err != nil {
		t.Fatalf("load %s: %v", filename, err)
	}
	return contract
}

func assertExactEnum(t *testing.T, contract *openapi3.T, name string, want []string) {
	t.Helper()
	schema := contract.Components.Schemas[name]
	if schema == nil || schema.Value == nil {
		t.Fatalf("common schema %s is missing", name)
	}
	got := make([]string, 0, len(schema.Value.Enum))
	for _, value := range schema.Value.Enum {
		stringValue, ok := value.(string)
		if !ok {
			t.Fatalf("%s enum value %T is not a string", name, value)
		}
		got = append(got, stringValue)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s values = %v, want %v", name, got, want)
	}
}

func assertCursorPagination(t *testing.T, method, path string, operation *openapi3.Operation) {
	t.Helper()
	limit := operation.Parameters.GetByInAndName("query", "limit")
	if limit == nil || limit.Schema == nil || limit.Schema.Value == nil {
		t.Fatalf("%s %s has no limit parameter schema", method, path)
	}
	if limit.Schema.Value.Min == nil || *limit.Schema.Value.Min != 1 || limit.Schema.Value.Max == nil || *limit.Schema.Value.Max != 100 {
		t.Fatalf("%s %s limit bounds = min %v max %v, want 1..100", method, path, limit.Schema.Value.Min, limit.Schema.Value.Max)
	}
	cursor := operation.Parameters.GetByInAndName("query", "cursor")
	if cursor == nil || cursor.Schema == nil || cursor.Schema.Value == nil || cursor.Schema.Value.Type == nil || !cursor.Schema.Value.Type.Is("string") {
		t.Fatalf("%s %s has no opaque string cursor", method, path)
	}
}

func assertOperationIDs(t *testing.T, contract *openapi3.T, want []string) {
	t.Helper()
	got := make([]string, 0)
	for _, item := range contract.Paths.Map() {
		for _, operation := range item.Operations() {
			got = append(got, operation.OperationID)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("operation IDs = %v, want %v", got, want)
	}
}

func operationByID(t *testing.T, contract *openapi3.T, want string) *openapi3.Operation {
	t.Helper()
	for _, item := range contract.Paths.Map() {
		for _, operation := range item.Operations() {
			if operation.OperationID == want {
				return operation
			}
		}
	}
	t.Fatalf("operation %q is missing", want)
	return nil
}

func sortedKeys(values map[string]*openapi3.SchemaRef) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func stringEnum(values []any) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			result = append(result, text)
		}
	}
	return result
}

func schemaValue(t *testing.T, contract *openapi3.T, name string) *openapi3.Schema {
	t.Helper()
	schema := contract.Components.Schemas[name]
	if schema == nil || schema.Value == nil {
		t.Fatalf("schema %s is missing", name)
	}
	return schema.Value
}

func assertClosedObject(t *testing.T, name string, schema *openapi3.Schema) {
	t.Helper()
	if schema.Type == nil || !schema.Type.Is("object") {
		t.Fatalf("%s is not an object schema", name)
	}
	if schema.AdditionalProperties.Has == nil || *schema.AdditionalProperties.Has {
		t.Fatalf("%s must set additionalProperties to false", name)
	}
}

func assertSchemaAcceptsJSON(t *testing.T, schema *openapi3.Schema, value any) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal representative JSON: %v", err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal representative JSON: %v", err)
	}
	if err := schema.VisitJSON(decoded); err != nil {
		t.Fatalf("representative instance does not satisfy schema: %v", err)
	}
}

func representativePoiSummary() map[string]any {
	return map[string]any{
		"id":         "00000000-0000-4000-8000-000000000001",
		"objectKind": "poi",
		"cityId":     "00000000-0000-4000-8000-000000000002",
		"category":   "restaurant",
		"status":     "draft",
		"version":    1,
		"sortOrder":  7,
		"translation": map[string]any{
			"locale":         "en",
			"name":           "Example Restaurant",
			"seoTitle":       "Example Restaurant in Shenzhen",
			"seoDescription": "A representative restaurant response.",
		},
		"createdAt": "2026-08-10T00:00:00Z",
		"updatedAt": "2026-08-10T00:00:00Z",
	}
}

func representativePoiDetail() map[string]any {
	detail := representativePoiSummary()
	detail["phone"] = "+86 755 1234 5678"
	detail["translations"] = []any{detail["translation"]}
	detail["openingPeriods"] = []any{}
	detail["media"] = []any{
		map[string]any{
			"mediaAssetId": "00000000-0000-4000-8000-000000000006",
			"purpose":      "cover",
			"sortOrder":    0,
			"cropFocusX":   0.5,
			"cropFocusY":   0.5,
			"translations": []any{
				map[string]any{"locale": "en", "title": "Cover", "altText": "Restaurant cover"},
				map[string]any{"locale": "zh", "altText": "餐厅封面"},
			},
		},
	}
	detail["facilityIds"] = []any{}
	detail["categoryDetails"] = map[string]any{
		"category":     "restaurant",
		"cuisineId":    "00000000-0000-4000-8000-000000000004",
		"isHalal":      false,
		"isVegetarian": true,
		"priceRange":   3,
	}
	return detail
}
