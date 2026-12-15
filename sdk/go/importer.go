package anyvali

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
)

// importContext owns reference resolution for one document. Placeholders are
// registered before descending so recursive references share the completed graph.
type importContext struct {
	refs        map[string]*RefSchema
	pendingRefs map[string][]*RefSchema
}

// Import converts a Document to a Schema.
func Import(doc *Document) (Schema, error) {
	if doc == nil {
		return nil, fmt.Errorf("document is nil")
	}
	if err := validateExtensions(doc.Extensions); err != nil {
		return nil, err
	}
	ctx := &importContext{refs: make(map[string]*RefSchema), pendingRefs: make(map[string][]*RefSchema)}
	// Required extension rules must not disappear in unused definitions either.
	// Reuse the same reference cache so recursive graphs still bind normally.
	for name, node := range doc.Definitions {
		if _, err := ctx.importNode(node, doc.Definitions); err != nil {
			return nil, fmt.Errorf("definition %q: %w", name, err)
		}
	}
	return ctx.importNode(doc.Root, doc.Definitions)
}

func validateExtensions(extensions map[string]any) error {
	for namespace, raw := range extensions {
		extension, ok := raw.(map[string]any)
		if !ok || extension == nil {
			return fmt.Errorf("extension namespace must be an object: %s", namespace)
		}
		criticality, present := extension["_criticality"]
		if present && criticality != "informational" && criticality != "semantic" {
			return fmt.Errorf("invalid extension criticality: %s", namespace)
		}
		if criticality == "semantic" {
			return &ValidationError{Issues: []ValidationIssue{{
				Code:    IssueUnsupportedExtension,
				Message: "Unsupported semantic extension namespace: " + namespace,
				Path:    []any{"extensions", namespace},
			}}}
		}
	}
	return nil
}

// ImportJSON parses JSON bytes into a Document and then converts to a Schema.
func ImportJSON(data []byte) (Schema, error) {
	var doc Document
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("failed to parse JSON: trailing value or invalid content")
	}
	return Import(&doc)
}

// importNode builds one schema using this document's reference-resolution context.
func (ctx *importContext) importNode(node map[string]any, defs map[string]map[string]any) (schema Schema, err error) {
	// Apply common modifiers once for every kind, including reference occurrences.
	defer func() {
		if err == nil && schema != nil {
			if target, ok := schema.(interface{ importNodeModifiers(map[string]any) }); ok {
				target.importNodeModifiers(node)
			}
		}
	}()
	if node == nil {
		return nil, fmt.Errorf("schema node is nil")
	}

	if raw, present := node["extensions"]; present {
		extensions, ok := raw.(map[string]any)
		if !ok || extensions == nil {
			return nil, fmt.Errorf("node extensions must be an object")
		}
		if err := validateExtensions(extensions); err != nil {
			return nil, err
		}
	}

	kind, ok := node["kind"].(string)
	if !ok {
		return nil, fmt.Errorf("schema node missing 'kind' field")
	}
	if err := validateImportedCoercions(node, defs); err != nil {
		return nil, err
	}

	switch kind {
	case "string":
		return importStringSchema(node)
	case "number", "float64":
		return importFloat64Schema(node, kind)
	case "float32":
		return importFloat32Schema(node)
	case "int", "int64":
		return importIntSchema(node, kind, math.MinInt64, math.MaxInt64)
	case "int8":
		return importIntSchema(node, kind, math.MinInt8, math.MaxInt8)
	case "int16":
		return importIntSchema(node, kind, math.MinInt16, math.MaxInt16)
	case "int32":
		return importIntSchema(node, kind, math.MinInt32, math.MaxInt32)
	case "uint8":
		return importUintSchema(node, kind, 0, math.MaxUint8)
	case "uint16":
		return importUintSchema(node, kind, 0, math.MaxUint16)
	case "uint32":
		return importUintSchema(node, kind, 0, math.MaxUint32)
	case "uint64":
		return importUintSchema(node, kind, 0, math.MaxUint64)
	case "bool":
		return importBoolSchema(node)
	case "null":
		s := Null()
		return s, nil
	case "any":
		s := Any()
		return s, nil
	case "unknown":
		s := Unknown()
		return s, nil
	case "never":
		s := Never()
		return s, nil
	case "literal":
		return importLiteralSchema(node)
	case "enum":
		return importEnumSchema(node)
	case "array":
		return ctx.importArraySchema(node, defs)
	case "tuple":
		return ctx.importTupleSchema(node, defs)
	case "object":
		return ctx.importObjectSchema(node, defs)
	case "record":
		return ctx.importRecordSchema(node, defs)
	case "union":
		return ctx.importUnionSchema(node, defs)
	case "intersection":
		return ctx.importIntersectionSchema(node, defs)
	case "optional":
		return ctx.importOptionalSchema(node, defs)
	case "nullable":
		return ctx.importNullableSchema(node, defs)
	case "ref":
		return ctx.importRefSchema(node, defs)
	default:
		return nil, fmt.Errorf("unsupported schema kind: %s", kind)
	}
}

