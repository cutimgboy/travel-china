package generatedcontract_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cutimgboy/travel-china/backend/gen/adminapi"
)

func TestGeneratedAdminSpecIsSelfContained(t *testing.T) {
	t.Parallel()

	document, err := adminapi.GetSwagger()
	if err != nil {
		t.Fatalf("load embedded Admin OpenAPI: %v", err)
	}
	if err := document.Validate(context.Background()); err != nil {
		t.Fatalf("validate embedded Admin OpenAPI: %v", err)
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("marshal embedded Admin OpenAPI: %v", err)
	}
	if strings.Contains(string(encoded), "common.yaml") {
		t.Fatalf("embedded Admin OpenAPI retains an external common.yaml ref")
	}
}
