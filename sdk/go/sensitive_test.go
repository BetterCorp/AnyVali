package anyvali

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

// Both wrappers implement the public Schema interface, but neither exposes
// its children to the concrete-type traversal used by sensitive transforms.
type sensitivePublicWrapper struct{ Schema }
type sensitiveObjectWrapper struct{ *ObjectSchema }

func TestSensitiveRejectsUnsupportedSchemaWrappers(t *testing.T) {
	secretSchema := String().Describe("secret", DescribeOpts{Sensitive: true})
	plaintext := "plaintext"
	object := Object(map[string]Schema{
		"secret": secretSchema,
	})
	wrapped := sensitivePublicWrapper{object}
	field := wrapped.ToNode()["properties"].(map[string]any)["secret"].(map[string]any)
	if field["metadata"].(map[string]any)["sensitive"] != true {
		t.Fatal("wrapper must expose the sensitive field in ToNode")
	}
	plain := map[string]any{"secret": plaintext}
	tests := []struct {
		name   string
		schema Schema
		data   any
	}{
		{"public wrapper", wrapped, plain},
		{"embedded object", sensitiveObjectWrapper{object}, plain},
		{"object", Object(map[string]Schema{"child": wrapped}), map[string]any{"child": plain}},
		{"array", Array(wrapped), []any{plain}},
		{"empty array", Array(wrapped), []any{}},
		{"tuple", Tuple(wrapped), []any{plain}},
		{"record", Record(wrapped), map[string]any{"child": plain}},
		{"optional", Optional(wrapped), plain},
		{"absent optional", Object(map[string]Schema{"child": Optional(wrapped)}), map[string]any{}},
		{"nullable", Nullable(wrapped), plain},
		{"null nullable", Nullable(wrapped), nil},
		{"reference", newRefSchema("#/definitions/Wrapped").Resolve(wrapped), plain},
		{"union", Union(Any(), wrapped), plain},
		{"intersection", Intersection(wrapped, Any()), plain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// These schemas remain valid for ordinary parsing.
			if _, err := tt.schema.Parse(tt.data); err != nil {
				t.Fatalf("ordinary parse failed: %v", err)
			}
			for _, operation := range []struct {
				name string
				run  func(Schema, any, SensitiveTransform) (any, error)
			}{{"encrypt", Encrypt}, {"decrypt", Decrypt}} {
				t.Run(operation.name, func(t *testing.T) {
					transform := func([]any, any) (any, error) {
						t.Fatal("unsupported schemas must fail before invoking the transform")
						return nil, nil
					}
					got, err := operation.run(tt.schema, tt.data, transform)
					var validation *ValidationError
					if got != nil || !errors.As(err, &validation) || len(validation.Issues) != 1 ||
						validation.Issues[0].Code != IssueUnsupportedSchemaKind {
						t.Fatalf("expected unsupported-schema error and no data, got %v, %v", got, err)
					}
				})
			}
			checked := SafeParseEncrypted(tt.schema, tt.data)
			if checked.Success || checked.Data != nil || len(checked.Issues) != 1 ||
				checked.Issues[0].Code != IssueUnsupportedSchemaKind {
				t.Fatalf("encrypted validation must reject unsupported schemas: %+v", checked)
			}
		})
	}
}

