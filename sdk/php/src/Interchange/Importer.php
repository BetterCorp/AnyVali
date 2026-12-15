<?php

declare(strict_types=1);

namespace AnyVali\Interchange;

use AnyVali\AnyValiDocument;
use AnyVali\Schema;
use AnyVali\UnknownKeyMode;
use AnyVali\Schemas\{
    AnySchema,
    ArraySchema,
    BoolSchema,
    EnumSchema,
    IntSchema,
    IntersectionSchema,
    LiteralSchema,
    NeverSchema,
    NullSchema,
    NullableSchema,
    NumberSchema,
    ObjectSchema,
    OptionalSchema,
    RecordSchema,
    RefSchema,
    StringSchema,
    TupleSchema,
    UnionSchema,
    UnknownSchema,
};

final class Importer
{
    private const MAX_DEPTH = 64;
    private int $depth = 0;
    /** @var array<string, Schema> */
    private array $resolved = [];
    /** @var array<string, bool> */
    private array $active = [];
    /** @var array<string, list<RefSchema>> */
    private array $pending = [];

    private function __construct()
    {
    }

    /**
     * Import a schema from an AnyValiDocument.
     */
    public static function import(AnyValiDocument $doc): Schema
    {
        self::validateExtensions($doc->extensions);
        $importer = new self();
        // Validate unused definitions without populating the reference cache.
        // Pre-resolving them can collapse a long reference chain and bypass the
        // import depth bound when the root is imported afterwards.
        foreach ($doc->definitions as $node) {
            self::validateNodeExtensions($node);
        }
        return $importer->node($doc->root, $doc->definitions);
    }

    private static function validateExtensions(mixed $extensions): void
    {
        if ($extensions instanceof \stdClass) $extensions = get_object_vars($extensions);
        // Native PHP arrays represent namespace maps, including numeric names.
        // JSON arrays are rejected before object identity is converted.
        if (!is_array($extensions)) {
            throw new \RuntimeException('Extensions must be an object');
        }
        foreach ($extensions as $namespace => $extension) {
            $object = $extension instanceof \stdClass;
            if ($object) $extension = get_object_vars($extension);
            if (!is_array($extension) || (!$object && $extension !== [] && array_is_list($extension))) {
                throw new \RuntimeException("Extension namespace must be an object: {$namespace}");
            }
            $criticality = array_key_exists('_criticality', $extension) ? $extension['_criticality'] : 'informational';
            if (!in_array($criticality, ['informational', 'semantic'], true)) {
                throw new \RuntimeException("Invalid extension criticality: {$namespace}");
            }
            if ($criticality === 'semantic') {
                throw new \AnyVali\ValidationError([new \AnyVali\ValidationIssue(
                    code: \AnyVali\IssueCodes::UNSUPPORTED_EXTENSION,
                    message: "Unsupported semantic extension namespace: {$namespace}",
                    path: ['extensions', (string)$namespace],
                )]);
            }
        }
    }

    /** Validate extension declarations in every inline schema position. */
    private static function validateNodeExtensions(mixed $node, int $depth = 0): void
    {
        if (!is_array($node)) {
            throw new \RuntimeException('Invalid schema node: expected an array');
        }
        if ($depth >= self::MAX_DEPTH) {
            throw new \RuntimeException('Maximum schema import depth exceeded');
        }
        self::validateExtensions(array_key_exists('extensions', $node) ? $node['extensions'] : []);
        $children = match ($node['kind'] ?? null) {
            'array' => [$node['items'] ?? $node['item'] ?? $node['array.items'] ?? ['kind' => 'any']],
            'tuple' => $node['elements'] ?? $node['items'] ?? [],
            'object' => array_values($node['properties'] ?? []),
            'record' => [array_key_exists('values', $node) ? $node['values'] : ($node['valueSchema'] ?? null)],
            'union' => $node['variants'] ?? $node['schemas'] ?? $node['union.variants'] ?? [],
            'intersection' => $node['allOf'] ?? [],
            'optional', 'nullable' => [$node['schema'] ?? $node['inner'] ?? ['kind' => 'any']],
            default => [],
        };
        foreach ($children as $child) {
            self::validateNodeExtensions($child, $depth + 1);
        }
    }

    /**
     * Import from a JSON string.
     */
    public static function importJson(string $json): Schema
    {
        return self::import(AnyValiDocument::fromJson($json));
    }

