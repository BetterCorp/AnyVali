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
}
