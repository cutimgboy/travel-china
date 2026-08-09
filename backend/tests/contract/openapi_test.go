package contract_test

import (
	"context"
	"path/filepath"
	"slices"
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

func TestPoiCategoryIsTheFixedSix(t *testing.T) {
	t.Parallel()

	common := loadContract(t, "common.yaml")
	assertExactEnum(t, common, "PoiCategory", fixedPoiCategories)
	assertExactEnum(t, common, "Locale", fixedLocales)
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

func TestOperationIDsAreStable(t *testing.T) {
	t.Parallel()

	assertOperationIDs(t, loadContract(t, "admin-v1.yaml"), []string{
		"listAdminPois", "createPoi", "getAdminPoi", "updatePoi", "deletePoi",
		"replacePoiTranslations", "replacePoiMedia", "replacePoiFacilities",
		"listPoiStatusLog", "listPoiDictionaries", "publishPoi", "offlinePoi",
		"createPoiImport", "getPoiImport", "listPoiImportRecords", "resolvePoiImportRecord",
	})
	assertOperationIDs(t, loadContract(t, "public-v1.yaml"), []string{"listPois", "getPoi"})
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

func sortedKeys(values map[string]*openapi3.SchemaRef) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