// importStringSchema build string constraints; importNode attaches common modifiers.
func importStringSchema(node map[string]any) (*StringSchema, error) {
	s := String()
	if v, ok, err := getCountConstraint(node, "minLength"); err != nil {
		return nil, err
	} else if ok {
		s.MinLength(v)
	}
	if v, ok, err := getCountConstraint(node, "maxLength"); err != nil {
		return nil, err
	} else if ok {
		s.MaxLength(v)
	}
	if v, ok := node["pattern"].(string); ok {
		s.Pattern(v)
	}
	if v, ok := node["startsWith"].(string); ok {
		s.StartsWith(v)
	}
	if v, ok := node["endsWith"].(string); ok {
		s.EndsWith(v)
	}
	if v, ok := node["includes"].(string); ok {
		s.Includes(v)
	}
	if v, ok := node["format"].(string); ok {
		s.Format(v)
	}
	return s, nil
}

// importFloat64Schema build number/float64 constraints without changing the requested kind.
func importFloat64Schema(node map[string]any, kind string) (*Float64Schema, error) {
	s := newFloat64Schema(kind)
	if err := importNumericConstraintsFloat(s, node); err != nil {
		return nil, err
	}
	return s, nil
}

// importFloat32Schema build float32 constraints before shared modifier import.
func importFloat32Schema(node map[string]any) (*Float32Schema, error) {
	s := Float32()
	if err := importNumericConstraintsFloat(s, node); err != nil {
		return nil, err
	}
	return s, nil
}

func importNumericConstraintsFloat(s *Float64Schema, node map[string]any) error {
	for _, key := range []string{"min", "max", "exclusiveMin", "exclusiveMax", "multipleOf"} {
		value, present := node[key]
		if !present {
			continue
		}
		n, ok := toFloat64(value)
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("%s must be a finite float64 number", key)
		}
		switch key {
		case "min":
			s.Min(n)
		case "max":
			s.Max(n)
		case "exclusiveMin":
			s.ExclusiveMin(n)
		case "exclusiveMax":
			s.ExclusiveMax(n)
		case "multipleOf":
			s.MultipleOf(n)
		}
	}
	return nil
}

// importIntSchema preserve the signed target width while importing numeric constraints.
func importIntSchema(node map[string]any, kind string, low, high int64) (*IntSchema, error) {
	s := newIntSchema(kind, low, high)
	if err := importNumericConstraintsInt(s, node); err != nil {
		return nil, err
	}
	return s, nil
}

// importUintSchema preserve the unsigned target width while importing numeric constraints.
func importUintSchema(node map[string]any, kind string, low, high uint64) (*IntSchema, error) {
	s := newUintSchema(kind, low, high)
	if err := importNumericConstraintsInt(s, node); err != nil {
		return nil, err
	}
	return s, nil
}

func importNumericConstraintsInt(s *IntSchema, node map[string]any) error {
	for _, key := range []string{"min", "max", "exclusiveMin", "exclusiveMax", "multipleOf"} {
		value, present := node[key]
		if !present {
			continue
		}
		rat, ok := exactNumberRat(value)
		if !ok {
			return fmt.Errorf("%s must be a finite numeric constraint", key)
		}
		if s.exactConstraints == nil {
			s.exactConstraints = make(map[string]exactConstraint)
		}
		s.exactConstraints[key] = exactConstraint{value: value, rat: rat}
	}
	return nil
}

