<?php
declare(strict_types=1);

$schema = require __DIR__ . '/schema.php';
header('Content-Type: application/json');
header('Cache-Control: no-store');
if ($_SERVER['REQUEST_METHOD'] === 'GET') {
    echo $schema->export()->toJson();
    return;
}
if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
    http_response_code(405);
    return;
}
try {
    $payload = json_decode(file_get_contents('php://input'), true, 32, JSON_THROW_ON_ERROR);
    $result = $schema->safeParse($payload);
    http_response_code($result->success ? 200 : 422);
    echo json_encode(['success' => $result->success]);
} catch (JsonException) {
    http_response_code(400);
    echo '{"success":false}';
}
