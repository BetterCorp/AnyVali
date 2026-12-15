using AnyVali.Parse;
using AnyVali.Schemas;

namespace AnyVali.Interchange;

/// <summary>
/// Import an AnyValiDocument back into a live Schema.
/// </summary>
public static class Importer
{
    private static void ValidateExtensions(Dictionary<string, object?>? extensions)
    {
        if (extensions is null)
            throw new InvalidOperationException("Document extensions must be an object");
        foreach (var (name, extension) in extensions)
        {
            if (extension is not Dictionary<string, object?> payload)
                throw new InvalidOperationException($"Extension namespace must be an object: {name}");
            if (payload.TryGetValue("_criticality", out var criticality)
                && criticality is not ("informational" or "semantic"))
                throw new InvalidOperationException($"Invalid extension criticality: {name}");
            if (criticality is "semantic")
                throw new ValidationError([new ValidationIssue
                {
                    Code = IssueCodes.UnsupportedExtension,
                    Message = $"Unsupported semantic extension namespace: {name}",
                    Path = ["extensions", name],
                }]);
        }
    }

    public static Schema ImportSchema(AnyValiDocument doc)
    {
        ValidateExtensions(doc.Extensions);
        var extensions = (Dictionary<string, object?>)Schema.DeepCopyDefault(doc.Extensions)!;
        var definitions = (Dictionary<string, object?>)Schema.DeepCopyDefault(
            doc.Definitions ?? new Dictionary<string, object?>())!;
        var resolvedDefs = new Dictionary<string, Schema>();

        Schema ImportNode(object? nodeObj)
        {
            var node = ToDict(nodeObj);
            if (node.TryGetValue("extensions", out var nodeExtensions))
            {
                if (nodeExtensions is not Dictionary<string, object?> payload)
                    throw new InvalidOperationException("Node extensions must be an object");
                ValidateExtensions(payload);
            }
            var kind = node.TryGetValue("kind", out var k) ? k?.ToString() : null;

            Schema schema;

            switch (kind)
            {
                case "string":
                {
                    var s = new StringSchema();
                    if (node.TryGetValue("minLength", out var ml) && ml is not null)
                        s = s.MinLength(ToInt(ml));
                    if (node.TryGetValue("maxLength", out var mxl) && mxl is not null)
                        s = s.MaxLength(ToInt(mxl));
                    if (node.TryGetValue("pattern", out var p) && p is string ps)
                        s = s.Pattern(ps);
                    if (node.TryGetValue("startsWith", out var sw) && sw is string sws)
                        s = s.StartsWith(sws);
                    if (node.TryGetValue("endsWith", out var ew) && ew is string ews)
                        s = s.EndsWith(ews);
                    if (node.TryGetValue("includes", out var inc) && inc is string incs)
                        s = s.Includes(incs);
                    if (node.TryGetValue("format", out var f) && f is string fs)
                        s = s.Format(fs);
                    schema = s;
                    break;
                }
                case "number":
                case "float64":
                {
                    var s = kind == "float64" ? (NumberSchema)new Float64Schema() : new NumberSchema();
                    schema = ApplyNumericConstraints(s, node);
                    break;
                }
                case "float32":
                    schema = ApplyNumericConstraints(new Float32Schema(), node);
                    break;
                case "int":
                case "int64":
                {
                    var s = kind == "int64" ? (IntSchema)new Int64Schema() : new IntSchema();
                    schema = ApplyNumericConstraints(s, node);
                    break;
                }
                case "int8":
                    schema = ApplyNumericConstraints(new Int8Schema(), node);
                    break;
                case "int16":
                    schema = ApplyNumericConstraints(new Int16Schema(), node);
                    break;
                case "int32":
                    schema = ApplyNumericConstraints(new Int32Schema(), node);
                    break;
                case "uint8":
                    schema = ApplyNumericConstraints(new Uint8Schema(), node);
                    break;
                case "uint16":
                    schema = ApplyNumericConstraints(new Uint16Schema(), node);
                    break;
                case "uint32":
                    schema = ApplyNumericConstraints(new Uint32Schema(), node);
                    break;
                case "uint64":
                    schema = ApplyNumericConstraints(new Uint64Schema(), node);
                    break;
                case "bool":
                    schema = new BoolSchema();
                    break;
                case "null":
                    schema = new NullSchema();
                    break;
                case "any":
                    schema = new AnySchema();
                    break;
                case "unknown":
                    schema = new UnknownSchema();
                    break;
                case "never":
                    schema = new NeverSchema();
                    break;
                case "literal":
                {
                    var value = node.TryGetValue("value", out var v) ? v : null;
                    schema = new LiteralSchema(value);
                    break;
                }
                case "enum":
                {
                    var values = node.TryGetValue("values", out var v) && v is List<object?> list
                        ? list.Where(x => x is not null).Cast<object>().ToArray()
                        : Array.Empty<object>();
                    schema = new EnumSchema(values);
                    break;
                }
                case "array":
                {
                    // Accept both "items" and "array.items" keys for compatibility
                    var itemsNode = node.TryGetValue("items", out var it) ? it
                        : node.TryGetValue("item", out var it2) ? it2
                        : node.TryGetValue("array.items", out var it3) ? it3 : null;
                    var items = itemsNode is not null ? ImportNode(itemsNode) : new AnySchema();
                    var s = new ArraySchema(items);
                    if (node.TryGetValue("minItems", out var mi) && mi is not null)
                        s = s.MinItems(ToInt(mi));
                    if (node.TryGetValue("maxItems", out var mxi) && mxi is not null)
                        s = s.MaxItems(ToInt(mxi));
                    schema = s;
                    break;
                }
                case "tuple":
                {
                    // Corpus uses "elements", export uses "items"
                    var elements = node.TryGetValue("elements", out var el) ? el
                        : node.TryGetValue("items", out var it) ? it : null;
                    var items = elements is List<object?> list
                        ? list.Select(ImportNode).ToArray()
                        : Array.Empty<Schema>();
                    schema = new TupleSchema(items);
                    break;
                }
                case "object":
                {
                    var shape = new Dictionary<string, Schema>();
                    var requiredSet = new HashSet<string>();
                    if (node.TryGetValue("required", out var req) && req is List<object?> reqList)
                    {
                        foreach (var r in reqList)
                            if (r is string rs) requiredSet.Add(rs);
                    }
                    if (node.TryGetValue("properties", out var props) && props is Dictionary<string, object?> propsDict)
                    {
                        foreach (var (propKey, propNode) in propsDict)
                        {
                            var propSchema = ImportNode(propNode);
                            if (!requiredSet.Contains(propKey))
                                propSchema = new OptionalSchema(propSchema);
                            shape[propKey] = propSchema;
                        }
                    }
                    var ukMode = UnknownKeyMode.Strip;
                    if (node.TryGetValue("unknownKeys", out var uk) && uk is string uks)
                    {
                        ukMode = uks switch
                        {
                            "strip" => UnknownKeyMode.Strip,
                            "allow" => UnknownKeyMode.Allow,
                            _ => UnknownKeyMode.Reject,
                        };
                    }
                    schema = new ObjectSchema(shape, ukMode);
                    break;
                }
                case "record":
                {
                    // Corpus uses "values", export uses "valueSchema"
                    var valueNode = node.TryGetValue("values", out var v) ? v
                        : node.TryGetValue("valueSchema", out var vs) ? vs : null;
                    schema = new RecordSchema(ImportNode(valueNode));
                    break;
                }
                case "union":
                {
                    // Accept both "variants", "schemas", and "union.variants" keys for compatibility
                    var variantsObj = node.TryGetValue("variants", out var v) ? v
                        : node.TryGetValue("schemas", out var s) ? s
                        : node.TryGetValue("union.variants", out var uv) ? uv : null;
                    var variants = variantsObj is List<object?> list
                        ? list.Select(ImportNode).ToArray()
                        : Array.Empty<Schema>();
                    schema = new UnionSchema(variants);
                    break;
                }
                case "intersection":
                {
                    var allOf = node.TryGetValue("allOf", out var a) && a is List<object?> list
                        ? list.Select(ImportNode).ToArray()
                        : Array.Empty<Schema>();
                    schema = new IntersectionSchema(allOf);
                    break;
                }
                case "optional":
                {
                    var innerNode = node.TryGetValue("schema", out var s) ? s
                        : node.TryGetValue("inner", out var i) ? i : null;
                    schema = new OptionalSchema(ImportNode(innerNode));
                    break;
                }
                case "nullable":
                {
                    var innerNode = node.TryGetValue("schema", out var s) ? s
                        : node.TryGetValue("inner", out var i) ? i : null;
                    schema = new NullableSchema(ImportNode(innerNode));
                    break;
                }
                case "ref":
                {
                    var refPath = node.TryGetValue("ref", out var r) ? r?.ToString() ?? "" : "";
                    var defName = refPath.Replace("#/definitions/", "");
                    schema = new RefSchema(refPath, () =>
                    {
                        if (resolvedDefs.TryGetValue(defName, out var cached))
                            return cached;
                        if (!definitions.TryGetValue(defName, out var defNode))
                            throw new InvalidOperationException($"Unresolved definition: {defName}");
                        var resolved = ImportNode(defNode);
                        resolvedDefs[defName] = resolved;
                        return resolved;
                    });
                    break;
                }
                default:
                    throw new InvalidOperationException($"Unsupported schema kind: {kind}");
            }

            // Apply default
            if (node.TryGetValue("default", out var defaultVal))
            {
                schema = schema.Default(defaultVal);
            }

            // Apply coercion
            if (node.TryGetValue("coerce", out var coerceVal) && coerceVal is not null)
            {
                var config = Coercion.NormalizeConfig(coerceVal);
                schema = schema.Coerce(config);
            }

            if (node.TryGetValue("metadata", out var metadata))
            {
                if (metadata is not Dictionary<string, object?>)
                    throw new InvalidOperationException("Schema metadata must be an object");
                schema.MetadataMap = (Dictionary<string, object?>)Schema.DeepCopyDefault(metadata)!;
            }

            return schema;
        }

        // Build every definition before returning a usable schema. RefSchema
        // constructors stay lazy, so self/mutual references do not expand here.
        foreach (var (name, node) in definitions)
            resolvedDefs[name] = ImportNode(node);

        var root = ImportNode(doc.Root);
        root.ImportedDefinitions = definitions;
        root.ImportedExtensions = extensions;
        return root;
    }

    private static NumberSchema ApplyNumericConstraints(NumberSchema schema, Dictionary<string, object?> node)
    {
        foreach (var name in new[] { "min", "max", "exclusiveMin", "exclusiveMax", "multipleOf" })
            if (node.TryGetValue(name, out var value) && value is not null)
                schema = schema.WithConstraint(name, value);
        return schema;
    }

    private static Dictionary<string, object?> ToDict(object? obj)
    {
        return obj as Dictionary<string, object?> ?? new Dictionary<string, object?>();
    }

    private static int ToInt(object? value)
    {
        if (!Schema.IsFiniteNumber(value) || !Schema.IsInteger(value)
            || Schema.ToDouble(value) < 0 || Schema.ToDouble(value) > int.MaxValue)
            throw new InvalidOperationException("Size constraint must be an integer between 0 and Int32.MaxValue");
        return checked(Convert.ToInt32(value));
    }
}