func TestSensitiveSupportedTransparentWrappers(t *testing.T) {
	secretSchema := String().Describe("secret", DescribeOpts{Sensitive: true})
	plaintext := "plaintext"
	envelope := "encrypted:sample"
	object := Object(map[string]Schema{
		"secret": secretSchema,
		"label":  String(),
	})
	// The graph check must also handle recursive references without looping.
	ref := newRefSchema("#/definitions/Object").Resolve(object)
	object.properties["next"] = Optional(ref)
	schema := Optional(Nullable(ref))
	plain := map[string]any{"secret": plaintext, "label": "ordinary"}
	stored := map[string]any{"secret": envelope, "label": "ordinary"}
	calls := 0
	encrypt := func(path []any, value any) (any, error) {
		calls++
		if !reflect.DeepEqual(path, []any{"secret"}) || value != plaintext {
			t.Fatalf("unexpected sensitive value at %v: %v", path, value)
		}
		return envelope, nil
	}
	got, err := Encrypt(schema, plain, encrypt)
	if err != nil || !reflect.DeepEqual(got, stored) || calls != 1 {
		t.Fatalf("expected one transform through supported wrappers: %v, %v (calls=%d)", got, err, calls)
	}
	got, err = Decrypt(schema, got, func(path []any, value any) (any, error) {
		calls++
		if !reflect.DeepEqual(path, []any{"secret"}) || value != envelope {
			t.Fatalf("unexpected encrypted value at %v: %v", path, value)
		}
		return plaintext, nil
	})
	if err != nil || !reflect.DeepEqual(got, plain) || calls != 2 {
		t.Fatalf("expected original data through supported wrappers: %v, %v (calls=%d)", got, err, calls)
	}
	if got, err := Encrypt(schema, nil, encrypt); err != nil || got != nil || calls != 2 {
		t.Fatalf("expected null without transformation: %v, %v (calls=%d)", got, err, calls)
	}
}

