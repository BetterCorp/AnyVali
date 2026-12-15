package anyvali

import (
	"encoding/json"
	"fmt"
)

const encryptedPrefix = "encrypted:"

// SensitiveTransform converts one sensitive value. Returning an error aborts the operation.
type SensitiveTransform func(path []any, value any) (any, error)

// SafeParseEncrypted validates storage data while treating sensitive values as opaque envelopes.
// Only built-in schema implementations are supported.
func SafeParseEncrypted(schema Schema, data any) ParseResult {
	if issues := validateSensitiveSchema(schema, make(map[Schema]bool)); len(issues) > 0 {
		return ParseResult{Issues: issues}
	}
	projected := make(encryptedProjection).project(schema)
	return projected.schema.SafeParse(data)
}

// Encrypt parses plaintext, transforms sensitive values, and validates the storage result.
// Only built-in schema implementations are supported.
func Encrypt(schema Schema, data any, transform SensitiveTransform) (any, error) {
	if issues := validateSensitiveSchema(schema, make(map[Schema]bool)); len(issues) > 0 {
		return nil, &ValidationError{Issues: issues}
	}
	plain, err := schema.Parse(data)
	if err != nil {
		return nil, err
	}
	encrypted, err := transformSensitive(schema, plain, nil, "encrypt", transform, map[string]any{})
	if err != nil {
		return nil, err
	}
	checked := SafeParseEncrypted(schema, encrypted)
	if !checked.Success {
		return nil, &ValidationError{Issues: checked.Issues}
	}
	return checked.Data, nil
}

// Decrypt validates storage data, transforms sensitive values, and parses plaintext.
// Only built-in schema implementations are supported.
func Decrypt(schema Schema, data any, transform SensitiveTransform) (any, error) {
	checked := SafeParseEncrypted(schema, data)
	if !checked.Success {
		return nil, &ValidationError{Issues: checked.Issues}
	}
	plain, err := transformSensitive(schema, checked.Data, nil, "decrypt", transform, map[string]any{})
	if err != nil {
		return nil, err
	}
	return schema.Parse(plain)
}

// Check the entire graph before parsing or calling transforms, including
// absent fields and unselected branches. ToNode alone cannot establish that a
// public Schema implementation has the traversal semantics we require.
func validateSensitiveSchema(schema Schema, seen map[Schema]bool) []ValidationIssue {
	var children []Schema
	switch s := schema.(type) {
	case *StringSchema, *IntSchema, *Float64Schema, *BoolSchema, *NullSchema,
		*LiteralSchema, *EnumSchema, *AnySchema, *UnknownSchema, *NeverSchema:
		return nil
	case *ObjectSchema:
		for _, child := range s.properties {
			children = append(children, child)
		}
	case *ArraySchema:
		children = []Schema{s.item}
	case *RecordSchema:
		children = []Schema{s.valueSchema}
	case *TupleSchema:
		children = s.items
	case *UnionSchema:
		children = s.schemas
	case *IntersectionSchema:
		children = s.schemas
	case *OptionalSchema:
		children = []Schema{s.inner}
	case *NullableSchema:
		children = []Schema{s.inner}
	case *RefSchema:
		if s.resolved != nil {
			children = []Schema{s.resolved}
		}
	default:
		return []ValidationIssue{{
			Code:    IssueUnsupportedSchemaKind,
			Message: fmt.Sprintf("unsupported schema implementation %T for sensitive data operations", schema),
		}}
	}
	// Only built-in pointer types reach this map; public implementations need
	// not be comparable. Track nodes to permit shared and recursive graphs.
	if seen[schema] {
		return nil
	}
	seen[schema] = true
	for _, child := range children {
		if issues := validateSensitiveSchema(child, seen); len(issues) > 0 {
			return issues
		}
	}
	return nil
}

// opaque propagates only along edges that pass the same value through.
type projectedNode struct {
	schema Schema
	opaque bool
}

// Key by reference occurrence, not by name: separately imported graphs can
// reuse names, and each occurrence has its own metadata and modifiers.
type encryptedProjection map[*RefSchema]projectedNode

