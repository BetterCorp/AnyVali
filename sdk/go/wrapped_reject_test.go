package anyvali

import (
	"reflect"
	"testing"
)

// Compare native and reimported schemas across parent modes, child modes and wrappers.
func TestUnknownKeyInheritance(t *testing.T) {
	for _, parent := range []UnknownKeyMode{"", Strip, Reject, Allow} {
		for _, child := range []UnknownKeyMode{Strip, Reject, Allow} {
			obj := Object(map[string]Schema{"x": String()}).UnknownKeys(child)
			raw := map[string]any{"x": "v", "z": 1}
			clean := map[string]any{"x": "v"}
			for _, tc := range []struct {
				name            string
				field           Schema
				input, stripped any
				path            []any
			}{
				{"direct", obj, raw, clean, []any{"a", "z"}},
				{"optional", Optional(obj), raw, clean, []any{"a", "z"}},
				{"nullable", Nullable(obj), raw, clean, []any{"a", "z"}},
				{"array", Array(obj), []any{raw}, []any{clean}, []any{"a", 0, "z"}},
				{"optional-array", Optional(Array(obj)), []any{raw}, []any{clean}, []any{"a", 0, "z"}},
				{"tuple", Tuple(obj), []any{raw}, []any{clean}, []any{"a", 0, "z"}},
				{"record", Record(obj), map[string]any{"b": raw}, map[string]any{"b": clean}, []any{"a", "b", "z"}},
				{"ref", newRefSchema("#/definitions/T").Resolve(obj), raw, clean, []any{"a", "z"}},
				{"union", Union(obj, String()), raw, clean, []any{"a"}},
			} {
				label := string(parent)
				if label == "" {
					label = "default"
				}
				t.Run(tc.name+"/"+label+"/"+string(child), func(t *testing.T) {
					root := Object(map[string]Schema{"a": tc.field})
					if parent != "" {
						root.UnknownKeys(parent)
					}
					doc, err := ExportJSON(root, Portable)
					if err != nil {
						t.Fatal(err)
					}
					imported, err := ImportJSON(doc)
					if err != nil {
						t.Fatal(err)
					}
					mode := parent
					if mode == "" {
						mode = Strip
					}
					if mode == Allow || tc.name == "union" {
						mode = child
					}
					code := IssueUnknownKey
					if tc.name == "union" {
						code = IssueInvalidUnion
					}
					check := func(kind string, schema Schema) {
						t.Helper()
						result := schema.SafeParse(map[string]any{"a": tc.input})
						if raw["z"] != 1 {
							t.Fatal("input was mutated")
						}
						if mode == Reject {
							if result.Success || len(result.Issues) != 1 || result.Issues[0].Code != code ||
								!reflect.DeepEqual(result.Issues[0].Path, tc.path) {
								t.Errorf("%s: expected %s at %v, got %+v", kind, code, tc.path, result)
							}
							return
						}
						want := tc.stripped
						if mode == Allow {
							want = tc.input
						}
						if !result.Success || !reflect.DeepEqual(result.Data, map[string]any{"a": want}) {
							t.Errorf("%s: expected %s, got %+v", kind, mode, result)
						}
					}
					check("native", root)
					check("portable", imported)
				})
			}
		}
	}
}

func TestWrappedObjectEffectiveReject(t *testing.T) {
	leaf := Object(map[string]Schema{}).UnknownKeys(Allow)
	extra := map[string]any{"z": true}
	middle := func(mode UnknownKeyMode) Schema {
		return Object(map[string]Schema{"b": Optional(Array(leaf))}).UnknownKeys(mode)
	}
	input := map[string]any{"a": map[string]any{"b": []any{extra}}}
	// A direct parent overrides the middle object's declared mode in both directions.
	strict := Object(map[string]Schema{"a": middle(Strip)}).UnknownKeys(Reject)
	if r := strict.SafeParse(input); r.Success || len(r.Issues) != 1 || r.Issues[0].Code != IssueUnknownKey || !reflect.DeepEqual(r.Issues[0].Path, []any{"a", "b", 0, "z"}) {
		t.Fatalf("lost inherited reject: %+v", r)
	}
	stripping := Object(map[string]Schema{"a": middle(Reject)})
	want := map[string]any{"a": map[string]any{"b": []any{map[string]any{}}}}
	if r := stripping.SafeParse(input); !r.Success || !reflect.DeepEqual(r.Data, want) {
		t.Fatalf("lost inherited strip: %+v", r)
	}
	for _, branch := range []Schema{Union(leaf, String()), Intersection(leaf, leaf)} {
		root := Object(map[string]Schema{"a": Optional(branch)}).UnknownKeys(Reject)
		value := map[string]any{"a": extra}
		if r := root.SafeParse(value); !r.Success || !reflect.DeepEqual(r.Data, value) {
			t.Fatalf("branch policy changed: %+v", r)
		}
	}
}

// Reuse one reference concurrently under three policies without changing its target.
func TestWrappedObjectRejectIsolation(t *testing.T) {
	ref := newRefSchema("#/definitions/T")
	ref.Resolve(Object(map[string]Schema{"next": Optional(ref)}).UnknownKeys(Allow))
	input := map[string]any{"a": map[string]any{"next": map[string]any{"z": true}}}
	strict := Object(map[string]Schema{"a": ref}).UnknownKeys(Reject)
	stripping := Object(map[string]Schema{"a": ref})
	loose := Object(map[string]Schema{"a": ref}).UnknownKeys(Allow)
	t.Run("reject", func(t *testing.T) {
		t.Parallel()
		r := strict.SafeParse(input)
		if r.Success || len(r.Issues) != 1 || r.Issues[0].Code != IssueUnknownKey ||
			!reflect.DeepEqual(r.Issues[0].Path, []any{"a", "next", "z"}) {
			t.Fatalf("recursive policy: %+v", r)
		}
	})
	t.Run("default", func(t *testing.T) {
		t.Parallel()
		want := map[string]any{"a": map[string]any{"next": map[string]any{}}}
		if r := stripping.SafeParse(input); !r.Success || !reflect.DeepEqual(r.Data, want) {
			t.Fatalf("recursive strip: %+v", r)
		}
	})
	t.Run("allow", func(t *testing.T) {
		t.Parallel()
		if r := loose.SafeParse(input); !r.Success || !reflect.DeepEqual(r.Data, input) {
			t.Fatalf("policy leaked across parses: %+v", r)
		}
	})
}

func TestWrappedObjectRejectDefault(t *testing.T) {
	obj := Object(map[string]Schema{}).Default(map[string]any{"z": true})
	root := Object(map[string]Schema{"a": Optional(obj)}).UnknownKeys(Reject)
	r := root.SafeParse(map[string]any{})
	if r.Success || len(r.Issues) != 1 || r.Issues[0].Code != IssueDefaultInvalid ||
		!reflect.DeepEqual(r.Issues[0].Path, []any{"a", "z"}) {
		t.Fatalf("expected invalid default at a.z: %+v", r)
	}
}