    /**
     * Import from array.
     * @param array<string, mixed> $data
     */
    public static function importArray(array $data): Schema
    {
        return self::import(AnyValiDocument::fromArray($data));
    }

    /**
     * Import a single schema node, rejecting malformed nodes with a controlled exception.
     * @param mixed $node
     * @param array<string, array<string, mixed>> $definitions
     * @throws \RuntimeException
     */
    public static function importNode(mixed $node, array $definitions = []): Schema
    {
        return (new self())->node($node, $definitions);
    }

    private function node(mixed $node, array $definitions): Schema
    {
        if (!is_array($node)) {
            throw new \RuntimeException('Invalid schema node: expected an array');
        }
        if ($this->depth >= self::MAX_DEPTH) {
            throw new \RuntimeException('Maximum schema import depth exceeded');
        }
        $this->depth++;
        try {
            self::validateExtensions(array_key_exists('extensions', $node) ? $node['extensions'] : []);
            $kind = $node['kind'] ?? null;

            if ($kind === null) {
                throw new \RuntimeException('Schema node missing "kind" field');
            }

            $schema = match ($kind) {
                'string' => $this->importString($node),
                'number', 'float64', 'float32' => $this->importNumber($node, $kind),
                'int', 'int8', 'int16', 'int32', 'int64',
                'uint8', 'uint16', 'uint32', 'uint64' => $this->importInt($node, $kind),
                'bool' => $this->importBool($node),
                'null' => new NullSchema(),
                'any' => new AnySchema(),
                'unknown' => new UnknownSchema(),
                'never' => new NeverSchema(),
                'literal' => new LiteralSchema($node['value'] ?? null),
                'enum' => new EnumSchema($node['values'] ?? []),
                'array' => $this->importArray2($node, $definitions),
                'tuple' => $this->importTuple($node, $definitions),
                'object' => $this->importObject($node, $definitions),
                'record' => $this->importRecord($node, $definitions),
                'union' => $this->importUnion($node, $definitions),
                'intersection' => $this->importIntersection($node, $definitions),
                'optional' => $this->importOptional($node, $definitions),
                'nullable' => $this->importNullable($node, $definitions),
                'ref' => new RefSchema($node['ref'] ?? ''),
                default => throw new \RuntimeException("Unsupported schema kind: {$kind}"),
            };

            // Apply coerce
            if (isset($node['coerce'])) {
                $schema = $schema->coerce($node['coerce']);
            }

            // Apply default
            if (array_key_exists('default', $node)) {
                $schema = $schema->default($node['default']);
            }

            if (isset($node['metadata']) && is_array($node['metadata'])) {
                $schema = $schema->importMetadata($node['metadata']);
            }

            if ($schema instanceof RefSchema) {
                $this->resolveRef($schema, $definitions);
            }
            return $schema;
        } finally {
            $this->depth--;
        }
    }

    /**
     * @param array<string, mixed> $node
     */
    private function importString(array $node): StringSchema
    {
        $schema = new StringSchema();
        if (isset($node['minLength'])) $schema = $schema->minLength((int)$node['minLength']);
        if (isset($node['maxLength'])) $schema = $schema->maxLength((int)$node['maxLength']);
        if (isset($node['pattern'])) $schema = $schema->pattern($node['pattern']);
        if (isset($node['startsWith'])) $schema = $schema->startsWith($node['startsWith']);
        if (isset($node['endsWith'])) $schema = $schema->endsWith($node['endsWith']);
        if (isset($node['includes'])) $schema = $schema->includes($node['includes']);
        if (isset($node['format'])) $schema = $schema->format($node['format']);
        return $schema;
    }

    /**
     * @param array<string, mixed> $node
     */
    private function importNumber(array $node, string $kind): NumberSchema
    {
        $schema = new NumberSchema($kind);
        if (isset($node['min'])) $schema = $schema->min($node['min']);
        if (isset($node['max'])) $schema = $schema->max($node['max']);
        if (isset($node['exclusiveMin'])) $schema = $schema->exclusiveMin($node['exclusiveMin']);
        if (isset($node['exclusiveMax'])) $schema = $schema->exclusiveMax($node['exclusiveMax']);
        if (isset($node['multipleOf'])) $schema = $schema->multipleOf($node['multipleOf']);
        return $schema;
    }

