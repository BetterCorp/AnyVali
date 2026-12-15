<?php

declare(strict_types=1);
namespace AnyVali\Tests;

use AnyVali\Interchange\Importer;
use AnyVali\IssueCodes;
use AnyVali\ValidationError;
use PHPUnit\Framework\TestCase;

final class DocumentExtensionTest extends TestCase
{
    public function testExtensionCriticality(): void
    {
        foreach (['vendor', 'php', 'default'] as $namespace) {
            $doc = ['root' => ['kind' => 'string'], 'extensions' => [
                $namespace => ['_criticality' => 'semantic'],
            ]];
            foreach ([false, true] as $json) {
                try {
                    $json ? Importer::importJson(json_encode($doc)) : Importer::importArray($doc);
                    $this->fail('Accepted unsupported semantic extension');
                } catch (ValidationError $error) {
                    $this->assertSame(IssueCodes::UNSUPPORTED_EXTENSION, $error->issues[0]->code);
                    $this->assertSame(['extensions', $namespace], $error->issues[0]->path);
                }
            }
            foreach ([null, true, 'unknown'] as $invalid) {
                $doc['extensions'][$namespace] = ['_criticality' => $invalid];
                try {
                    Importer::importArray($doc);
                    $this->fail('Accepted invalid criticality');
                } catch (\RuntimeException $error) {
                    $this->assertStringContainsString('Invalid extension criticality', $error->getMessage());
                }
            }
            foreach ([[], ['_criticality' => 'informational']] as $extension) {
                $doc['extensions'][$namespace] = $extension;
                $this->assertTrue(Importer::importArray($doc)->safeParse('hello')->success);
            }
        }
    }
    public function testNestedSemanticExtensionFailsClosed(): void
    {
        $doc = ['root' => ['kind' => 'array', 'items' => ['kind' => 'string',
            'extensions' => ['vendor' => ['_criticality' => 'semantic']],
        ]]];
        $this->expectException(ValidationError::class);
        Importer::importArray($doc);
    }

    public function testJsonNumericObjectPropertiesRemainObjects(): void
    {
        foreach (['{"vendor":{"0":"first","1":"second"}}', '{"0":{},"1":{"hint":"keep"}}'] as $extensions) {
            foreach ([false, true] as $node) {
                $json = $node
                    ? '{"root":{"kind":"array","items":{"kind":"string","extensions":' . $extensions . '}}}'
                    : '{"root":{"kind":"string"},"extensions":' . $extensions . '}';
                $input = $node ? ['hello'] : 'hello';
                $this->assertTrue(Importer::importJson($json)->safeParse($input)->success);
                $document = \AnyVali\AnyValiDocument::fromJson($json);
                $this->assertTrue(Importer::import($document)->safeParse($input)->success);
                $this->assertTrue(Importer::importJson($document->toJson())->safeParse($input)->success);
            }
        }
        // Native object payloads must retain the same identity as JSON objects.
        $this->assertTrue(Importer::importArray(['root' => ['kind' => 'string'],
            'extensions' => (object)['0' => (object)['0' => 'first', '1' => 'second']],
        ])->safeParse('hello')->success);
    }

    public function testNativeEmptyExtensionObjectsSurviveJsonRoundTrips(): void
    {
        $document = \AnyVali\AnyValiDocument::fromArray([
            'root' => ['kind' => 'array', 'items' => ['kind' => 'string',
                'extensions' => ['nested' => []],
            ]],
            'definitions' => ['Unused' => ['kind' => 'string', 'extensions' => ['definition' => []]]],
            'extensions' => ['vendor' => []],
        ]);
        $this->assertTrue(Importer::importJson($document->toJson())->safeParse(['hello'])->success);
    }

    public function testJsonExtensionArraysAreRejected(): void
    {
        foreach (['[]', '[{}]', '{"vendor":[]}', '{"vendor":["hint"]}', 'null'] as $extensions) {
            foreach ([false, true] as $node) {
                $json = $node
                    ? '{"root":{"kind":"array","items":{"kind":"string","extensions":' . $extensions . '}}}'
                    : '{"root":{"kind":"string"},"extensions":' . $extensions . '}';
                try {
                    Importer::importJson($json);
                    $this->fail('Accepted JSON extension array/non-object');
                } catch (\RuntimeException $error) {
                    $this->assertStringContainsString('must be an object', $error->getMessage());
                }
            }
        }
    }

