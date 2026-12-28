<?php
declare(strict_types=1);

require __DIR__ . '/../../sdk/php/vendor/autoload.php';
$schema = AnyVali\AnyVali::import(file_get_contents('address.json'));
$good = ['name'=>'User', 'city'=>'Durban', 'postcode'=>'4001', 'extra'=>true];
$bad = array_replace($good, ['postcode'=>'X']);
if (!$schema->safeParse($good)->success || $schema->safeParse($bad)->success) {
    throw new RuntimeException('Unexpected result');
}
for ($j = 0; $j < 6; ++$j) {
    $count = 0;
    $start = hrtime(true);
    for ($i = 0; $i < 10000; ++$i) {
        $count += (int)$schema->safeParse($i % 2 ? $bad : $good)->success;
    }
    $elapsed = hrtime(true) - $start;
    if ($count !== 5000) throw new RuntimeException('Unexpected count');
    echo "ns $elapsed\n";
}
