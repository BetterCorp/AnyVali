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
