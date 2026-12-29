<?php
declare(strict_types=1);

use AnyVali\AnyVali;

require_once __DIR__ . '/../../sdk/php/vendor/autoload.php';

return AnyVali::object([
    'name' => AnyVali::string()->minLength(2)->maxLength(60),
    'city' => AnyVali::string()->minLength(2)->maxLength(80),
    'postcode' => AnyVali::string()->minLength(4)->maxLength(12),
], ['name', 'city', 'postcode']);