// importBoolSchema build the boolean validator before shared modifier import.
func importBoolSchema(node map[string]any) (*BoolSchema, error) {
	s := Bool()
	return s, nil
}

func importLiteralSchema(node map[string]any) (*LiteralSchema, error) {
	value, ok := node["value"]
	if !ok {
		return nil, fmt.Errorf("literal schema missing 'value' field")
	}
	if err := validateImportedLiteral(value); err != nil {
		return nil, err
	}
	return Literal(value), nil
}

// Reject numeric literals outside the bounded exact comparison range at import
// time instead of creating a schema that rejects its own literal value.
func validateImportedLiteral(value any) error {
	value = primitiveLiteralValue(value)
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64,
		float32, float64, json.Number:
		if _, ok := exactNumberRat(value); !ok {
			return fmt.Errorf("numeric literal exceeds the supported exact comparison range")
		}
	}
	return nil
}

// importEnumSchema validate the allowed values before constructing an enum.
func importEnumSchema(node map[string]any) (*EnumSchema, error) {
	values, ok := node["values"].([]any)
	if !ok {
		return nil, fmt.Errorf("enum schema missing 'values' field")
	}
	for _, value := range values {
		if err := validateImportedLiteral(value); err != nil {
			return nil, err
		}
	}
	s := Enum(values...)
	return s, nil
}

// importArraySchema import the item schema and validate array length constraints.
func (ctx *importContext) importArraySchema(node map[string]any, defs map[string]map[string]any) (*ArraySchema, error) {
	// Accept both "item" and "items" keys for compatibility
	itemNode, ok := node["item"].(map[string]any)
	if !ok {
		itemNode, ok = node["items"].(map[string]any)
	}
	if !ok {
		return nil, fmt.Errorf("array schema missing 'item' or 'items' field")
	}
	item, err := ctx.importNode(itemNode, defs)
	if err != nil {
		return nil, fmt.Errorf("array item: %w", err)
	}
	s := Array(item)
	if v, ok, err := getCountConstraint(node, "minItems"); err != nil {
		return nil, err
	} else if ok {
		s.MinItems(v)
	}
	if v, ok, err := getCountConstraint(node, "maxItems"); err != nil {
		return nil, err
	} else if ok {
		s.MaxItems(v)
	}
	return s, nil
}

func (ctx *importContext) importTupleSchema(node map[string]any, defs map[string]map[string]any) (*TupleSchema, error) {
	raw, present := node["elements"]
	if !present {
		raw = node["items"]
	}
	itemNodes, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("tuple schema missing or invalid 'elements' field")
	}
	items := make([]Schema, len(itemNodes))
	for i, itemNode := range itemNodes {
		m, ok := itemNode.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("tuple item %d is not a valid schema node", i)
		}
		item, err := ctx.importNode(m, defs)
		if err != nil {
			return nil, fmt.Errorf("tuple item %d: %w", i, err)
		}
		items[i] = item
	}
	return Tuple(items...), nil
}

// importObjectSchema import property schemas, required fields, and unknown-key behavior.
func (ctx *importContext) importObjectSchema(node map[string]any, defs map[string]map[string]any) (*ObjectSchema, error) {
	propsNode, ok := node["properties"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("object schema missing 'properties' field")
	}
	props := make(map[string]Schema)
	for key, val := range propsNode {
		m, ok := val.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("property %q is not a valid schema node", key)
		}
		schema, err := ctx.importNode(m, defs)
		if err != nil {
			return nil, fmt.Errorf("property %q: %w", key, err)
		}
		props[key] = schema
	}
	s := Object(props)

	// Set required fields
	if reqList, ok := node["required"].([]any); ok {
		reqs := make([]string, 0, len(reqList))
		for _, r := range reqList {
			if rs, ok := r.(string); ok {
				reqs = append(reqs, rs)
			}
		}
		s.Required(reqs...)
	}

	// Set unknown keys mode
	if mode, ok := node["unknownKeys"].(string); ok {
		s.UnknownKeys(UnknownKeyMode(mode))
	}

	return s, nil
}