func (p encryptedProjection) project(schema Schema) projectedNode {
	if marker, ok := schema.(interface{ isSensitive() bool }); ok && marker.isSensitive() {
		var envelope Schema = String().StartsWith(encryptedPrefix).MinLength(len(encryptedPrefix) + 1)
		switch schema.(type) {
		case *OptionalSchema:
			envelope = Optional(envelope)
		case *NullableSchema:
			envelope = Nullable(envelope)
		}
		return projectedNode{schema: envelope, opaque: true}
	}

	// Copy only the containers whose children change. Leave the plaintext
	// graph intact, and never descend through an opaque parent.
	switch s := schema.(type) {
	case *RefSchema:
		if previous, ok := p[s]; ok {
			return previous
		}
		ref := *s
		p[s] = projectedNode{schema: &ref} // bind recursive references before descending
		target := p.project(s.resolved)
		ref.resolved = target.schema
		if target.opaque {
			ref.coercions = nil
		}
		p[s] = projectedNode{schema: &ref, opaque: target.opaque}
		return p[s]
	case *OptionalSchema:
		wrapper := *s
		child := p.project(s.inner)
		wrapper.inner = child.schema
		if child.opaque {
			wrapper.coercions = nil
		}
		return projectedNode{schema: &wrapper, opaque: child.opaque}
	case *NullableSchema:
		wrapper := *s
		child := p.project(s.inner)
		wrapper.inner = child.schema
		if child.opaque {
			wrapper.coercions = nil
		}
		return projectedNode{schema: &wrapper, opaque: child.opaque}
	case *ObjectSchema:
		obj := *s
		obj.properties = make(map[string]Schema, len(s.properties))
		for key, child := range s.properties {
			obj.properties[key] = p.project(child).schema
		}
		schema = &obj
	case *ArraySchema:
		array := *s
		array.item = p.project(s.item).schema
		schema = &array
	case *RecordSchema:
		record := *s
		record.valueSchema = p.project(s.valueSchema).schema
		schema = &record
	case *TupleSchema:
		tuple := *s
		tuple.items = p.projectList(s.items)
		schema = &tuple
	case *UnionSchema:
		union := *s
		union.schemas = p.projectList(s.schemas)
		schema = &union
	case *IntersectionSchema:
		intersection := *s
		intersection.schemas = p.projectList(s.schemas)
		schema = &intersection
	}
	return projectedNode{schema: schema}
}

func (p encryptedProjection) projectList(children []Schema) []Schema {
	out := make([]Schema, len(children))
	for i, child := range children {
		out[i] = p.project(child).schema
	}
	return out
}

func transformSensitive(schema Schema, value any, path []any, mode string, transform SensitiveTransform, cache map[string]any) (any, error) {
	if marker, ok := schema.(interface{ isSensitive() bool }); ok && marker.isSensitive() && value != nil {
		keyBytes, _ := json.Marshal(path)
		key := string(keyBytes)
		if cached, ok := cache[key]; ok {
			return cached, nil
		}
		if mode == "encrypt" {
			checked := schema.SafeParse(value)
			if !checked.Success {
				return nil, &ValidationError{Issues: checked.Issues}
			}
			value = checked.Data
		}
		result, err := transform(append([]any(nil), path...), value)
		if err != nil {
			return nil, err
		}
		cache[key] = result
		return result, nil
	}

	switch s := schema.(type) {
	case *ObjectSchema:
		obj, ok := value.(map[string]any)
		if !ok {
			return value, nil
		}
		out := make(map[string]any, len(obj))
		for k, v := range obj {
			out[k] = v
		}
		for k, child := range s.properties {
			if v, exists := obj[k]; exists {
				var err error
				out[k], err = transformSensitive(child, v, append(path, k), mode, transform, cache)
				if err != nil {
					return nil, err
				}
			}
		}
		return out, nil
	case *ArraySchema:
		return transformSlice(s.item, value, path, mode, transform, cache)
	case *TupleSchema:
		arr, ok := value.([]any)
		if !ok {
			return value, nil
		}
		out := append([]any(nil), arr...)
		for i, child := range s.items {
			var err error
			out[i], err = transformSensitive(child, arr[i], append(path, i), mode, transform, cache)
			if err != nil {
				return nil, err
			}
		}
		return out, nil
	case *RecordSchema:
		obj, ok := value.(map[string]any)
		if !ok {
			return value, nil
		}
		out := make(map[string]any, len(obj))
		for k, v := range obj {
			var err error
			out[k], err = transformSensitive(s.valueSchema, v, append(path, k), mode, transform, cache)
			if err != nil {
				return nil, err
			}
		}
		return out, nil
	case *OptionalSchema:
		return transformSensitive(s.inner, value, path, mode, transform, cache)
	case *NullableSchema:
		if value == nil {
			return nil, nil
		}
		return transformSensitive(s.inner, value, path, mode, transform, cache)
	case *UnionSchema:
		for _, child := range s.schemas {
			match := child.SafeParse(value)
			if mode == "decrypt" {
				match = SafeParseEncrypted(child, value)
			}
			if match.Success {
				return transformSensitive(child, value, path, mode, transform, cache)
			}
		}
	case *IntersectionSchema:
		result := value
		for _, child := range s.schemas {
			var err error
			result, err = transformSensitive(child, result, path, mode, transform, cache)
			if err != nil {
				return nil, err
			}
		}
		return result, nil
	case *RefSchema:
		if s.resolved != nil {
			return transformSensitive(s.resolved, value, path, mode, transform, cache)
		}
	}
	return value, nil
}

func transformSlice(item Schema, value any, path []any, mode string, transform SensitiveTransform, cache map[string]any) (any, error) {
	arr, ok := value.([]any)
	if !ok {
		return value, nil
	}
	out := make([]any, len(arr))
	for i, v := range arr {
		var err error
		out[i], err = transformSensitive(item, v, append(path, i), mode, transform, cache)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