func TestSensitiveDataRoundTripAndValidation(t *testing.T) {
	sensitive := DescribeOpts{Sensitive: true}
	schema := Object(map[string]Schema{
		"name":    String(),
		"secret":  String().Describe("secret", sensitive),
		"profile": Object(map[string]Schema{"token": String()}).Describe("profile", sensitive),
		"aliases": Array(String().Describe("alias", sensitive)),
	})
	plain := map[string]any{
		"name": "Ada", "secret": "abc",
		"profile": map[string]any{"token": "xyz"}, "aliases": []any{"one", "two"},
	}
	enc := func(_ []any, value any) (any, error) {
		b, _ := json.Marshal(value)
		return encryptedPrefix + string(b), nil
	}
	encrypted, err := Encrypt(schema, plain, enc)
	if err != nil {
		t.Fatal(err)
	}
	if !SafeParseEncrypted(schema, encrypted).Success {
		t.Fatal("encrypted value should validate")
	}
	decrypted, err := Decrypt(schema, encrypted, func(_ []any, value any) (any, error) {
		var out any
		err := json.Unmarshal([]byte(value.(string)[len(encryptedPrefix):]), &out)
		return out, err
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(decrypted); string(got) != `{"aliases":["one","two"],"name":"Ada","profile":{"token":"xyz"},"secret":"abc"}` {
		t.Fatalf("unexpected round trip: %s", got)
	}
	if _, err := Encrypt(schema, plain, func([]any, any) (any, error) { return "broken", nil }); err == nil {
		t.Fatal("broken envelope should fail")
	}
}

func TestSensitiveDefinitionRoundTrip(t *testing.T) {
	schema, err := ImportJSON([]byte(`{
		"anyvaliVersion":"1.0", "schemaVersion":"1.1", "extensions":{},
		"root":{"kind":"object","properties":{
			"count":{"kind":"ref","ref":"#/definitions/Count"}
		}},
		"definitions":{"Count":{"kind":"int","metadata":{"sensitive":true,"title":"Count"}}}
	}`))
	if err != nil {
		t.Fatal(err)
	}

	calls := 0
	checkPath := func(path []any) {
		t.Helper()
		calls++
		if len(path) != 1 || path[0] != "count" {
			t.Fatalf("unexpected transform path %v", path)
		}
	}
	plain := map[string]any{"count": int64(3)}
	stored, err := Encrypt(schema, plain, func(path []any, value any) (any, error) {
		checkPath(path)
		if value != plain["count"] {
			t.Fatal("expected the original count")
		}
		return "encrypted:sample", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !SafeParseEncrypted(schema, stored).Success {
		t.Fatal("expected one transform and valid storage data")
	}
	decoded, err := Decrypt(schema, stored, func(path []any, value any) (any, error) {
		checkPath(path)
		if value != "encrypted:sample" {
			t.Fatal("expected the stored marker")
		}
		return plain["count"], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	result, ok := decoded.(map[string]any)
	if calls != 2 || !ok || result["count"] != plain["count"] {
		t.Fatal("expected one inverse transform and the original count")
	}

	doc, err := Export(schema, Portable)
	if err != nil {
		t.Fatal(err)
	}
	meta, _ := doc.Definitions["Count"]["metadata"].(map[string]any)
	if meta["sensitive"] != true || meta["title"] != "Count" {
		t.Fatal("expected definition metadata to survive the round trip")
	}
}

func TestEncryptedProjectionStopsAtOpaqueParent(t *testing.T) {
	// Each imported document owns its definition names.
	field := func(kind string) Schema {
		t.Helper()
		schema, err := Import(&Document{
			Root: map[string]any{"kind": "ref", "ref": "#/definitions/Item",
				"metadata": map[string]any{"title": "Item label"}},
			Definitions: map[string]map[string]any{"Item": {"kind": kind}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return schema
	}
	group := Object(map[string]Schema{"count": field("int")}).
		Describe("Group", DescribeOpts{Sensitive: true})
	schema := Tuple(group, field("string"))
	projection := make(encryptedProjection)
	doc, err := Export(projection.project(schema).schema, Portable)
	if err != nil {
		t.Fatal(err)
	}
	if len(projection) != 1 || doc.Definitions["Item"]["kind"] != "string" {
		t.Fatal("only the visible reference should participate in storage validation")
	}
	ref := doc.Root["elements"].([]any)[1].(map[string]any)
	if ref["ref"] != "#/definitions/Item" || ref["metadata"].(map[string]any)["title"] != "Item label" {
		t.Fatal("expected the visible reference name and metadata")
	}
	stored, err := Encrypt(schema, []any{map[string]any{"count": 3}, "label"}, func(path []any, value any) (any, error) {
		if len(path) != 1 || path[0] != 0 {
			t.Fatal("expected the group as a single value")
		}
		return "encrypted:Group", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.([]any); got[0] != "encrypted:Group" || got[1] != "label" {
		t.Fatal("expected an opaque group and an ordinary label")
	}
}

func TestEncryptedTransparentPathPreservesBytes(t *testing.T) {
	schema, err := ImportJSON([]byte(`{
		"anyvaliVersion":"1.0", "schemaVersion":"1.1", "extensions":{},
		"root":{"kind":"ref","ref":"#/definitions/Label","coerce":"trim"},
		"definitions":{
			"Label":{"kind":"optional","coerce":"lower","schema":{
				"kind":"nullable","coerce":"upper","schema":{
					"kind":"ref","ref":"#/definitions/Text","coerce":"lower"
				}
			}},
			"Text":{"kind":"string","metadata":{"sensitive":true}}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	const envelope = "encrypted:AbC+/Ã= "
	stored, err := Encrypt(schema, " Sample ", func(_ []any, value any) (any, error) {
		if value != "sample" {
			t.Fatal("expected normalized plaintext")
		}
		return envelope, nil
	})
	if err != nil || stored != envelope {
		t.Fatalf("expected unchanged storage bytes, err=%v", err)
	}
	if checked := SafeParseEncrypted(schema, envelope); !checked.Success || checked.Data != envelope {
		t.Fatal("storage validation must preserve every byte")
	}
	plain, err := Decrypt(schema, stored, func(_ []any, value any) (any, error) {
		if value != envelope {
			t.Fatal("expected original bytes at the inverse transform")
		}
		return " Sample ", nil
	})
	if err != nil || plain != "sample" {
		t.Fatalf("expected normalized plaintext after decryption, err=%v", err)
	}
}

func TestEncryptedOrdinaryReferenceNormalization(t *testing.T) {
	schema, err := ImportJSON([]byte(`{
		"anyvaliVersion":"1.0", "schemaVersion":"1.1", "extensions":{},
		"root":{"kind":"optional","coerce":"trim","schema":{
			"kind":"ref","ref":"#/definitions/Label","coerce":"lower"
		}},
		"definitions":{"Label":{"kind":"string"}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := SafeParseEncrypted(schema, " Sample "); !got.Success || got.Data != "sample" {
		t.Fatal("ordinary wrappers and references should still normalize")
	}
}
