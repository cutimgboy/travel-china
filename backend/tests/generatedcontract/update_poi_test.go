package generatedcontract_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/cutimgboy/travel-china/backend/gen/adminapi"
)

func TestGeneratedUpdatePoiRequestPreservesPhoneThreeState(t *testing.T) {
	t.Parallel()

	phoneField, ok := reflect.TypeOf(adminapi.UpdatePoiRequest{}).FieldByName("Phone")
	if !ok {
		t.Fatal("generated UpdatePoiRequest is missing Phone")
	}
	if phoneField.Type.PkgPath() != "github.com/oapi-codegen/nullable" || phoneField.Type.Name() != "Nullable[string]" {
		t.Fatalf("generated Phone type = %s.%s, want nullable.Nullable[string]", phoneField.Type.PkgPath(), phoneField.Type.Name())
	}

	for _, tt := range []struct {
		name      string
		payload   string
		specified bool
		null      bool
		want      string
	}{
		{name: "omitted", payload: `{"version":1}`},
		{name: "explicit null", payload: `{"version":1,"phone":null}`, specified: true, null: true},
		{name: "value", payload: `{"version":1,"phone":"+12125550100"}`, specified: true, want: "+12125550100"},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var request adminapi.UpdatePoiRequest
			if err := json.Unmarshal([]byte(tt.payload), &request); err != nil {
				t.Fatalf("decode UpdatePoiRequest: %v", err)
			}
			encoded, err := json.Marshal(request)
			if err != nil {
				t.Fatalf("re-encode UpdatePoiRequest: %v", err)
			}
			var object map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &object); err != nil {
				t.Fatalf("inspect re-encoded UpdatePoiRequest: %v", err)
			}
			phone, specified := object["phone"]
			if specified != tt.specified {
				t.Fatalf("re-encoded phone presence = %t, want %t; JSON = %s", specified, tt.specified, encoded)
			}
			if !specified {
				return
			}
			if gotNull := string(phone) == "null"; gotNull != tt.null {
				t.Fatalf("re-encoded phone null = %t, want %t; JSON = %s", gotNull, tt.null, encoded)
			}
			if !tt.null {
				var got string
				if err := json.Unmarshal(phone, &got); err != nil {
					t.Fatalf("decode re-encoded phone: %v", err)
				}
				if got != tt.want {
					t.Fatalf("re-encoded phone = %q, want %q", got, tt.want)
				}
			}
		})
	}
}