func (ctx *importContext) importRecordSchema(node map[string]any, defs map[string]map[string]any) (*RecordSchema, error) {
	raw, present := node["values"]
	if !present {
		raw, present = node["valueSchema"]
		if !present {
			raw = node["value"]
		}
	} // Compatibility aliases; exports follow the specification.
	valueNode, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("record schema missing or invalid 'values' field")
	}
	value, err := ctx.importNode(valueNode, defs)
	if err != nil {
		return nil, fmt.Errorf("record value: %w", err)
	}
	return Record(value), nil
}

func (ctx *importContext) importUnionSchema(node map[string]any, defs map[string]map[string]any) (*UnionSchema, error) {
	// Accept both "schemas" and "variants" keys for compatibility
	schemasNode, ok := node["schemas"].([]any)
	if !ok {
		schemasNode, ok = node["variants"].([]any)
	}
	if !ok {
		return nil, fmt.Errorf("union schema missing 'schemas' or 'variants' field")
	}
	schemas := make([]Schema, len(schemasNode))
	for i, sn := range schemasNode {
		m, ok := sn.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("union schema %d is not a valid schema node", i)
		}
		schema, err := ctx.importNode(m, defs)
		if err != nil {
			return nil, fmt.Errorf("union schema %d: %w", i, err)
		}
		schemas[i] = schema
	}
	return Union(schemas...), nil
}

func (ctx *importContext) importIntersectionSchema(node map[string]any, defs map[string]map[string]any) (*IntersectionSchema, error) {
	raw, present := node["allOf"]
	if !present {
		raw = node["schemas"]
	}
	schemasNode, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("intersection schema missing or invalid 'allOf' field")
	}
	schemas := make([]Schema, len(schemasNode))
	for i, sn := range schemasNode {
		m, ok := sn.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("intersection schema %d is not a valid schema node", i)
		}
		schema, err := ctx.importNode(m, defs)
		if err != nil {
			return nil, fmt.Errorf("intersection schema %d: %w", i, err)
		}
		schemas[i] = schema
	}
	return Intersection(schemas...), nil
}

// importOptionalSchema builds the child tree; importNode attaches wrapper modifiers.
func (ctx *importContext) importOptionalSchema(node map[string]any, defs map[string]map[string]any) (*OptionalSchema, error) {
	schemaNode, ok := node["schema"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("optional schema missing 'schema' field")
	}
	inner, err := ctx.importNode(schemaNode, defs)
	if err != nil {
		return nil, fmt.Errorf("optional inner: %w", err)
	}
	s := Optional(inner)
	return s, nil
}

// importNullableSchema builds the child tree; importNode attaches wrapper modifiers.
func (ctx *importContext) importNullableSchema(node map[string]any, defs map[string]map[string]any) (*NullableSchema, error) {
	schemaNode, ok := node["schema"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("nullable schema missing 'schema' field")
	}
	inner, err := ctx.importNode(schemaNode, defs)
	if err != nil {
		return nil, fmt.Errorf("nullable inner: %w", err)
	}
	s := Nullable(inner)
	return s, nil
}

// importRefSchema shares definition resolution while retaining modifiers per occurrence.
// Pending wrappers bind to the completed target so recursive refs add no proxy depth.
func (ctx *importContext) importRefSchema(node map[string]any, defs map[string]map[string]any) (*RefSchema, error) {
	ref, ok := node["ref"].(string)
	if !ok {
		return nil, fmt.Errorf("ref schema missing 'ref' field")
	}
	occurrence := newRefSchema(ref)
	if cached, ok := ctx.refs[ref]; ok {
		if cached.resolved != nil {
			occurrence.Resolve(cached.resolved)
		} else {
			ctx.pendingRefs[ref] = append(ctx.pendingRefs[ref], occurrence)
		}
		return occurrence, nil
	}
	placeholder := newRefSchema(ref)
	ctx.refs[ref] = placeholder
	ctx.pendingRefs[ref] = append(ctx.pendingRefs[ref], occurrence)
	const defPrefix = "#/definitions/"
	if len(ref) > len(defPrefix) && ref[:len(defPrefix)] == defPrefix {
		if defNode, ok := defs[ref[len(defPrefix):]]; ok {
			resolved, err := ctx.importNode(defNode, defs)
			if err != nil {
				return nil, fmt.Errorf("ref %q: %w", ref, err)
			}
			placeholder.Resolve(resolved)
			for _, pending := range ctx.pendingRefs[ref] {
				pending.Resolve(resolved)
			}
			delete(ctx.pendingRefs, ref)
		}
	}
	return occurrence, nil
}

