package main

import "testing"

func TestEnsureObjectCreatesMissingOptionalObject(t *testing.T) {
	parent := map[string]any{}

	created := ensureObject(parent, "schemas")
	created["Example"] = map[string]any{"type": "string"}

	stored, ok := parent["schemas"].(map[string]any)
	if !ok || stored["Example"] == nil {
		t.Fatalf("created object was not stored in parent: %#v", parent)
	}
	if existing := ensureObject(parent, "schemas"); existing["Example"] == nil {
		t.Fatalf("existing object was replaced: %#v", existing)
	}
}