    public function testNumericNamespaceCannotHideSemanticExtension(): void
    {
        foreach ([false, true] as $node) {
            $extensions = '{"0":{"_criticality":"semantic","0":"hint"}}';
            $json = $node
                ? '{"root":{"kind":"string","extensions":' . $extensions . '}}'
                : '{"root":{"kind":"string"},"extensions":' . $extensions . '}';
            try {
                Importer::importJson($json);
                $this->fail('Accepted semantic extension in numeric namespace');
            } catch (ValidationError $error) {
                $this->assertSame(IssueCodes::UNSUPPORTED_EXTENSION, $error->issues[0]->code);
                $this->assertSame(['extensions', '0'], $error->issues[0]->path);
            }
        }
    }

    public function testDefinitionsArePreflightedIncludingUnusedOnes(): void
    {
        foreach ([false, true] as $referenced) {
            $doc = ['root' => $referenced ? ['kind' => 'ref', 'ref' => '#/definitions/Contract'] : ['kind' => 'string'],
                'definitions' => ['Contract' => ['kind' => 'array', 'items' => ['kind' => 'string',
                    'extensions' => ['vendor' => ['_criticality' => 'semantic']],
                ]]],
            ];
            foreach ([false, true] as $json) {
                try {
                    $json ? Importer::importJson(json_encode($doc)) : Importer::importArray($doc);
                    $this->fail('Accepted semantic definition contract');
                } catch (ValidationError $error) {
                    $this->assertSame(IssueCodes::UNSUPPORTED_EXTENSION, $error->issues[0]->code);
                }
            }
        }
    }

    public function testUnusedDefinitionWithNullExtensionsIsRejected(): void
    {
        foreach ([false, true] as $json) {
            $doc = ['root' => ['kind' => 'string'], 'definitions' => [
                'Unused' => ['kind' => 'string', 'extensions' => null],
            ]];
            try {
                $json ? Importer::importJson(json_encode($doc)) : Importer::importArray($doc);
                $this->fail('Accepted explicit null extensions on an unused definition');
            } catch (\RuntimeException $error) {
                $this->assertStringContainsString('must be an object', $error->getMessage());
            }
        }
    }

    public function testRecursiveDefinitionsStillParseWithoutThrowing(): void
    {
        $json = '{"root":{"kind":"ref","ref":"#/definitions/Node"},"definitions":{"Node":{
            "kind":"object","properties":{"name":{"kind":"string"},
            "child":{"kind":"ref","ref":"#/definitions/Link"}},"required":["name"]},
            "Link":{"kind":"ref","ref":"#/definitions/Node"}}}';
        $schema = Importer::importJson($json);
        $this->assertTrue($schema->safeParse(['name' => 'parent', 'child' => ['name' => 'child']])->success);
        $this->assertFalse($schema->safeParse(['name' => 42])->success);
    }

    public function testJsonObjectIdentityAtEverySchemaEdge(): void
    {
        $child = '{"kind":"string","extensions":{"0":{"0":"hint"}}}';
        foreach ([
            '{"kind":"array","item":' . $child . '}',
            '{"kind":"array","array.items":' . $child . '}',
            '{"kind":"object","properties":{"field":' . $child . '}}',
            '{"kind":"tuple","elements":[' . $child . ']}',
            '{"kind":"record","values":' . $child . '}',
            '{"kind":"record","valueSchema":' . $child . '}',
            '{"kind":"union","variants":[' . $child . ']}',
            '{"kind":"union","schemas":[' . $child . ']}',
            '{"kind":"union","union.variants":[' . $child . ']}',
            '{"kind":"intersection","allOf":[' . $child . ']}',
            '{"kind":"optional","schema":' . $child . '}',
            '{"kind":"nullable","schema":' . $child . '}',
        ] as $root) {
            $this->assertInstanceOf(\AnyVali\Schema::class, Importer::importJson('{"root":' . $root . '}'));
        }
        // Extension-looking application data is not a schema extension.
        $value = ['extensions' => ['vendor' => ['_criticality' => 'semantic']]];
        $schema = Importer::importJson(json_encode(['root' => ['kind' => 'literal', 'value' => $value]]));
        $this->assertTrue($schema->safeParse($value)->success);
    }
}
