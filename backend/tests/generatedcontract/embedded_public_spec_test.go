package generatedcontract_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cutimgboy/travel-china/backend/gen/publicapi"
)

func TestGeneratedPublicSpecIsSelfContained(t *testing.T) {
	t.Parallel()

	document, err := publicapi.GetSwagger()
	if err != nil {
		t.Fatalf("load embedded Public OpenAPI: %v", err)
	}
	if err := document.Validate(context.Background()); err != nil {
		t.Fatalf("validate embedded Public OpenAPI: %v", err)
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("marshal embedded Public OpenAPI: %v", err)
	}
	if strings.Contains(string(encoded), "common.yaml") {
		t.Fatalf("embedded Public OpenAPI retains an external common.yaml ref")
	}
}
