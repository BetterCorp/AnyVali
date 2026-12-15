package anyvali

import (
	"errors"
	"testing"
)

func TestDocumentExtensionCriticality(t *testing.T) {
	for _, namespace := range []string{"vendor", "go", "default"} {
		doc := &Document{Root: map[string]any{"kind": "string"}, Extensions: map[string]any{
			namespace: map[string]any{"_criticality": "semantic"},
		}}
		_, err := Import(doc)
		var validation *ValidationError
		if !errors.As(err, &validation) || validation.Issues[0].Code != IssueUnsupportedExtension {
			t.Fatalf("%s: expected unsupported_extension, got %v", namespace, err)
		}
		for _, criticality := range []any{nil, true, "unknown"} {
			doc.Extensions[namespace] = map[string]any{"_criticality": criticality}
			if _, err := Import(doc); err == nil {
				t.Fatalf("accepted criticality %v", criticality)
			}
		}
		for _, extension := range []any{map[string]any{}, map[string]any{"_criticality": "informational"}} {
			doc.Extensions[namespace] = extension
			if _, err := Import(doc); err != nil {
				t.Fatal(err)
			}
		}
		doc.Extensions[namespace] = "invalid"
		if _, err := Import(doc); err == nil {
			t.Fatal("accepted non-object namespace")
		}
	}
}

func TestNodeSemanticExtensionsFailClosed(t *testing.T) {
	root := map[string]any{"kind": "array", "items": map[string]any{
		"kind": "string", "extensions": map[string]any{"vendor": map[string]any{"_criticality": "semantic"}},
	}}
	_, err := Import(&Document{Root: root})
	var validation *ValidationError
	if !errors.As(err, &validation) || validation.Issues[0].Code != IssueUnsupportedExtension {
		t.Fatalf("expected unsupported_extension for nested node, got %v", err)
	}
}

func TestDefinitionExtensionsFailDuringImport(t *testing.T) {
	for _, referenced := range []bool{false, true} {
		for _, nested := range []bool{false, true} {
			definition := map[string]any{"kind": "string", "extensions": map[string]any{
				"vendor": map[string]any{"_criticality": "semantic"},
			}}
			if nested {
				definition = map[string]any{"kind": "array", "items": definition}
			}
			root := map[string]any{"kind": "string"}
			if referenced {
				root = map[string]any{"kind": "ref", "ref": "#/definitions/Contract"}
			}
			doc := &Document{Root: root, Definitions: map[string]map[string]any{"Contract": definition}}
			_, err := Import(doc)
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Issues[0].Code != IssueUnsupportedExtension {
				t.Fatalf("referenced=%v nested=%v: expected unsupported_extension, got %v", referenced, nested, err)
			}
			_, err = ImportJSON(mustJSON(t, doc))
			if !errors.As(err, &validation) || validation.Issues[0].Code != IssueUnsupportedExtension {
				t.Fatalf("JSON: expected unsupported_extension, got %v", err)
			}
		}
	}
}

func TestDefinitionPreflightPreservesRecursiveReferences(t *testing.T) {
	schema, err := ImportJSON([]byte(`{"root":{"kind":"ref","ref":"#/definitions/Node"},"definitions":{
        "Node":{"kind":"object","properties":{"name":{"kind":"string"},
            "child":{"kind":"ref","ref":"#/definitions/Link"}},"required":["name"]},
        "Link":{"kind":"ref","ref":"#/definitions/Node"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !schema.SafeParse(map[string]any{"name": "parent", "child": map[string]any{"name": "child"}}).Success {
		t.Fatal("recursive reference graph was not preserved")
	}
	if schema.SafeParse(map[string]any{"name": 42}).Success {
		t.Fatal("invalid child was accepted")
	}
}
