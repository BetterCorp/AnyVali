package anyvali

import (
	"encoding/json"
	"testing"
)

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
