<?php
declare(strict_types=1);

require __DIR__ . '/../../sdk/php/vendor/autoload.php';
require __DIR__ . '/vendor/autoload.php';

$schema = AnyVali\AnyVali::import(file_get_contents('address.json'));
$validator = new Opis\JsonSchema\Validator();
$reference = $validator->loader()->loadObjectSchema(
    json_decode(file_get_contents('address.schema.json'), false, 32, JSON_THROW_ON_ERROR)
);
$json = file_get_contents('cases.json');
// Each library receives objects in its native representation.
$maps = json_decode($json, true, 32, JSON_THROW_ON_ERROR);
$objects = json_decode($json, false, 32, JSON_THROW_ON_ERROR);
$validators = [
    'AnyVali' => fn(int $i): bool => $schema->safeParse($maps[$i])->success,
    'Opis' => fn(int $i): bool => $validator->schemaValidation($objects[$i], $reference) === null,
];
foreach ($validators as $name => $validate) {
    foreach (array_keys($maps) as $i) {
        if ($validate($i) !== ($i % 2 === 0)) throw new RuntimeException("$name failed case $i");
    }
}
for ($round = 0; $round < 6; ++$round) {
    foreach ($validators as $name => $validate) {
        foreach (['valid'=>5000, 'invalid'=>0, 'mixed'=>2500] as $mode => $expected) {
            $indices = array_values(array_filter(array_keys($maps),
                fn($i) => $mode === 'mixed' || ($i % 2 === 0) === ($mode === 'valid')));
            $n = count($indices);
            $count = 0;
            $start = hrtime(true);
            for ($i = 0; $i < 5000; ++$i) {
                $count += (int)$validate($indices[$i % $n]);
            }
            $elapsed = hrtime(true) - $start;
            if ($count !== $expected) throw new RuntimeException($name);
            echo "ns $name $mode $elapsed\n";
        }
    }
    $validators = array_reverse($validators, true);
}
