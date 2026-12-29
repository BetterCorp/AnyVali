<?php
declare(strict_types=1);

// Serve only the production Vue build from the configured document root.
if (parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH) === '/address') {
    require __DIR__ . '/index.php';
    return true;
}
return false;