// Helper functions for extracting typed values from node maps.

func getFloat(node map[string]any, key string) (float64, bool) {
	v, ok := node[key]
	if !ok {
		return 0, false
	}
	f, ok := toFloat64(v)
	return f, ok
}

func getCountConstraint(node map[string]any, key string) (int, bool, error) {
	v, ok := node[key]
	if !ok {
		return 0, false, nil
	}
	rat, ok := exactNumberRat(v)
	if !ok || !rat.IsInt() || !rat.Num().IsInt64() {
		return 0, false, fmt.Errorf("%s must be a nonnegative integer within the platform int range", key)
	}
	n := rat.Num().Int64()
	if n < 0 || int64(int(n)) != n {
		return 0, false, fmt.Errorf("%s must be a nonnegative integer within the platform int range", key)
	}
	return int(n), true, nil
}

// validateImportedCoercions rejects incompatible targets and operation order before
// attaching modifiers. Legacy short conversions retain their runtime semantics.
func validateImportedCoercions(node map[string]any, defs map[string]map[string]any) error {
	config, present := node["coerce"]
	if !present {
		return nil
	}
	var operations []any
	switch value := config.(type) {
	case string:
		operations = []any{value}
	case []any:
		operations = value
	default:
		return fmt.Errorf("coerce must be an identifier or ordered list")
	}
	if len(operations) == 0 {
		return nil
	}
	kind, err := importedCoercionTarget(node, defs, 0)
	if err != nil {
		return err
	}
	expected := ""
	switch kind {
	case "int", "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64":
		expected = "int"
	case "number", "float32", "float64":
		expected = "number"
	case "bool":
		expected = "bool"
	}
	converted, preprocessed := false, false
	for _, operation := range operations {
		token, ok := operation.(string)
		if !ok {
			return fmt.Errorf("coerce identifiers must be strings")
		}
		switch token {
		case "trim", "lower", "upper":
			if kind != "string" {
				if converted {
					return fmt.Errorf("string preprocessing must precede conversion for %s", kind)
				}
				preprocessed = true
			}
		case "int", "number", "bool", "string->int", "string->number", "string->bool":
			if expected == "" || strings.TrimPrefix(token, "string->") != expected {
				return fmt.Errorf("coercion %q does not match target kind %s", token, kind)
			}
			converted = true
		default:
			return fmt.Errorf("unknown coercion identifier %q", token)
		}
	}
	if preprocessed && !converted {
		return fmt.Errorf("string preprocessing requires a matching conversion for %s", kind)
	}
	return nil
}

// importedCoercionTarget follows transparent schema edges with a fixed depth bound.
// Reading the document also handles recursive refs not yet bound in the Go graph.
func importedCoercionTarget(node map[string]any, defs map[string]map[string]any, depth int) (string, error) {
	if depth >= maxValidationDepth || node == nil {
		return "", fmt.Errorf("unresolved or excessively nested coercion target")
	}
	kind, _ := node["kind"].(string)
	switch kind {
	case "optional", "nullable":
		child, _ := node["schema"].(map[string]any)
		return importedCoercionTarget(child, defs, depth+1)
	case "ref":
		ref, _ := node["ref"].(string)
		const prefix = "#/definitions/"
		if !strings.HasPrefix(ref, prefix) {
			return "", fmt.Errorf("invalid coercion reference target")
		}
		return importedCoercionTarget(defs[strings.TrimPrefix(ref, prefix)], defs, depth+1)
	default:
		return kind, nil
	}
}

// importCoercions accepts one identifier or an ordered list without moving node ownership.
func importCoercions(b *baseSchema, node map[string]any) {
	var cs []any
	switch value := node["coerce"].(type) {
	case string:
		cs = []any{value}
	case []any:
		cs = value
	default:
		return
	}
	for _, c := range cs {
		if s, ok := c.(string); ok {
			b.addCoercion(CoercionType(s))
		}
	}
}

func importDefault(b *baseSchema, node map[string]any) {
	v, ok := node["default"]
	if !ok {
		return
	}
	b.setDefault(v)
}
