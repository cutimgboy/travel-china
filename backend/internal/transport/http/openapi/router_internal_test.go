package openapi

import "testing"

func TestAuthenticationJSONOperationIsFixedToFourOperations(t *testing.T) {
	t.Parallel()
	for _, operationID := range []string{"Login", "Activate", "ResetPassword", "ChangeAdminPassword"} {
		if !authenticationJSONOperation(operationID) {
			t.Errorf("%s must be classified as authentication JSON", operationID)
		}
	}
	for _, operationID := range []string{"CreateAdmin", "GetAdminSession", "CreateAdminPasswordReset", "ChangePassword", ""} {
		if authenticationJSONOperation(operationID) {
			t.Errorf("%s escaped fixed four-operation authentication JSON classifier", operationID)
		}
	}
}
