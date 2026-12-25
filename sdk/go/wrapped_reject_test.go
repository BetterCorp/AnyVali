package anyvali

import (
	"reflect"
	"testing"
)

func TestWrappedObjectReject(t *testing.T) {
	raw := map[string]any{"x": "v", "z": true}
	for _, mode := range []UnknownKeyMode{Strip, Allow} {
		obj := Object(map[string]Schema{"x": String()}).UnknownKeys(mode)
		for _, tc := range []struct {
			name  string
			field Schema
			value any
			path  []any
		}{
			{"optional", Optional(obj), raw, []any{"a", "z"}},
			{"nullable", Nullable(obj), raw, []any{"a", "z"}},
			{"array", Array(obj), []any{raw}, []any{"a", 0, "z"}},
			{"optional-array", Optional(Array(obj)), []any{raw}, []any{"a", 0, "z"}},
			{"tuple", Tuple(obj), []any{raw}, []any{"a", 0, "z"}},
			{"record", Record(obj), map[string]any{"b": raw}, []any{"a", "b", "z"}},
			{"ref", newRefSchema("#/definitions/T").Resolve(obj), raw, []any{"a", "z"}},
		} {
			t.Run(tc.name+"/"+string(mode), func(t *testing.T) {
				root := Object(map[string]Schema{"a": tc.field}).UnknownKeys(Reject)
				doc, err := ExportJSON(root, Portable)
				if err != nil {
					t.Fatal(err)
				}
				imported, err := ImportJSON(doc)
				if err != nil {
					t.Fatal(err)
				}
				for _, schema := range []Schema{root, imported} {
					r := schema.SafeParse(map[string]any{"a": tc.value})
					if r.Success || len(r.Issues) != 1 || r.Issues[0].Code != IssueUnknownKey || !reflect.DeepEqual(r.Issues[0].Path, tc.path) {
						t.Fatalf("expected unknown_key at %v, got %+v", tc.path, r)
					}
				}
			})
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
	loose := Object(map[string]Schema{"a": middle(Reject)})
	if r := loose.SafeParse(input); !r.Success || !reflect.DeepEqual(r.Data, input) {
		t.Fatalf("overridden reject leaked through wrapper: %+v", r)
	}
	for _, branch := range []Schema{Union(leaf, String()), Intersection(leaf, leaf)} {
		root := Object(map[string]Schema{"a": Optional(branch)}).UnknownKeys(Reject)
		value := map[string]any{"a": extra}
		if r := root.SafeParse(value); !r.Success || !reflect.DeepEqual(r.Data, value) {
			t.Fatalf("branch policy changed: %+v", r)
		}
	}
}

func TestWrappedObjectPreservesNonRejectModes(t *testing.T) {
	input := map[string]any{"a": map[string]any{"z": true}}
	for _, parent := range []UnknownKeyMode{"", Strip, Allow} {
		for _, child := range []UnknownKeyMode{Strip, Allow, Reject} {
			root := Object(map[string]Schema{"a": Optional(Object(map[string]Schema{}).UnknownKeys(child))})
			if parent != "" {
				root.UnknownKeys(parent)
			}
			r := root.SafeParse(input)
			if child == Reject {
				if r.Success || len(r.Issues) != 1 || r.Issues[0].Code != IssueUnknownKey {
					t.Errorf("%q/%s lost reject: %+v", parent, child, r)
				}
				continue
			}
			want := input
			if child == Strip {
				want = map[string]any{"a": map[string]any{}}
			}
			if !r.Success || !reflect.DeepEqual(r.Data, want) {
				t.Errorf("%q/%s changed output: %+v", parent, child, r)
			}
		}
	}
}

// Reuse one reference concurrently under two policies without changing its target.
func TestWrappedObjectRejectIsolation(t *testing.T) {
	ref := newRefSchema("#/definitions/T")
	ref.Resolve(Object(map[string]Schema{"next": Optional(ref)}).UnknownKeys(Allow))
	input := map[string]any{"a": map[string]any{"next": map[string]any{"z": true}}}
	strict := Object(map[string]Schema{"a": ref}).UnknownKeys(Reject)
	loose := Object(map[string]Schema{"a": ref})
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
