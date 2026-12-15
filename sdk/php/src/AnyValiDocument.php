<?php

declare(strict_types=1);

namespace AnyVali;

final class AnyValiDocument
{
    /**
     * @param array<string, mixed> $root
     * @param array<string, array<string, mixed>> $definitions
     * @param array<string, mixed> $extensions
     */
    public function __construct(
        public readonly string $anyvaliVersion = '1.0',
        public readonly string $schemaVersion = '1.1',
        public readonly array $root = [],
        public readonly array $definitions = [],
        public readonly array $extensions = [],
    ) {
    }

    /**
     * @return array<string, mixed>
     */
    public function toArray(): array
    {
        $definitions = [];
        foreach ($this->definitions as $name => $node) {
            $definitions[$name] = self::jsonReadyNode($node);
        }
        return [
            'anyvaliVersion' => $this->anyvaliVersion,
            'schemaVersion' => $this->schemaVersion,
            'root' => self::jsonReadyNode($this->root),
            'definitions' => (object)$definitions,
            'extensions' => self::jsonReadyExtensions($this->extensions),
        ];
    }

    private static function jsonReadyExtensions(mixed $extensions): \stdClass
    {
        $map = $extensions instanceof \stdClass ? get_object_vars($extensions) : $extensions;
        if (!is_array($map)) {
            throw new \RuntimeException('Extensions must be an object');
        }
        foreach ($map as $namespace => $payload) {
            if (is_array($payload) && ($payload === [] || !array_is_list($payload))) {
                $map[$namespace] = (object)$payload;
            }
        }
        return (object)$map;
    }

    /** Normalize extension maps only; defaults, metadata and literal data stay untouched. */
    private static function jsonReadyNode(array $node): array
    {
        if (array_key_exists('extensions', $node)) {
            $node['extensions'] = self::jsonReadyExtensions($node['extensions']);
        }
        $single = match ($node['kind'] ?? '') {
            'array' => ['items', 'item', 'array.items'],
            'record' => ['values', 'valueSchema'],
            'optional', 'nullable' => ['schema', 'inner'],
            default => [],
        };
        foreach ($single as $key) {
            if (isset($node[$key]) && is_array($node[$key])) {
                $node[$key] = self::jsonReadyNode($node[$key]);
            }
        }
        $lists = match ($node['kind'] ?? '') {
            'object' => ['properties'],
            'tuple' => ['elements', 'items'],
            'union' => ['variants', 'schemas', 'union.variants'],
            'intersection' => ['allOf'],
            default => [],
        };
        foreach ($lists as $key) {
            foreach ($node[$key] ?? [] as $name => $child) {
                if (is_array($child)) $node[$key][$name] = self::jsonReadyNode($child);
            }
        }
        return $node;
    }

    public function toJson(): string
    {
        return json_encode($this->toArray(), JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_PRESERVE_ZERO_FRACTION);
    }

    /**
     * @param array<string, mixed> $data
     */
    public static function fromArray(array $data): self
    {
        if (array_key_exists('extensions', $data) && !is_array($data['extensions'])
            && !$data['extensions'] instanceof \stdClass) {
            throw new \RuntimeException('Extensions must be an object');
        }
        return new self(
            anyvaliVersion: $data['anyvaliVersion'] ?? '1.0',
            schemaVersion: $data['schemaVersion'] ?? '1',
            root: $data['root'] ?? [],
            definitions: (array)($data['definitions'] ?? []),
            extensions: (array)($data['extensions'] ?? []),
        );
    }

    public static function fromJson(string $json): self
    {
        $raw = json_decode($json, false, 512, JSON_THROW_ON_ERROR);
        if (!$raw instanceof \stdClass) {
            throw new \RuntimeException('Document must be an object');
        }
        $data = json_decode($json, true, 512, JSON_THROW_ON_ERROR);
        if (property_exists($raw, 'extensions')) {
            $data['extensions'] = (array)self::jsonExtensions($raw->extensions);
        }
        if (isset($raw->root) && $raw->root instanceof \stdClass) {
            self::preserveNodeExtensions($data['root'], $raw->root);
        }
        foreach ($raw->definitions ?? [] as $name => $node) {
            if ($node instanceof \stdClass) {
                self::preserveNodeExtensions($data['definitions'][$name], $node);
            }
        }
        return self::fromArray($data);
    }

    private static function jsonExtensions(mixed $extensions): \stdClass
    {
        if (!$extensions instanceof \stdClass) {
            throw new \RuntimeException('Extensions must be an object');
        }
        foreach ($extensions as $namespace => $payload) {
            if (!$payload instanceof \stdClass) {
                throw new \RuntimeException("Extension namespace must be an object: {$namespace}");
            }
        }
        return $extensions;
    }

    /** Keep extension objects intact without changing defaults/literal/metadata data. */
    private static function preserveNodeExtensions(array &$node, \stdClass $raw): void
    {
        if (property_exists($raw, 'extensions')) {
            $node['extensions'] = self::jsonExtensions($raw->extensions);
        }
        $single = match ($node['kind'] ?? '') {
            'array' => ['items', 'item', 'array.items'],
            'record' => ['values', 'valueSchema'],
            'optional', 'nullable' => ['schema'],
            default => [],
        };
        foreach ($single as $key) {
            if (isset($raw->$key) && $raw->$key instanceof \stdClass) {
                self::preserveNodeExtensions($node[$key], $raw->$key);
            }
        }
        $lists = match ($node['kind'] ?? '') {
            'object' => ['properties'],
            'tuple' => ['elements'],
            'union' => ['variants', 'schemas', 'union.variants'],
            'intersection' => ['allOf'],
            default => [],
        };
        foreach ($lists as $key) {
            foreach ($raw->$key ?? [] as $name => $child) {
                if ($child instanceof \stdClass) {
                    self::preserveNodeExtensions($node[$key][$name], $child);
                }
            }
        }
    }
}
