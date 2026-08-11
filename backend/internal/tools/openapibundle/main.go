// Command openapibundle internalizes the shared schema references in one
// OpenAPI root so code generation can embed a deployable, self-contained spec.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

func main() {
	rootPath := flag.String("root", "", "OpenAPI root document")
	commonPath := flag.String("common", "", "shared OpenAPI document")
	outputPath := flag.String("output", "", "bundled JSON output")
	flag.Parse()
	if *rootPath == "" || *commonPath == "" || *outputPath == "" {
		fatalf("root, common, and output are required")
	}
	root := readDocument(*rootPath)
	common := readDocument(*commonPath)
	rootComponents := object(root, "components")
	rootSchemas := ensureObject(rootComponents, "schemas")
	for name, schema := range object(object(common, "components"), "schemas") {
		if _, exists := rootSchemas[name]; exists {
			fatalf("schema %q exists in both root and common documents", name)
		}
		rootSchemas[name] = schema
	}
	rewriteCommonRefs(root)
	encoded, err := json.Marshal(root)
	if err != nil {
		fatalf("marshal bundled document: %v", err)
	}
	if err := os.WriteFile(*outputPath, encoded, 0o644); err != nil {
		fatalf("write bundled document: %v", err)
	}
}

func readDocument(path string) map[string]any {
	content, err := os.ReadFile(path)
	if err != nil {
		fatalf("read %s: %v", path, err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(content, &document); err != nil {
		fatalf("decode %s: %v", path, err)
	}
	return document
}

func object(parent map[string]any, key string) map[string]any {
	value, ok := parent[key].(map[string]any)
	if !ok {
		fatalf("%s must be an object", key)
	}
	return value
}

func ensureObject(parent map[string]any, key string) map[string]any {
	if value, exists := parent[key]; exists {
		object, ok := value.(map[string]any)
		if !ok {
			fatalf("%s must be an object", key)
		}
		return object
	}
	created := map[string]any{}
	parent[key] = created
	return created
}

func rewriteCommonRefs(value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if key == "$ref" {
				if reference, ok := child.(string); ok {
					typed[key] = strings.Replace(reference, "./common.yaml#/components/schemas/", "#/components/schemas/", 1)
				}
				continue
			}
			rewriteCommonRefs(child)
		}
	case []any:
		for _, child := range typed {
			rewriteCommonRefs(child)
		}
	}
}

func fatalf(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