    /**
     * @param array<string, mixed> $node
     */
    private function importInt(array $node, string $kind): IntSchema
    {
        $schema = new IntSchema($kind);
        if (isset($node['min'])) $schema = $schema->min($node['min']);
        if (isset($node['max'])) $schema = $schema->max($node['max']);
        if (isset($node['exclusiveMin'])) $schema = $schema->exclusiveMin($node['exclusiveMin']);
        if (isset($node['exclusiveMax'])) $schema = $schema->exclusiveMax($node['exclusiveMax']);
        if (isset($node['multipleOf'])) $schema = $schema->multipleOf($node['multipleOf']);
        return $schema;
    }

    /**
     * @param array<string, mixed> $node
     */
    private function importBool(array $node): BoolSchema
    {
        return new BoolSchema();
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importArray2(array $node, array $definitions): ArraySchema
    {
        // Accept "items", "item", and "array.items" keys for compatibility
        $itemsNode = $node['items'] ?? $node['item'] ?? $node['array.items'] ?? ['kind' => 'any'];
        $items = $this->node($itemsNode, $definitions);
        $schema = new ArraySchema($items);
        if (isset($node['minItems'])) $schema = $schema->minItems((int)$node['minItems']);
        if (isset($node['maxItems'])) $schema = $schema->maxItems((int)$node['maxItems']);
        return $schema;
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importTuple(array $node, array $definitions): TupleSchema
    {
        $elements = [];
        foreach ($node['elements'] ?? [] as $element) {
            $elements[] = $this->node($element, $definitions);
        }
        return new TupleSchema($elements);
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importObject(array $node, array $definitions): ObjectSchema
    {
        $properties = [];
        foreach (($node['properties'] ?? []) as $key => $propNode) {
            $properties[$key] = $this->node($propNode, $definitions);
        }

        $required = $node['required'] ?? [];
        $unknownKeys = UnknownKeyMode::tryFrom($node['unknownKeys'] ?? 'strip')
            ?? UnknownKeyMode::Strip;

        return new ObjectSchema($properties, $required, $unknownKeys, true);
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importRecord(array $node, array $definitions): RecordSchema
    {
        $valueNode = array_key_exists('values', $node) ? $node['values'] : ($node['valueSchema'] ?? null);
        if (!is_array($valueNode)) throw new \RuntimeException('Record schema missing or invalid "values"');
        $values = $this->node($valueNode, $definitions);
        return new RecordSchema($values);
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importUnion(array $node, array $definitions): UnionSchema
    {
        // Accept "variants", "schemas", and "union.variants" keys for compatibility
        $variantsData = $node['variants'] ?? $node['schemas'] ?? $node['union.variants'] ?? [];
        $variants = [];
        foreach ($variantsData as $variant) {
            $variants[] = $this->node($variant, $definitions);
        }
        return new UnionSchema($variants);
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importIntersection(array $node, array $definitions): IntersectionSchema
    {
        $allOf = [];
        foreach ($node['allOf'] ?? [] as $member) {
            $allOf[] = $this->node($member, $definitions);
        }
        return new IntersectionSchema($allOf);
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importOptional(array $node, array $definitions): OptionalSchema
    {
        $inner = $this->node($node['schema'] ?? ['kind' => 'any'], $definitions);
        $schema = new OptionalSchema($inner);
        return $schema;
    }

    /**
     * @param array<string, mixed> $node
     * @param array<string, array<string, mixed>> $definitions
     */
    private function importNullable(array $node, array $definitions): NullableSchema
    {
        $inner = $this->node($node['schema'] ?? ['kind' => 'any'], $definitions);
        $schema = new NullableSchema($inner);
        return $schema;
    }

    /**
     * @param array<string, array<string, mixed>> $definitions
     */
    private function resolveRef(RefSchema $schema, array $definitions): void
    {
        $ref = $schema->getRef();
        $prefix = '#/definitions/';
        if (!str_starts_with($ref, $prefix)) return;
        $name = substr($ref, strlen($prefix));
        if (!array_key_exists($name, $definitions)) return;
        if (isset($this->resolved[$name])) {
            $schema->resolve($this->resolved[$name]);
            return;
        }
        if (isset($this->active[$name])) {
            $this->pending[$name][] = $schema;
            return;
        }
        $this->active[$name] = true;
        $this->pending[$name] = [$schema];
        try {
            $target = $this->node($definitions[$name], $definitions);
            $this->resolved[$name] = $target;
            foreach ($this->pending[$name] as $pending) {
                $pending->resolve($target);
            }
        } finally {
            unset($this->active[$name], $this->pending[$name]);
        }
    }
}
